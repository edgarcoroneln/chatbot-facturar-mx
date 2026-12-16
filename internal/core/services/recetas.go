package services

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// VariablesDeReceta junta los datos que una receta puede usar para una factura.
func VariablesDeReceta(f *domain.Factura, receptor map[string]interface{}, portal, permisoCRE, usuarioPortal, contrasenaPortal string) map[string]string {
	v := map[string]string{
		"portal":             portal,
		"folio":              f.FolioTicket,
		"codigo_facturacion": f.CodigoFacturacion,
		"total":              fmt.Sprintf("%.2f", f.Monto),
		"sucursal":           f.Sucursal,
		"rfc_comercio":       f.RFCComercio,
		"forma_pago":         f.FormaPago,
		"uso_cfdi":           f.UsoCFDI,
		"permiso_cre":        permisoCRE,
		"usuario_portal":     usuarioPortal,
		"contrasena_portal":  contrasenaPortal,
	}
	if !f.Fecha.IsZero() {
		v["fecha"] = f.Fecha.Format("02/01/2006")
	}
	for clave, origen := range map[string]string{"rfc": "rfc_receptor", "nombre": "nombre_receptor",
		"regimen": "regimen_receptor", "cp": "cp_receptor", "correo": "correo_receptor"} {
		if s, ok := receptor[origen].(string); ok {
			v[clave] = s
		}
	}
	if v["rfc"] == "" {
		v["rfc"] = f.RFCReceptor
	}
	if v["nombre"] == "" {
		v["nombre"] = f.NombreReceptor
	}
	return v
}

// DominioDe regresa el host de una URL ("" si no es válida).
func DominioDe(u string) string {
	p, err := url.Parse(strings.TrimSpace(u))
	if err != nil || p.Host == "" {
		return ""
	}
	return strings.ToLower(strings.TrimPrefix(p.Host, "www."))
}

func normalizarComparable(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	return strings.NewReplacer(" ", "", "-", "", "$", "", ",", "").Replace(s)
}

func mismoImporte(a, b string) bool {
	fa, ea := strconv.ParseFloat(strings.NewReplacer("$", "", ",", "", " ", "").Replace(a), 64)
	fb, eb := strconv.ParseFloat(strings.NewReplacer("$", "", ",", "", " ", "").Replace(b), 64)
	return ea == nil && eb == nil && math.Abs(fa-fb) < 0.005
}

// variablePara reconoce qué dato de la factura escribió el usuario en un campo.
func variablePara(valor string, vars map[string]string) string {
	if strings.TrimSpace(valor) == "" {
		return ""
	}
	claves := make([]string, 0, len(vars))
	for k := range vars {
		claves = append(claves, k)
	}
	sort.Strings(claves) // determinista
	n := normalizarComparable(valor)
	for _, k := range claves {
		if vars[k] != "" && normalizarComparable(vars[k]) == n {
			return k
		}
	}
	for _, k := range []string{"total"} {
		if vars[k] != "" && mismoImporte(valor, vars[k]) {
			return k
		}
	}
	// la fecha también puede escribirse como aaaa-mm-dd
	if f, err := time.Parse("02/01/2006", vars["fecha"]); err == nil && (valor == f.Format("2006-01-02") || valor == f.Format("02-01-2006")) {
		return "fecha"
	}
	return ""
}

var reCampoCaptcha = regexp.MustCompile(`(?i)captcha|seguridad|verificaci|code|codigo_imagen`)

// RecetaDesdeGrabacion convierte lo que el usuario hizo en el portal (modo «enséñame») en una
// receta: cada dato que escribió se sustituye por su variable ({{folio}}, {{rfc}}...), las
// contraseñas se vuelven {{contrasena_portal}} y el CAPTCHA se vuelve un paso para pedírselo.
// Regresa también el usuario y la contraseña que escribió, para guardarlos cifrados.
func RecetaDesdeGrabacion(urlInicio string, eventos []ports.EventoGrabado, vars map[string]string) (receta *domain.RecetaPortal, usuarioPortal, contrasenaPortal string) {
	r := &domain.RecetaPortal{Dominio: DominioDe(urlInicio), Origen: "grabada", Estado: domain.RecetaBorrador}
	r.Pasos = append(r.Pasos, domain.PasoReceta{Accion: domain.PasoIr, Valor: "{{portal}}", Descripcion: "abrir el portal"})

	eventos = LimpiarGrabacion(eventos)

	// El último valor de cada campo es el que cuenta (el usuario pudo corregir)
	ultimoLlenado := map[string]int{}
	for i, e := range eventos {
		if e.Tipo == "llenar" {
			ultimoLlenado[e.Selector] = i
		}
	}
	for i, e := range eventos {
		desc := strings.TrimSpace(e.Etiqueta)
		switch e.Tipo {
		case "llenar":
			if ultimoLlenado[e.Selector] != i || strings.TrimSpace(e.Valor) == "" {
				continue
			}
			paso := domain.PasoReceta{Accion: domain.PasoLlenar, Selector: e.Selector, Descripcion: "campo " + desc}
			switch {
			case strings.EqualFold(e.TipoCampo, "password"):
				paso.Valor = "{{contrasena_portal}}"
				contrasenaPortal = e.Valor
			case reCampoCaptcha.MatchString(e.Selector + " " + e.Etiqueta):
				paso.Accion = domain.PasoCaptcha
				paso.ImagenSelector = e.ImagenCercana
				paso.Descripcion = "CAPTCHA " + desc
			case usuarioPortal == "" && siguienteEsContrasena(eventos, i):
				paso.Valor = "{{usuario_portal}}"
				usuarioPortal = e.Valor
			case variablePara(e.Valor, vars) != "":
				k := variablePara(e.Valor, vars)
				paso.Valor = "{{" + k + "}}"
				if k == "usuario_portal" {
					usuarioPortal = e.Valor
				}
			case variableSinCeros(e.Valor, vars) != "":
				paso.Valor = "{{" + variableSinCeros(e.Valor, vars) + "|sin_ceros}}"
			case e.TipoCampo == "autocompletar" && variableContenida(e.Valor, vars) != "":
				// campo que sugiere opciones al escribir (p. ej. la estación): se escribe el dato y se
				// elige la sugerencia
				paso.Valor = "{{" + variableContenida(e.Valor, vars) + "}}"
			default:
				paso.Valor = e.Valor // dato fijo del portal (p. ej. una opción que siempre es igual)
			}
			if e.TipoCampo == "autocompletar" {
				paso.Tipo = "autocompletar"
			}
			paso.Opcional = e.Opcional
			r.Pasos = append(r.Pasos, paso)
		case "seleccionar":
			valor := e.Valor
			if k := variablePara(e.Valor, vars); k != "" {
				valor = "{{" + k + "}}"
			} else if k := variableDeOpcion(e.Texto, vars); k != "" {
				valor = "{{" + k + "}}" // "G03 - Gastos en general" -> {{uso_cfdi}}
			}
			r.Pasos = append(r.Pasos, domain.PasoReceta{Accion: domain.PasoSeleccionar, Selector: e.Selector, Valor: valor, Descripcion: "lista " + desc, Opcional: e.Opcional})
		case "clic":
			r.Pasos = append(r.Pasos, domain.PasoReceta{Accion: domain.PasoClic, Selector: e.Selector, Descripcion: "botón " + desc})
		case "descarga":
			tipo := "pdf"
			if strings.HasSuffix(strings.ToLower(e.Valor), ".xml") {
				tipo = "xml"
			}
			// el clic que disparó la descarga se convierte en el paso de descarga
			if n := len(r.Pasos); n > 0 && r.Pasos[n-1].Accion == domain.PasoClic && r.Pasos[n-1].Selector == e.Selector {
				r.Pasos = r.Pasos[:n-1]
			}
			r.Pasos = append(r.Pasos, domain.PasoReceta{Accion: domain.PasoDescargar, Selector: e.Selector, Tipo: tipo, Descripcion: "descargar " + strings.ToUpper(tipo)})
		}
	}
	return r, usuarioPortal, contrasenaPortal
}

// variableSinCeros reconoce un número escrito sin los ceros a la izquierda del ticket
// ("669692" para el folio "000000669692").
func variableSinCeros(valor string, vars map[string]string) string {
	v := strings.TrimSpace(valor)
	if v == "" || strings.HasPrefix(v, "0") || strings.Trim(v, "0123456789") != "" {
		return ""
	}
	for _, k := range []string{"folio", "codigo_facturacion"} {
		if d := vars[k]; d != "" && d != v && strings.TrimLeft(d, "0") == v {
			return k
		}
	}
	return ""
}

// variableContenida: el dato aparece dentro del texto (sugerencias tipo "PL/1751/EXP/ES/2015: ESTACIÓN").
func variableContenida(valor string, vars map[string]string) string {
	n := normalizarComparable(valor)
	mejor := ""
	for _, k := range []string{"permiso_cre", "rfc_comercio", "sucursal", "folio", "codigo_facturacion", "rfc"} {
		if d := normalizarComparable(vars[k]); len(d) >= 4 && strings.Contains(n, d) && len(d) > len(normalizarComparable(vars[mejor])) {
			mejor = k
		}
	}
	return mejor
}

// variableDeOpcion: la opción elegida empieza con la clave del dato ("G03 - Gastos en general").
func variableDeOpcion(texto string, vars map[string]string) string {
	t := strings.ToUpper(strings.TrimSpace(texto))
	for _, k := range []string{"uso_cfdi", "regimen", "forma_pago"} {
		d := strings.ToUpper(strings.TrimSpace(vars[k]))
		if d != "" && strings.HasPrefix(t, d) && (len(t) == len(d) || !esAlfanumerico(t[len(d)])) {
			return k
		}
	}
	return ""
}

func esAlfanumerico(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

// LimpiarGrabacion quita de lo grabado los reintentos y desvíos del usuario, para que la receta
// sea solo el camino que funcionó:
//   - Si el usuario regresa a un botón/enlace que ya había pulsado (otro intento de iniciar sesión,
//     volver a «Nueva factura» después de corregir sus datos fiscales...), todo lo que hizo entre
//     las dos veces fue un intento fallido o un desvío y se quita. Los campos llenados en la misma
//     página donde empezó el desvío se conservan (p. ej. la contraseña corregida), como opcionales.
//   - Clics seguidos en el mismo botón cuentan como uno.
//   - Lo que pasa después de la última descarga (cerrar sesión) no hace falta.
func LimpiarGrabacion(eventos []ports.EventoGrabado) []ports.EventoGrabado {
	ultimaDescarga := -1
	for i, e := range eventos {
		if e.Tipo == "descarga" {
			ultimaDescarga = i
		}
	}
	if ultimaDescarga >= 0 {
		eventos = eventos[:ultimaDescarga+1]
	}

	var out []ports.EventoGrabado
	for i := 0; i < len(eventos); i++ {
		e := eventos[i]
		if e.Tipo == "clic" {
			// última vez que pulsó este mismo botón, sin cruzar una descarga
			j := -1
			for k := i + 1; k < len(eventos); k++ {
				if eventos[k].Tipo == "descarga" {
					break
				}
				if eventos[k].Tipo == "clic" && eventos[k].Selector == e.Selector {
					j = k
				}
			}
			if j > i {
				for _, x := range eventos[i:j] {
					if (x.Tipo == "llenar" || x.Tipo == "seleccionar") && x.URL == e.URL {
						if x.Selector != e.Selector {
							x.Opcional = x.Opcional || !mismaPaginaSegura(e.URL)
							out = append(out, x)
						}
					}
				}
				i = j - 1 // seguir desde la última vez que lo pulsó
				continue
			}
		}
		if n := len(out); n > 0 && e.Tipo == "clic" && out[n-1].Tipo == "clic" && out[n-1].Selector == e.Selector {
			continue
		}
		out = append(out, e)
	}
	return out
}

// mismaPaginaSegura: si el portal cambia de dirección en cada pantalla, un campo con la misma URL
// es de la misma pantalla. Los portales que nunca cambian de dirección (formularios .aspx con
// postback) no permiten asegurarlo; ahí los campos conservados quedan como opcionales.
func mismaPaginaSegura(url string) bool {
	return url != "" && !strings.Contains(strings.ToLower(url), ".aspx")
}

// siguienteEsContrasena: el campo de texto justo antes de una contraseña es el usuario.
func siguienteEsContrasena(eventos []ports.EventoGrabado, i int) bool {
	for _, e := range eventos[i+1:] {
		if e.Tipo == "llenar" && e.Selector != eventos[i].Selector {
			return strings.EqualFold(e.TipoCampo, "password")
		}
	}
	return false
}

// RecetaCompleta indica si la receta descarga la factura (al menos un archivo).
func RecetaCompleta(r *domain.RecetaPortal) bool {
	for _, p := range r.Pasos {
		if p.Accion == domain.PasoDescargar {
			return true
		}
	}
	return false
}

// DescribirReceta resume la receta para que el usuario la apruebe.
func DescribirReceta(r *domain.RecetaPortal) string {
	var sb strings.Builder
	for i, p := range r.Pasos {
		linea := ""
		switch p.Accion {
		case domain.PasoIr:
			linea = "Abrir el portal"
		case domain.PasoLlenar:
			linea = fmt.Sprintf("Escribir %s en %s", textoValor(p.Valor), strings.TrimPrefix(p.Descripcion, "campo "))
		case domain.PasoSeleccionar:
			linea = fmt.Sprintf("Elegir %s en %s", textoValor(p.Valor), strings.TrimPrefix(p.Descripcion, "lista "))
		case domain.PasoClic:
			linea = "Clic en " + strings.TrimPrefix(p.Descripcion, "botón ")
		case domain.PasoCaptcha:
			linea = "Pedirte el CAPTCHA"
		case domain.PasoDescargar:
			linea = "Descargar el " + strings.ToUpper(p.Tipo)
		case domain.PasoEsperar:
			linea = "Esperar " + p.Descripcion
		}
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, strings.TrimSpace(linea)))
	}
	return sb.String()
}

func textoValor(v string) string {
	if m := domain.ReVariable.FindStringSubmatch(v); m != nil {
		if d, ok := domain.VariablesReceta[m[1]]; ok {
			return "«" + d + "»"
		}
		return "«" + m[1] + "»"
	}
	return "«" + v + "»"
}
