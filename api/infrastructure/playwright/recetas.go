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
	"path/filepath"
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
	esperaVisible  = 30 * time.Second // lo que puede tardar el portal en mostrar algo que ya está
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
		// del tamaño de una pantalla de escritorio, como cuando se grabó la receta
		Viewport: &playwright.Size{Width: 1440, Height: 900},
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
	// Si el selector coincide con varias copias (p. ej. el menú de escritorio y el de celular),
	// usar la que se ve.
	loc := func() playwright.Locator { return primeraVisible(pagina, p.Selector) }
	ms := playwright.Float(float64(esperaPaso.Milliseconds()))
	// Si el elemento no aparece en pocos segundos, el portal probablemente cambió: fallar rápido
	// para que la reparación entre sin esperar todo el tiempo de la acción.
	switch p.Accion {
	case domain.PasoLlenar, domain.PasoSeleccionar, domain.PasoClic, domain.PasoCaptcha, domain.PasoDescargar:
		if err := loc().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateAttached,
			Timeout: playwright.Float(float64(esperaExiste.Milliseconds()))}); err != nil {
			return fmt.Errorf("no encontré %q en la página: %w", p.Descripcion, errNoEncontrado)
		}
	}
	// Un enlace que existe pero no se ve (dentro de un menú que se abre al pasar el mouse,
	// o colapsado): ir directo a su dirección en vez de esperar a que aparezca.
	if p.Accion == domain.PasoClic && !visible(pagina, p.Selector) {
		if href := enlaceDirecto(primeraVisible(pagina, p.Selector)); href != "" {
			log.Printf("Receta: %q no se ve; abro su enlace directamente", p.Descripcion)
			_, err := pagina.Goto(absoluta(pagina.URL(), href), playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateLoad,
				Timeout: playwright.Float(float64(esperaNavegar.Milliseconds()))})
			return err
		}
	}
	// El elemento está pero todavía no se ve (el portal sigue cargando, p. ej. tras «Agregar
	// Ticket»): esperarlo. No es un cambio del portal, así que no se repara.
	switch p.Accion {
	case domain.PasoLlenar, domain.PasoSeleccionar, domain.PasoClic, domain.PasoDescargar:
		if err := pagina.Locator(p.Selector + " >> visible=true").First().WaitFor(playwright.LocatorWaitForOptions{
			State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(float64(esperaVisible.Milliseconds()))}); err != nil {
			return fmt.Errorf("%q está en la página pero no apareció en %v", p.Descripcion, esperaVisible)
		}
	}

	switch p.Accion {
	case domain.PasoIr:
		_, err := pagina.Goto(valor, playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateLoad,
			Timeout: playwright.Float(float64(esperaNavegar.Milliseconds()))})
		return err
	case domain.PasoLlenar:
		if p.Tipo == "autocompletar" {
			return llenarAutocompletar(pagina, loc(), valor)
		}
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
	if err := seguirPasos(ses, r, vars, h, res); err != nil {
		return res, err
	}
	if res.XML == nil && res.PDF == nil {
		res.Mensaje = textoPagina(ses.pagina)
		return res, errors.New("la receta terminó sin descargar la factura")
	}
	return res, nil
}

// seguirPasos hace los pasos de la receta en la sesión: repara los que fallan si hay
// reparador, salta el CAPTCHA que no aparece y lo resuelve si aparece al enviar.
func seguirPasos(ses *sesionNavegador, r *domain.RecetaPortal, vars map[string]string, h ports.ManejadorEjecucion, res *ports.ResultadoEjecucion) error {
	captchaSaltado := -1 // CAPTCHA que el portal no mostró (algunos lo piden solo tras un intento fallido)
	for i, paso := range r.Pasos {
		if paso.Accion == domain.PasoCaptcha && paso.Selector != "" && !visible(ses.pagina, paso.Selector) {
			log.Printf("Receta %s: el portal no mostró el CAPTCHA (paso %d); sigo sin él", r.Dominio, i+1)
			captchaSaltado = i
			continue
		}
		err := hacerPaso(ses, paso, vars, h, res)
		// Reparar solo si el elemento ya no existe (el portal cambió). Si existe pero tardó o no
		// respondió, otro elemento «parecido» llevaría la receta por un camino equivocado.
		if err != nil && h.Reparar != nil && paso.Selector != "" && errors.Is(err, errNoEncontrado) {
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
			guardarDepuracion(ses.pagina, r.Dominio, i+1)
			return &ports.ErrPasoFallido{Indice: i, Paso: paso, Detalle: err.Error()}
		}
		if paso.Accion == domain.PasoClic {
			log.Printf("Receta %s: tras el paso %d (%s) la página es %s", r.Dominio, i+1, paso.Descripcion, rutaSinConsulta(ses.pagina.URL()))
		}
		// Tras enviar el formulario, el portal puede aparecer pidiendo el CAPTCHA que antes no
		// mostró: repetir ese bloque (usuario, contraseña, CAPTCHA, clic) ya con él.
		if paso.Accion == domain.PasoClic && captchaSaltado >= 0 {
			c := captchaSaltado
			captchaSaltado = -1
			if visible(ses.pagina, r.Pasos[c].Selector) {
				desde := inicioDeBloque(r.Pasos, c)
				log.Printf("Receta %s: el portal pidió el CAPTCHA al enviar; repito los pasos %d a %d", r.Dominio, desde+1, i+1)
				for j := desde; j <= i; j++ {
					if err := hacerPaso(ses, r.Pasos[j], vars, h, res); err != nil && !r.Pasos[j].Opcional {
						res.Mensaje = textoPagina(ses.pagina)
						return &ports.ErrPasoFallido{Indice: j, Paso: r.Pasos[j], Detalle: err.Error()}
					}
				}
			}
		}
	}
	return nil
}

// guardarDepuracion deja una captura y el HTML de la página donde falló la receta, en
// DIR_DEPURACION (por omisión ./data/depuracion, que no se sube al repositorio).
func guardarDepuracion(pagina playwright.Page, dominio string, paso int) {
	dir := os.Getenv("DIR_DEPURACION")
	if dir == "" {
		dir = filepath.Join("data", "depuracion")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	base := filepath.Join(dir, fmt.Sprintf("%s-paso%d", dominio, paso))
	if _, err := pagina.Screenshot(playwright.PageScreenshotOptions{Path: playwright.String(base + ".png"), FullPage: playwright.Bool(true)}); err == nil {
		log.Printf("Receta %s: falló en %s; captura en %s.png", dominio, rutaSinConsulta(pagina.URL()), base)
	}
	if html, err := pagina.Content(); err == nil {
		os.WriteFile(base+".html", []byte(html), 0o600)
	}
}

// rutaSinConsulta quita la parte "?..." de una dirección, que puede traer datos de sesión.
func rutaSinConsulta(u string) string {
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		return u[:i]
	}
	return u
}

// errNoEncontrado: el elemento del paso no existe en la página (el portal cambió).
var errNoEncontrado = errors.New("el elemento no existe")

// primeraVisible es la primera coincidencia visible del selector, o la primera a secas si
// ninguna se ve todavía.
func primeraVisible(pagina playwright.Page, selector string) playwright.Locator {
	vis := pagina.Locator(selector + " >> visible=true")
	if n, err := vis.Count(); err == nil && n > 0 {
		return vis.First()
	}
	return pagina.Locator(selector).First()
}

// visible espera unos segundos a que alguna copia del elemento se vea en la página.
func visible(pagina playwright.Page, selector string) bool {
	return pagina.Locator(selector+" >> visible=true").First().WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(float64(esperaExiste.Milliseconds()))}) == nil
}

// enlaceDirecto da el href de un enlace que se puede abrir sin hacer clic ("" si es un botón,
// un ancla "#" o código javascript:, que necesitan el clic real).
func enlaceDirecto(loc playwright.Locator) string {
	v, err := loc.Evaluate(`el => (el.tagName === 'A' && el.getAttribute('href')) || ''`, nil)
	href, _ := v.(string)
	href = strings.TrimSpace(href)
	if err != nil || href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(strings.ToLower(href), "javascript:") {
		return ""
	}
	return href
}

// inicioDeBloque es el primer paso del formulario que contiene al paso c: los campos que lo
// preceden hasta la última navegación o clic.
func inicioDeBloque(pasos []domain.PasoReceta, c int) int {
	j := c
	for j > 0 {
		switch pasos[j-1].Accion {
		case domain.PasoLlenar, domain.PasoSeleccionar, domain.PasoCaptcha:
			j--
			continue
		}
		break
	}
	return j
}

// sugerencias de los controles de autocompletar más comunes
const selectorSugerencias = `.rcbList li, li.rcbItem, [role=option], .ui-menu-item, .autocomplete-suggestion, .tt-suggestion, .select2-results__option`

// llenarAutocompletar escribe tecla por tecla (estos controles buscan al escribir) y elige la
// sugerencia que contiene el dato. Si no aparece ninguna, deja lo escrito.
func llenarAutocompletar(pagina playwright.Page, campo playwright.Locator, valor string) error {
	ms := playwright.Float(float64(esperaPaso.Milliseconds()))
	if err := campo.Fill("", playwright.LocatorFillOptions{Timeout: ms}); err != nil {
		return err
	}
	if err := campo.PressSequentially(valor, playwright.LocatorPressSequentiallyOptions{Delay: playwright.Float(40), Timeout: ms}); err != nil {
		return err
	}
	sugerencia := pagina.Locator(selectorSugerencias).Filter(playwright.LocatorFilterOptions{HasText: valor}).First()
	if err := sugerencia.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(6000)}); err != nil {
		log.Printf("Autocompletar: no apareció una sugerencia con %q; dejo lo escrito", recortar(valor, 40))
		return campo.Press("Tab")
	}
	if err := sugerencia.Click(playwright.LocatorClickOptions{Timeout: ms}); err != nil {
		return err
	}
	pagina.WaitForLoadState(playwright.PageWaitForLoadStateOptions{State: playwright.LoadStateNetworkidle, Timeout: playwright.Float(5000)})
	return nil
}

var _ ports.EjecutorRecetas = (*Service)(nil)
