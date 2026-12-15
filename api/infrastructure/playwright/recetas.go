package playwright

// Ejecutor de recetas de portal: sigue los pasos aprendidos (modo «enséñame» o agente) en un
// navegador real, pide el CAPTCHA al usuario sin cerrar la sesión, descarga el XML y el PDF, y si
// un paso ya no funciona porque el portal cambió, pide a la IA el elemento que lo reemplaza.

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/mxschmitt/playwright-go"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

const (
	esperaPaso     = 10 * time.Second
	esperaNavegar  = 30 * time.Second
	esperaExiste   = 4 * time.Second
	esperaDescarga = 30 * time.Second
	maxPasosAgente = 30
	maxTextoPagina = 1500
)

// scriptElementos lista los elementos visibles con los que se puede interactuar, con una etiqueta
// legible y un selector estable (id, name o texto del botón).
const scriptElementos = `() => {
  const visible = el => { const r = el.getBoundingClientRect(); const s = getComputedStyle(el);
    return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none'; };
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
  const captcha = el => /captcha|seguridad|verificaci/i.test((el.name || '') + ' ' + (el.id || '') + ' ' + etiqueta(el));
  const lista = [];
  document.querySelectorAll('input, select, textarea, button, a[href], [role=button]').forEach(el => {
    if (el.type === 'hidden' || el.disabled || !visible(el)) return;
    let tipo = el.tagName.toLowerCase();
    if (tipo === 'input') tipo = ['submit', 'button', 'image'].includes(el.type) ? 'button' : (el.type === 'password' ? 'password' : (['checkbox','radio'].includes(el.type) ? el.type : 'input'));
    if (tipo === 'a') tipo = 'link';
    if (tipo === 'input' && captcha(el)) tipo = 'captcha';
    const item = { tipo, etiqueta: etiqueta(el), selector: selector(el) };
    if (tipo === 'select') item.opciones = Array.from(el.options).map(o => limpio(o.text)).slice(0, 15);
    if (tipo === 'link' && /\.(xml|pdf)(\?|$)/i.test(el.getAttribute('href') || '')) item.etiqueta += ' [' + el.getAttribute('href').split('/').pop() + ']';
    lista.push(item);
  });
  return lista.slice(0, 80);
}`

// listarElementos regresa los elementos interactivos de la página, numerados.
func listarElementos(pagina playwright.Page) ([]ports.ElementoPagina, error) {
	crudo, err := pagina.Evaluate(scriptElementos)
	if err != nil {
		return nil, err
	}
	datos, _ := json.Marshal(crudo)
	var elementos []ports.ElementoPagina
	var aux []struct {
		Tipo     string   `json:"tipo"`
		Etiqueta string   `json:"etiqueta"`
		Selector string   `json:"selector"`
		Opciones []string `json:"opciones"`
	}
	if err := json.Unmarshal(datos, &aux); err != nil {
		return nil, err
	}
	for i, a := range aux {
		elementos = append(elementos, ports.ElementoPagina{Indice: i, Tipo: a.Tipo, Etiqueta: a.Etiqueta, Selector: a.Selector, Opciones: a.Opciones})
	}
	return elementos, nil
}

// textoPagina regresa el texto visible de la página (recortado), útil para el agente y para
// explicar al usuario un error del portal.
func textoPagina(pagina playwright.Page) string {
	t, err := pagina.Locator("body").InnerText(playwright.LocatorInnerTextOptions{Timeout: playwright.Float(3000)})
	if err != nil {
		return ""
	}
	t = strings.Join(strings.Fields(t), " ")
	if len(t) > maxTextoPagina {
		t = t[:maxTextoPagina]
	}
	return t
}

// sesionNavegador es un contexto aislado (cookies propias) que sigue a la pestaña activa: si un
// clic abre otra pestaña, los siguientes pasos ocurren ahí.
type sesionNavegador struct {
	ctx    playwright.BrowserContext
	pagina playwright.Page
}

func (s *Service) nuevaSesion() (*sesionNavegador, error) {
	if s.browser == nil || !s.browser.IsConnected() {
		s.Cerrar()
		s.browser, s.playwright = nil, nil
		if err := s.Iniciar(); err != nil {
			return nil, err
		}
	}
	ctx, err := s.browser.NewContext(playwright.BrowserNewContextOptions{
		AcceptDownloads: playwright.Bool(true),
		Locale:          playwright.String("es-MX"),
	})
	if err != nil {
		return nil, fmt.Errorf("no se pudo abrir el navegador: %w", err)
	}
	pagina, err := ctx.NewPage()
	if err != nil {
		ctx.Close()
		return nil, err
	}
	ses := &sesionNavegador{ctx: ctx, pagina: pagina}
	ctx.OnPage(func(p playwright.Page) { ses.pagina = p })
	return ses, nil
}

func (ses *sesionNavegador) cerrar() { ses.ctx.Close() }

// hacerPaso ejecuta un paso de receta en la página.
func hacerPaso(ses *sesionNavegador, p domain.PasoReceta, vars map[string]string, h ports.ManejadorEjecucion, res *ports.ResultadoEjecucion) error {
	pagina := ses.pagina
	valor := ""
	if p.Valor != "" && p.Accion != domain.PasoDescargar {
		v, err := domain.RellenarValor(p.Valor, vars)
		if err != nil {
			return err
		}
		valor = v
	}
	loc := func() playwright.Locator { return pagina.Locator(p.Selector).First() }
	ms := playwright.Float(float64(esperaPaso.Milliseconds()))
	// Si el elemento no aparece en pocos segundos, el portal probablemente cambió: fallar rápido
	// para que la reparación entre sin esperar todo el tiempo de la acción.
	switch p.Accion {
	case domain.PasoLlenar, domain.PasoSeleccionar, domain.PasoClic, domain.PasoCaptcha, domain.PasoDescargar:
		if err := loc().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateAttached,
			Timeout: playwright.Float(float64(esperaExiste.Milliseconds()))}); err != nil {
			return fmt.Errorf("no encontré %q en la página", p.Descripcion)
		}
	}

	switch p.Accion {
	case domain.PasoIr:
		_, err := pagina.Goto(valor, playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateLoad,
			Timeout: playwright.Float(float64(esperaNavegar.Milliseconds()))})
		return err
	case domain.PasoLlenar:
		return loc().Fill(valor, playwright.LocatorFillOptions{Timeout: ms})
	case domain.PasoSeleccionar:
		if err := loc().WaitFor(playwright.LocatorWaitForOptions{Timeout: ms}); err != nil {
			return err
		}
		// Elegir por valor, por texto exacto o por texto que empiece con el valor
		// ("G03" -> "G03 - Gastos en general"), en una sola pasada.
		elegido, err := loc().Evaluate(`(s, v) => {
			const n = t => (t || '').trim().toUpperCase();
			const o = Array.from(s.options);
			const op = o.find(x => n(x.value) === n(v)) || o.find(x => n(x.text) === n(v)) || o.find(x => n(x.text).startsWith(n(v)));
			return op ? op.value : null;
		}`, valor)
		if err != nil {
			return err
		}
		valorOpcion, ok := elegido.(string)
		if !ok {
			return fmt.Errorf("la lista no tiene la opción %q", valor)
		}
		_, err = loc().SelectOption(playwright.SelectOptionValues{Values: &[]string{valorOpcion}}, playwright.LocatorSelectOptionOptions{Timeout: ms})
		return err
	case domain.PasoClic:
		if err := loc().Click(playwright.LocatorClickOptions{Timeout: ms}); err != nil {
			return err
		}
		pagina.WaitForLoadState(playwright.PageWaitForLoadStateOptions{State: playwright.LoadStateLoad, Timeout: playwright.Float(15000)})
		return nil
	case domain.PasoEsperar:
		return loc().WaitFor(playwright.LocatorWaitForOptions{Timeout: playwright.Float(15000)})
	case domain.PasoCaptcha:
		if h.PedirCaptcha == nil {
			return errors.New("el portal pide CAPTCHA y no hay a quién pedírselo")
		}
		if err := loc().WaitFor(playwright.LocatorWaitForOptions{Timeout: ms}); err != nil {
			return err
		}
		var imagen []byte
		var err error
		if p.ImagenSelector != "" {
			imagen, err = pagina.Locator(p.ImagenSelector).First().Screenshot(playwright.LocatorScreenshotOptions{Timeout: ms})
		}
		if len(imagen) == 0 || err != nil {
			imagen, err = pagina.Screenshot()
			if err != nil {
				return err
			}
		}
		respuesta, err := h.PedirCaptcha(imagen)
		if err != nil {
			return err
		}
		return loc().Fill(strings.TrimSpace(respuesta), playwright.LocatorFillOptions{Timeout: ms})
	case domain.PasoDescargar:
		descarga, err := pagina.ExpectDownload(func() error {
			return loc().Click(playwright.LocatorClickOptions{Timeout: ms})
		}, playwright.PageExpectDownloadOptions{Timeout: playwright.Float(float64(esperaDescarga.Milliseconds()))})
		var contenido []byte
		nombre := ""
		if err == nil {
			nombre = descarga.SuggestedFilename()
			ruta, errRuta := descarga.Path()
			if errRuta != nil {
				return errRuta
			}
			if contenido, err = os.ReadFile(ruta); err != nil {
				return err
			}
		} else {
			// El enlace abrió el archivo en vez de descargarlo: pedirlo con las cookies de la sesión
			href, errHref := loc().GetAttribute("href", playwright.LocatorGetAttributeOptions{Timeout: ms})
			if errHref != nil || href == "" {
				return fmt.Errorf("no se descargó ningún archivo: %v", err)
			}
			resp, errGet := ses.ctx.Request().Get(absoluta(pagina.URL(), href))
			if errGet != nil {
				return errGet
			}
			if contenido, err = resp.Body(); err != nil {
				return err
			}
			nombre = href
		}
		tipo := p.Tipo
		if strings.HasSuffix(strings.ToLower(nombre), ".xml") {
			tipo = "xml"
		} else if strings.HasSuffix(strings.ToLower(nombre), ".pdf") {
			tipo = "pdf"
		}
		if tipo == "xml" {
			res.XML = contenido
		} else {
			res.PDF = contenido
		}
		return nil
	}
	return fmt.Errorf("acción desconocida %q", p.Accion)
}

func absoluta(base, href string) string {
	if strings.HasPrefix(href, "http") {
		return href
	}
	if i := strings.Index(base, "://"); i >= 0 {
		if j := strings.Index(base[i+3:], "/"); j >= 0 {
			raiz := base[:i+3+j]
			if strings.HasPrefix(href, "/") {
				return raiz + href
			}
			return base[:strings.LastIndex(base, "/")+1] + href
		}
	}
	return href
}

// EjecutarReceta sigue la receta. Si un paso falla y hay reparador, le pide el elemento nuevo y
// reintenta una vez; los pasos reparados se reportan para actualizar la receta.
func (s *Service) EjecutarReceta(r *domain.RecetaPortal, vars map[string]string, h ports.ManejadorEjecucion) (*ports.ResultadoEjecucion, error) {
	ses, err := s.nuevaSesion()
	if err != nil {
		return nil, err
	}
	defer ses.cerrar()
	res := &ports.ResultadoEjecucion{PasosReparados: map[int]string{}}

	for i, paso := range r.Pasos {
		err := hacerPaso(ses, paso, vars, h, res)
		if err != nil && h.Reparar != nil && paso.Selector != "" && !esErrorDeDatos(err) {
			log.Printf("Receta %s: el paso %d (%s) falló, intento repararlo: %v", r.Dominio, i+1, paso.Descripcion, err)
			if elementos, errEl := listarElementos(ses.pagina); errEl == nil {
				if sel, errRep := h.Reparar(paso, elementos); errRep == nil && sel != "" && sel != paso.Selector {
					reparado := paso
					reparado.Selector = sel
					if err = hacerPaso(ses, reparado, vars, h, res); err == nil {
						res.PasosReparados[i] = sel
						log.Printf("Receta %s: paso %d reparado con %s", r.Dominio, i+1, sel)
					}
				}
			}
		}
		if err != nil {
			if paso.Opcional {
				continue
			}
			res.Mensaje = textoPagina(ses.pagina)
			return res, &ports.ErrPasoFallido{Indice: i, Paso: paso, Detalle: err.Error()}
		}
	}
	if res.XML == nil && res.PDF == nil {
		res.Mensaje = textoPagina(ses.pagina)
		return res, errors.New("la receta terminó sin descargar la factura")
	}
	return res, nil
}

func esErrorDeDatos(err error) bool {
	return strings.Contains(err.Error(), "falta el dato") || strings.Contains(err.Error(), "CAPTCHA")
}

var _ ports.EjecutorRecetas = (*Service)(nil)
