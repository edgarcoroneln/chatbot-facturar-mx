package playwright

// Modo explorador: el agente (un modelo de lenguaje) ve la lista de elementos de la página y decide
// qué hacer en cada paso hasta descargar la factura. Cada acción que funciona se guarda como paso de
// receta, para que la próxima vez se repita sin IA.
//
// Privacidad: el agente solo ve las etiquetas de la página y los NOMBRES de las variables
// ({{folio}}, {{rfc}}...), nunca los valores del usuario.

import (
	"fmt"
	"log"
	"regexp"
	"sort"
	"strings"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

func variablesDisponibles(vars map[string]string) []string {
	var nombres []string
	for k, v := range vars {
		if v != "" && k != "portal" {
			nombres = append(nombres, k)
		}
	}
	sort.Strings(nombres)
	return nombres
}

// pasoDesdeAccion convierte la decisión del agente en un paso de receta.
func pasoDesdeAccion(a ports.AccionAgente, el ports.ElementoPagina, vars map[string]string) (domain.PasoReceta, error) {
	p := domain.PasoReceta{Selector: el.Selector, Descripcion: el.Etiqueta}
	variable := strings.Trim(strings.TrimSpace(a.Variable), "{}")
	usarVariable := func() error {
		if variable == "" {
			return fmt.Errorf("el agente no dijo qué dato escribir en %q", el.Etiqueta)
		}
		if _, ok := domain.VariablesReceta[variable]; !ok {
			p.Valor = a.Variable // valor fijo (p. ej. "Persona Moral")
			return nil
		}
		if vars[variable] == "" {
			return fmt.Errorf("no tengo el dato %q", variable)
		}
		p.Valor = "{{" + variable + "}}"
		return nil
	}
	switch a.Accion {
	case "llenar":
		p.Accion = domain.PasoLlenar
		if el.Tipo == "captcha" {
			p.Accion = domain.PasoCaptcha
			return p, nil
		}
		if el.Tipo == "password" {
			variable = "contrasena_portal"
		}
		return p, usarVariable()
	case "seleccionar":
		p.Accion = domain.PasoSeleccionar
		return p, usarVariable()
	case "captcha":
		if el.Tipo != "captcha" {
			return p, fmt.Errorf("%q no es un CAPTCHA; no se lo pidas al usuario", el.Etiqueta)
		}
		p.Accion = domain.PasoCaptcha
		return p, nil
	case "clic":
		p.Accion = domain.PasoClic
		return p, nil
	case "descargar":
		p.Accion = domain.PasoDescargar
		p.Tipo = "pdf"
		if strings.Contains(strings.ToLower(el.Etiqueta), "xml") {
			p.Tipo = "xml"
		}
		return p, nil
	}
	return p, fmt.Errorf("acción desconocida %q", a.Accion)
}

// sinonimos reconoce, por la etiqueta del campo, qué dato pide el portal. El orden importa: lo
// más específico primero. Lo que no se reconozca aquí lo decide el modelo.
var sinonimos = []struct {
	re       *regexp.Regexp
	variable string
}{
	{regexp.MustCompile(`(?i)uso.*cfdi|cfdi.*uso`), "uso_cfdi"},
	{regexp.MustCompile(`(?i)r\.?f\.?c.*(emisor|estaci|comercio|sucursal|tienda)`), "rfc_comercio"},
	{regexp.MustCompile(`(?i)\br\.?f\.?c\b`), "rfc"},
	{regexp.MustCompile(`(?i)web\s*-?id|id\s*web|c[oó]digo\s+(de\s+)?factura|id\s+(de\s+)?factura|clave\s+de\s+factura`), "codigo_facturacion"},
	{regexp.MustCompile(`(?i)folio|n[uú]m(ero)?\.?\s*(de\s+)?ticket|\bticket\b|transacci[oó]n|no\.?\s*de\s*venta`), "folio"},
	{regexp.MustCompile(`(?i)\btotal\b|importe|monto`), "total"},
	{regexp.MustCompile(`(?i)raz[oó]n\s+social|nombre\s+(o|y)\s+raz|^nombre`), "nombre"},
	{regexp.MustCompile(`(?i)c[oó]digo\s+postal|^c\.?\s?p\.?$`), "cp"},
	{regexp.MustCompile(`(?i)r[eé]gimen`), "regimen"},
	{regexp.MustCompile(`(?i)forma\s+de\s+pago`), "forma_pago"},
	{regexp.MustCompile(`(?i)permiso`), "permiso_cre"},
	{regexp.MustCompile(`(?i)estaci[oó]n|sucursal|tienda`), "sucursal"},
	{regexp.MustCompile(`(?i)fecha`), "fecha"},
	{regexp.MustCompile(`(?i)correo|e-?mail`), "correo"},
}

// variablePorEtiqueta decide el dato de un campo por su etiqueta ("" si no lo reconoce).
func variablePorEtiqueta(el ports.ElementoPagina, hayContrasena bool) string {
	if el.Tipo == "password" {
		return "contrasena_portal"
	}
	etiqueta := strings.TrimSpace(el.Etiqueta)
	// en una pantalla de inicio de sesión, el campo de usuario/correo es la cuenta del portal
	if hayContrasena && regexp.MustCompile(`(?i)usuario|correo|e-?mail|login|cuenta`).MatchString(etiqueta) {
		return "usuario_portal"
	}
	for _, s := range sinonimos {
		if s.re.MatchString(etiqueta) {
			return s.variable
		}
	}
	return ""
}

var reDescarga = regexp.MustCompile(`(?i)\bxml\b|\bpdf\b`)

// accionPorReglas resuelve lo evidente sin preguntar al modelo: CAPTCHA, campos reconocidos y
// enlaces de descarga. Regresa ok=false si hay que preguntarle.
func accionPorReglas(elementos []ports.ElementoPagina, hechos map[string]bool, vars map[string]string, descargados map[string]bool) (ports.AccionAgente, bool) {
	hayContrasena := false
	for _, e := range elementos {
		if e.Tipo == "password" {
			hayContrasena = true
		}
	}
	for _, e := range elementos {
		if hechos[e.Selector] {
			continue
		}
		switch e.Tipo {
		case "captcha":
			return ports.AccionAgente{Accion: "captcha", Elemento: e.Indice, Razon: "CAPTCHA (reglas)"}, true
		case "input", "password", "select":
			if v := variablePorEtiqueta(e, hayContrasena); v != "" && vars[v] != "" {
				accion := "llenar"
				if e.Tipo == "select" {
					accion = "seleccionar"
				}
				return ports.AccionAgente{Accion: accion, Elemento: e.Indice, Variable: v, Razon: "campo reconocido (reglas)"}, true
			}
		}
	}
	for _, e := range elementos {
		if (e.Tipo == "link" || e.Tipo == "button") && reDescarga.MatchString(e.Etiqueta) && !hechos[e.Selector] {
			tipo := strings.ToLower(reDescarga.FindString(e.Etiqueta))
			if !descargados[tipo] {
				return ports.AccionAgente{Accion: "descargar", Elemento: e.Indice, Razon: "descarga " + tipo + " (reglas)"}, true
			}
		}
	}
	return ports.AccionAgente{}, false
}

const maxFallasSeguidas = 5

// pideCuenta indica que la página es un inicio de sesión: tiene un campo de contraseña.
func pideCuenta(elementos []ports.ElementoPagina) bool {
	for _, e := range elementos {
		if e.Tipo == "password" {
			return true
		}
	}
	return false
}

// marcarElementos agrega a la etiqueta "(ya hecho)" para que el modelo no repita acciones.
func marcarElementos(elementos []ports.ElementoPagina, hechos map[string]bool) []ports.ElementoPagina {
	out := make([]ports.ElementoPagina, len(elementos))
	for i, e := range elementos {
		if hechos[e.Selector] {
			e.Etiqueta += " (ya hecho)"
		}
		out[i] = e
	}
	return out
}

// Explorar navega un portal nuevo hasta descargar la factura. Es un agente híbrido: las reglas
// resuelven lo evidente (CAPTCHA, campos reconocidos por su etiqueta, enlaces XML/PDF) y el modelo
// decide lo demás (qué botón continuar, campos desconocidos). Cada acción que funciona queda como
// paso de receta.
func (s *Service) Explorar(urlInicio, objetivo string, vars map[string]string, agente ports.AgenteNavegador, h ports.ManejadorEjecucion) (*ports.ResultadoEjecucion, error) {
	if agente == nil {
		return nil, fmt.Errorf("no hay agente configurado")
	}
	ses, err := s.nuevaSesion()
	if err != nil {
		return nil, err
	}
	defer ses.cerrar()
	res := &ports.ResultadoEjecucion{}
	inicio := domain.PasoReceta{Accion: domain.PasoIr, Valor: "{{portal}}", Descripcion: "abrir el portal"}
	v := map[string]string{}
	for k, val := range vars {
		v[k] = val
	}
	v["portal"] = urlInicio
	if err := hacerPaso(ses, inicio, v, h, res); err != nil {
		return res, err
	}
	res.PasosExplorados = append(res.PasosExplorados, inicio)

	var historial []string
	nombres := variablesDisponibles(v)
	hechos := map[string]bool{} // selectores ya usados en la página actual
	urlActual := ses.pagina.URL()
	descargados := map[string]bool{}
	repetidas := map[string]int{}
	fallasSeguidas := 0 // acciones del modelo que no funcionaron, una tras otra
	for paso := 0; paso < maxPasosAgente; paso++ {
		if res.XML != nil && res.PDF != nil {
			return res, nil
		}
		if u := ses.pagina.URL(); u != urlActual { // página nueva: los campos son otros
			urlActual = u
			hechos = map[string]bool{}
		}
		elementos, err := listarElementos(ses.pagina)
		if err != nil {
			return res, err
		}
		if pideCuenta(elementos) && (v["usuario_portal"] == "" || v["contrasena_portal"] == "") {
			res.Mensaje = textoPagina(ses.pagina)
			return res, ports.ErrRequiereCuenta
		}
		if fallasSeguidas >= maxFallasSeguidas {
			break
		}
		accion, porReglas := accionPorReglas(elementos, hechos, v, descargados)
		if !porReglas {
			accion, err = agente.SiguienteAccion(objetivo, nombres, marcarElementos(elementos, hechos), textoPagina(ses.pagina), historial)
			if err != nil {
				return res, fmt.Errorf("el agente no pudo decidir: %w", err)
			}
		}
		log.Printf("Agente: %s elemento %d variable %q (%s)", accion.Accion, accion.Elemento, accion.Variable, accion.Razon)
		if accion.Accion == "terminar" {
			break
		}
		if accion.Elemento < 0 || accion.Elemento >= len(elementos) {
			historial = append(historial, fmt.Sprintf("ERROR: el elemento %d no existe", accion.Elemento))
			fallasSeguidas++
			continue
		}
		el := elementos[accion.Elemento]
		clave := accion.Accion + el.Selector + urlActual
		if repetidas[clave]++; repetidas[clave] > 2 {
			historial = append(historial, fmt.Sprintf("ERROR: ya intentaste %s en %q varias veces; elige otra cosa", accion.Accion, el.Etiqueta))
			hechos[el.Selector] = true
			fallasSeguidas++
			continue
		}
		// si el modelo quiere escribir en un CAPTCHA, es un CAPTCHA
		if el.Tipo == "captcha" && accion.Accion == "llenar" {
			accion.Accion = "captcha"
		}
		p, err := pasoDesdeAccion(accion, el, v)
		if err == nil {
			err = hacerPaso(ses, p, v, h, res)
		}
		if err != nil {
			historial = append(historial, fmt.Sprintf("ERROR al hacer %s en [%d] %q: %v", accion.Accion, accion.Elemento, el.Etiqueta, recortar(err.Error(), 120)))
			fallasSeguidas++
			continue
		}
		hechos[el.Selector] = true
		fallasSeguidas = 0
		if p.Accion == domain.PasoDescargar {
			if res.XML != nil {
				descargados["xml"] = true
			}
			if res.PDF != nil {
				descargados["pdf"] = true
			}
		}
		res.PasosExplorados = append(res.PasosExplorados, p)
		historial = append(historial, fmt.Sprintf("OK %s en %q %s", accion.Accion, el.Etiqueta, p.Valor))
	}
	res.Mensaje = textoPagina(ses.pagina)
	if res.XML == nil && res.PDF == nil {
		return res, fmt.Errorf("el agente no llegó a descargar la factura")
	}
	return res, nil
}

func recortar(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
