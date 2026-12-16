package playwright

// Modo «enséñame»: abre el portal en una ventana visible; el usuario factura a mano y el bot graba
// qué campo llenó, qué eligió, dónde dio clic y qué archivos descargó. Al cerrar la ventana (o al
// decir «terminé» en Telegram) la grabación se convierte en receta.

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mxschmitt/playwright-go"

	"asistente-facturacion/internal/core/ports"
)

// scriptGrabador se inyecta en cada página (y en cada navegación) y manda las acciones a Go.
const scriptGrabador = `(() => {
  if (window.__grabadorListo) return; window.__grabadorListo = true;
  const limpio = t => (t || '').replace(/\s+/g, ' ').trim().slice(0, 80);
  const etiqueta = el => {
    if (el.getAttribute('aria-label')) return limpio(el.getAttribute('aria-label'));
    if (el.id) { const l = document.querySelector('label[for="' + CSS.escape(el.id) + '"]'); if (l) return limpio(l.innerText); }
    const padre = el.closest('label'); if (padre) return limpio(padre.innerText);
    if (el.placeholder) return limpio(el.placeholder);
    if (['BUTTON', 'A'].includes(el.tagName)) return limpio(el.innerText || el.value || el.title);
    if (el.type === 'submit' || el.type === 'button') return limpio(el.value);
    const prev = el.previousElementSibling; if (prev && prev.innerText) return limpio(prev.innerText);
    return limpio(el.name || el.id || el.title);
  };
  const unico = sel => { try { return document.querySelectorAll(sel).length === 1; } catch (e) { return false; } };
  const selector = el => {
    const tag = el.tagName.toLowerCase();
    if (el.id && unico('#' + CSS.escape(el.id))) return '#' + CSS.escape(el.id);
    if (el.name && unico(tag + '[name="' + el.name + '"]')) return tag + '[name="' + el.name + '"]';
    const texto = limpio(el.innerText || el.value);
    if (['button', 'a'].includes(tag) && texto) return tag + ':has-text("' + texto.replace(/"/g, '\\"') + '")';
    const partes = []; let n = el;
    while (n && n.nodeType === 1 && n !== document.body) {
      let i = 1, h = n; while ((h = h.previousElementSibling)) if (h.tagName === n.tagName) i++;
      partes.unshift(n.tagName.toLowerCase() + ':nth-of-type(' + i + ')'); n = n.parentElement;
    }
    return 'body > ' + partes.join(' > ');
  };
  const imagenCercana = el => {
    let n = el.parentElement;
    for (let k = 0; k < 4 && n; k++, n = n.parentElement) {
      const img = n.querySelector('img, canvas');
      if (img) return selector(img);
    }
    return '';
  };
  // campo que sugiere opciones mientras se escribe (Telerik RadComboBox, jQuery UI, datalist...)
  const esAutocompletar = el => el.getAttribute('role') === 'combobox' || !!el.getAttribute('aria-autocomplete') ||
    !!el.getAttribute('list') || /rcbInput|ui-autocomplete-input|select2|typeahead|autocomplete/i.test(el.className || '');
  const llenado = el => ({ tipo: 'llenar', selector: selector(el), valor: el.value,
    tipo_campo: esAutocompletar(el) ? 'autocompletar' : el.type, etiqueta: etiqueta(el), imagen: imagenCercana(el) });
  const mandar = d => { try { window.__grabar(JSON.stringify(Object.assign({ url: location.href, t: performance.timeOrigin + performance.now() }, d))); } catch (e) {} };
  document.addEventListener('change', e => {
    const el = e.target;
    if (!el.matches || !el.matches('input, select, textarea') || el.type === 'hidden') return;
    if (['checkbox', 'radio'].includes(el.type)) { mandar({ tipo: 'clic', selector: selector(el), etiqueta: etiqueta(el) }); return; }
    if (el.tagName === 'SELECT') {
      const op = el.options[el.selectedIndex];
      mandar({ tipo: 'seleccionar', selector: selector(el), valor: op ? (op.value || op.text) : '', texto: op ? limpio(op.text) : '', etiqueta: etiqueta(el) });
      return;
    }
    mandar(llenado(el));
  }, true);
  // También al escribir: si el usuario da Enter, la página se envía antes del evento «change» y el
  // campo (p. ej. el CAPTCHA) se perdería. Se guarda el último valor de cada campo.
  let pendiente = null;
  document.addEventListener('input', e => {
    const el = e.target;
    if (!el.matches || !el.matches('input, textarea') || ['hidden', 'checkbox', 'radio'].includes(el.type)) return;
    clearTimeout(pendiente);
    pendiente = setTimeout(() => mandar(llenado(el)), 300);
  }, true);
  document.addEventListener('keydown', e => {
    const el = e.target;
    if (e.key === 'Enter' && el.matches && el.matches('input')) { clearTimeout(pendiente); mandar(llenado(el)); }
  }, true);
  document.addEventListener('click', e => {
    const el = e.target.closest && e.target.closest('button, a, input[type=submit], input[type=button], input[type=image], [role=button]');
    if (!el) return;
    mandar({ tipo: 'clic', selector: selector(el), etiqueta: etiqueta(el) });
  }, true);
})();`

type sesionGrabacion struct {
	navegador  playwright.Browser
	ctx        playwright.BrowserContext
	pagina     playwright.Page
	mu         sync.Mutex
	eventos    []ports.EventoGrabado
	ultimoClic string
	xml, pdf   []byte
	abiertas   int
	terminada  chan struct{}
	cerrarUna  sync.Once
	// desde: no se graba nada anterior a este momento (ms), p. ej. el inicio de sesión que
	// hizo el bot solo; math.MaxFloat64 mientras lo hace.
	desde         float64
	previosHechos bool
}

// IniciarGrabacion abre una ventana visible en el portal y empieza a grabar.
func (s *Service) IniciarGrabacion(urlInicio string, previos *ports.PasosPrevios) (ports.SesionGrabacion, error) {
	if s.playwright == nil {
		if err := s.Iniciar(); err != nil {
			return nil, err
		}
	}
	headless := s.grabacionSinVentana
	if !headless && os.Getenv("DISPLAY") == "" && !esEscritorio() {
		return nil, ports.ErrSinNavegadorVisible
	}
	navegador, err := s.playwright.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(headless),
		Args:     []string{"--no-first-run", "--window-size=1200,900"},
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ports.ErrSinNavegadorVisible, err)
	}
	ctx, err := navegador.NewContext(playwright.BrowserNewContextOptions{
		AcceptDownloads: playwright.Bool(true),
		Locale:          playwright.String("es-MX"),
		NoViewport:      playwright.Bool(!headless),
	})
	if err != nil {
		navegador.Close()
		return nil, err
	}
	ses := &sesionGrabacion{navegador: navegador, ctx: ctx, terminada: make(chan struct{})}

	if err := ctx.ExposeFunction("__grabar", func(args ...interface{}) interface{} {
		if len(args) == 0 {
			return nil
		}
		texto, _ := args[0].(string)
		var ev ports.EventoGrabado
		if json.Unmarshal([]byte(texto), &ev) != nil {
			return nil
		}
		ses.mu.Lock()
		if ev.Tipo == "clic" {
			ses.ultimoClic = ev.Selector
		}
		if ev.Momento == 0 {
			ev.Momento = float64(time.Now().UnixNano()) / 1e6
		}
		if ev.Momento < ses.desde {
			ses.mu.Unlock()
			return nil // lo hizo el bot (pasos previos), no el usuario
		}
		ses.eventos = append(ses.eventos, ev)
		ses.mu.Unlock()
		return nil
	}); err != nil {
		ses.cerrar()
		return nil, err
	}
	if err := ctx.AddInitScript(playwright.Script{Content: playwright.String(scriptGrabador)}); err != nil {
		ses.cerrar()
		return nil, err
	}
	ctx.OnPage(func(p playwright.Page) { ses.vigilarPagina(p) })

	pagina, err := ctx.NewPage()
	if err != nil {
		ses.cerrar()
		return nil, err
	}
	ses.pagina = pagina
	if previos != nil && previos.Receta != nil && len(previos.Receta.Pasos) > 0 {
		ses.hacerPrevios(previos)
	}
	// Si hubo pasos previos, la ventana se queda donde quedó aunque hayan fallado: el usuario
	// pudo haber empezado a usarla y regresarla al inicio le borraría lo que lleva.
	if previos == nil || previos.Receta == nil || len(previos.Receta.Pasos) == 0 {
		if _, err := pagina.Goto(urlInicio, playwright.PageGotoOptions{Timeout: playwright.Float(float64(esperaNavegar.Milliseconds()))}); err != nil {
			ses.cerrar()
			return nil, fmt.Errorf("no se pudo abrir %s: %w", urlInicio, err)
		}
	}
	log.Printf("Grabación iniciada en %s", rutaSinConsulta(ses.pagina.URL()))
	return ses, nil
}

// hacerPrevios sigue los pasos previos sin grabarlos. Si fallan, la grabación empieza desde
// el principio del portal (el usuario hace todo).
func (ses *sesionGrabacion) hacerPrevios(previos *ports.PasosPrevios) {
	ses.mu.Lock()
	ses.desde = math.MaxFloat64
	ses.mu.Unlock()
	nav := &sesionNavegador{ctx: ses.ctx, pagina: ses.pagina}
	ses.ctx.OnPage(func(p playwright.Page) { nav.pagina = p })
	res := &ports.ResultadoEjecucion{PasosReparados: map[int]string{}}
	err := seguirPasos(nav, previos.Receta, previos.Vars, previos.Manejador, res)
	if err != nil {
		log.Printf("Grabación: no pude hacer los pasos previos (%v); el usuario sigue desde %s", err, rutaSinConsulta(nav.pagina.URL()))
		ses.pagina = nav.pagina
	} else {
		ses.pagina = nav.pagina
		log.Printf("Grabación: hice %d pasos previos; grabo desde %s", len(previos.Receta.Pasos), rutaSinConsulta(ses.pagina.URL()))
	}
	// Dar tiempo a que lleguen los eventos de los últimos clics automáticos antes de grabar.
	time.Sleep(700 * time.Millisecond)
	ses.mu.Lock()
	ses.desde = float64(time.Now().UnixNano()) / 1e6
	ses.previosHechos = err == nil
	ses.mu.Unlock()
}

func (ses *sesionGrabacion) PreviosHechos() bool {
	ses.mu.Lock()
	defer ses.mu.Unlock()
	return ses.previosHechos
}

// vigilarPagina guarda las descargas y detecta cuando el usuario cierra la ventana.
func (ses *sesionGrabacion) vigilarPagina(p playwright.Page) {
	ses.mu.Lock()
	ses.abiertas++
	ses.mu.Unlock()
	p.OnDownload(func(d playwright.Download) {
		ruta, err := d.Path()
		if err != nil {
			log.Printf("Grabación: no se pudo leer la descarga: %v", err)
			return
		}
		contenido, err := os.ReadFile(ruta)
		if err != nil {
			return
		}
		nombre := d.SuggestedFilename()
		ses.mu.Lock()
		if strings.HasSuffix(strings.ToLower(nombre), ".xml") {
			ses.xml = contenido
		} else {
			ses.pdf = contenido
		}
		ses.eventos = append(ses.eventos, ports.EventoGrabado{Tipo: "descarga", Selector: ses.ultimoClic, Valor: nombre,
			Momento: float64(time.Now().UnixNano()) / 1e6})
		ses.mu.Unlock()
		log.Printf("Grabación: descarga %s (%d bytes)", nombre, len(contenido))
	})
	p.OnClose(func(playwright.Page) {
		ses.mu.Lock()
		ses.abiertas--
		quedan := ses.abiertas
		ses.mu.Unlock()
		if quedan <= 0 {
			ses.cerrarUna.Do(func() { close(ses.terminada) })
		}
	})
}

func (ses *sesionGrabacion) Terminada() <-chan struct{} { return ses.terminada }

func (ses *sesionGrabacion) Descargas() ([]byte, []byte) {
	ses.mu.Lock()
	defer ses.mu.Unlock()
	return ses.xml, ses.pdf
}

// Terminar cierra la ventana y regresa lo grabado.
func (ses *sesionGrabacion) Terminar() ([]ports.EventoGrabado, error) {
	ses.cerrar()
	ses.mu.Lock()
	defer ses.mu.Unlock()
	// Las llamadas del navegador llegan en paralelo: ordenar por el momento en que ocurrieron
	// (si no, un campo escrito justo antes de un clic podría quedar después del clic).
	eventos := append([]ports.EventoGrabado(nil), ses.eventos...)
	sort.SliceStable(eventos, func(i, j int) bool { return eventos[i].Momento < eventos[j].Momento })
	return eventos, nil
}

func (ses *sesionGrabacion) cerrar() {
	ses.ctx.Close()
	ses.navegador.Close()
	ses.cerrarUna.Do(func() { close(ses.terminada) })
}

var _ ports.GrabadorRecetas = (*Service)(nil)
