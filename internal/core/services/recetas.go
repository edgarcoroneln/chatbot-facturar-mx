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
			case variablePara(e.Valor, vars) != "":
				k := variablePara(e.Valor, vars)
				paso.Valor = "{{" + k + "}}"
				if k == "usuario_portal" {
					usuarioPortal = e.Valor
				}
			case reCampoCaptcha.MatchString(e.Selector + " " + e.Etiqueta):
				paso.Accion = domain.PasoCaptcha
				paso.ImagenSelector = e.ImagenCercana
				paso.Descripcion = "CAPTCHA " + desc
			case usuarioPortal == "" && siguienteEsContrasena(eventos, i):
				paso.Valor = "{{usuario_portal}}"
				usuarioPortal = e.Valor
			default:
				paso.Valor = e.Valor // dato fijo del portal (p. ej. una opción que siempre es igual)
			}
			r.Pasos = append(r.Pasos, paso)
		case "seleccionar":
			valor := e.Valor
			if k := variablePara(e.Valor, vars); k != "" {
				valor = "{{" + k + "}}"
			}
			r.Pasos = append(r.Pasos, domain.PasoReceta{Accion: domain.PasoSeleccionar, Selector: e.Selector, Valor: valor, Descripcion: "lista " + desc})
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
