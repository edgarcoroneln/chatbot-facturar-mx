package services

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DatosTicket son los datos que SÍ vienen impresos en un ticket. La factura se pide en el portal
// del comercio que emitió el ticket, siguiendo las instrucciones impresas en él; el portal pide
// datos para localizar la compra (folio, código de facturación, total, fecha...). Los datos del
// receptor (RFC, nombre, régimen, CP) NO vienen en el ticket: son los del usuario.
type DatosTicket struct {
	Comercio          string
	RFCComercio       string // RFC del comercio que emite la factura, si aparece
	PortalFacturacion string // dirección del portal de facturación impresa en el ticket
	Instrucciones     string // pasos para facturar impresos en el ticket
	Folio             string // folio / número de ticket / transacción
	CodigoFacturacion string // código o ID de facturación (p. ej. "Web ID")
	Sucursal          string // tienda o estación
	Fecha             time.Time
	Total             float64
	FormaPago         string // efectivo, tarjeta... (o clave SAT si se reconoce)
	CorreoComercio    string
	PermisoCRE        string // permiso de la CRE de la gasolinera (p. ej. PL/1751/EXP/ES/2015)
}

// Faltantes regresa los datos indispensables que no se pudieron leer del ticket.
func (d DatosTicket) Faltantes() []string {
	var f []string
	if d.Comercio == "" {
		f = append(f, "nombre del comercio")
	}
	if d.Total <= 0 {
		f = append(f, "total")
	}
	if d.Fecha.IsZero() {
		f = append(f, "fecha")
	}
	return f
}

// Textos que los modelos ponen cuando un dato no aparece: se tratan como vacíos.
var marcadoresVacio = map[string]bool{
	"": true, "vacio": true, "vacío": true, "n/a": true, "na": true, "null": true, "nil": true,
	"none": true, "-": true, "--": true, "desconocido": true, "no aparece": true, "no disponible": true,
	"no visible": true, "sin dato": true, "ninguno": true, "unknown": true, "no especificado": true,
}

// texto convierte cualquier valor del JSON del modelo a texto limpio ("" si es un marcador vacío).
func texto(v interface{}) string {
	var s string
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		s = x
	case float64:
		if x == math.Trunc(x) {
			s = strconv.FormatInt(int64(x), 10)
		} else {
			s = strconv.FormatFloat(x, 'f', -1, 64)
		}
	case bool:
		return ""
	case []interface{}:
		partes := make([]string, 0, len(x))
		for _, p := range x {
			if t := texto(p); t != "" {
				partes = append(partes, t)
			}
		}
		s = strings.Join(partes, "\n")
	default:
		s = fmt.Sprint(x)
	}
	s = strings.TrimSpace(s)
	if marcadoresVacio[strings.ToLower(strings.Trim(s, ".\"' "))] {
		return ""
	}
	return s
}

// primero regresa el primer valor no vacío entre varias claves posibles.
func primero(datos map[string]interface{}, claves ...string) string {
	for _, c := range claves {
		if t := texto(datos[c]); t != "" {
			return t
		}
	}
	return ""
}

var reNumero = regexp.MustCompile(`-?\d[\d,]*(?:\.\d+)?`)

// importe acepta 125.5, "125.50", "$1,234.50", "MXN 1,234.50", "1 234,50" no se intenta.
func importe(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		m := reNumero.FindString(strings.ReplaceAll(x, " ", ""))
		if m == "" {
			return 0
		}
		f, err := strconv.ParseFloat(strings.ReplaceAll(m, ",", ""), 64)
		if err != nil {
			return 0
		}
		return f
	}
	return 0
}

var formatosFecha = []string{
	"2006-01-02", "2006/01/02", "02/01/2006", "02-01-2006", "02.01.2006", "02/01/06", "02-01-06",
	"2006-01-02 15:04:05", "2006-01-02T15:04:05", "02/01/2006 15:04", "02/01/2006 15:04:05",
}

// fechaTicket interpreta la fecha del ticket (en México el día va primero).
func fechaTicket(v interface{}) time.Time {
	s := texto(v)
	if s == "" {
		return time.Time{}
	}
	for _, f := range formatosFecha {
		if t, err := time.ParseInLocation(f, s, time.Local); err == nil {
			if t.Year() < 100 {
				t = t.AddDate(2000, 0, 0)
			}
			return t
		}
	}
	return time.Time{}
}

var (
	reRFCComercio = regexp.MustCompile(`^[A-ZÑ&]{3,4}\d{6}[A-Z0-9]{3}$`)
	reURL         = regexp.MustCompile(`(?i)((?:https?://)?(?:www\.)?[a-z0-9-]+(?:\.[a-z0-9-]+)+(?:/[^\s"']*)?)`)
	reCorreoTkt   = regexp.MustCompile(`^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$`)
)

// normalizarPortal deja la dirección del portal como URL utilizable ("https://...").
func normalizarPortal(s string) string {
	m := reURL.FindString(s)
	if m == "" || !strings.Contains(m, ".") {
		return ""
	}
	m = strings.TrimRight(m, ".,;)")
	if !strings.HasPrefix(strings.ToLower(m), "http") {
		m = "https://" + m
	}
	return m
}

// NormalizarDatosTicket convierte la respuesta del modelo de visión en DatosTicket sin suponer
// tipos: un dato raro o ausente queda vacío, nunca detiene el proceso.
func NormalizarDatosTicket(datos map[string]interface{}) DatosTicket {
	if datos == nil {
		return DatosTicket{}
	}
	// El modelo a veces acentúa las claves ("codigo_facturación"): se normalizan.
	limpio := make(map[string]interface{}, len(datos))
	for k, v := range datos {
		limpio[sinAcentos.Replace(strings.ToLower(strings.TrimSpace(k)))] = v
	}
	datos = limpio
	d := DatosTicket{
		Comercio:          primero(datos, "comercio", "nombre_comercio", "tienda_nombre", "emisor"),
		Folio:             primero(datos, "folio", "numero_ticket", "no_ticket", "ticket", "transaccion", "numero_transaccion"),
		CodigoFacturacion: primero(datos, "codigo_facturacion", "id_facturacion", "web_id", "codigo_web", "referencia"),
		Sucursal:          primero(datos, "sucursal", "tienda", "estacion", "numero_tienda"),
		Instrucciones:     primero(datos, "instrucciones_facturacion", "instrucciones", "pasos_facturacion"),
		FormaPago:         primero(datos, "forma_pago", "metodo_pago_ticket", "pago"),
	}

	if rfc := strings.ToUpper(strings.ReplaceAll(primero(datos, "rfc_comercio", "rfc_emisor"), " ", "")); reRFCComercio.MatchString(rfc) {
		d.RFCComercio = rfc
	}
	if c := strings.ToLower(primero(datos, "correo_comercio", "correo_facturacion")); reCorreoTkt.MatchString(c) {
		d.CorreoComercio = c
	}
	d.PortalFacturacion = normalizarPortal(primero(datos, "portal_facturacion", "url_facturacion", "sitio_facturacion", "pagina_facturacion"))
	if d.PortalFacturacion == "" && d.Instrucciones != "" {
		d.PortalFacturacion = normalizarPortal(d.Instrucciones)
	}

	for _, clave := range []string{"total", "monto", "importe", "total_pagado"} {
		if v := importe(datos[clave]); v > 0 {
			d.Total = math.Round(v*100) / 100
			break
		}
	}
	for _, clave := range []string{"fecha", "fecha_compra", "fecha_ticket"} {
		if f := fechaTicket(datos[clave]); !f.IsZero() {
			d.Fecha = f
			break
		}
	}
	return d
}

// Usos de CFDI que el SAT permite por régimen del receptor (c_UsoCFDI, simplificado a los usos
// que aplican a un ticket de compra).
var regimenesConG03 = map[string]bool{
	"601": true, "603": true, "606": true, "612": true, "620": true, "621": true,
	"622": true, "623": true, "624": true, "625": true, "626": true,
}

// UsoCFDIParaRegimen elige el uso de CFDI por defecto para un ticket según el régimen del
// receptor: G03 (gastos en general) si su régimen lo permite; si no (p. ej. 605 sueldos y
// salarios, 616 sin obligaciones), S01 (sin efectos fiscales).
func UsoCFDIParaRegimen(regimen string) string {
	if regimenesConG03[strings.TrimSpace(regimen)] {
		return "G03"
	}
	return "S01"
}

// ---------------------------------------------------------------------------------------------
// Lectura del texto del ticket (OCR) con reglas
// ---------------------------------------------------------------------------------------------

var (
	reImporte     = regexp.MustCompile(`\$?\s*(\d{1,3}(?:,\d{3})+\.\d{2}|\d+\.\d{2})\b`)
	reTotal       = regexp.MustCompile(`\b(TOTAL|IMPORTE|A PAGAR)\b`)
	reNoTotal     = regexp.MustCompile(`SUB\s*-?\s*TOTAL|TOTAL\s+(DE\s+)?(ART|PROD|PZ|PIEZA|UNID)|NO\.?\s*(DE\s+)?ART|DESCUENTO|AHORRO|IVA|IEPS|IMPUESTO`)
	reNoPago      = regexp.MustCompile(`EFECTIVO|CAMBIO|RECIBIDO|PAGO CON|SU PAGO|PAGA CON|PROPINA`)
	reFechaDMY    = regexp.MustCompile(`\b(\d{1,2})[/\-.](\d{1,2})[/\-.](\d{4}|\d{2})\b`)
	reFechaYMD    = regexp.MustCompile(`\b(20\d{2})[/\-.](\d{1,2})[/\-.](\d{1,2})\b`)
	reFechaTexto  = regexp.MustCompile(`\b(\d{1,2})[\s/\-.]*(?:DE\s+)?(ENE|FEB|MAR|ABR|MAY|JUN|JUL|AGO|SEP|SET|OCT|NOV|DIC)[A-Z]*\.?[\s/\-.,]*(?:DE\s+|DEL\s+)?(\d{4}|\d{2})\b`)
	reRFCTexto    = regexp.MustCompile(`\b([A-ZÑ&]{3,4})[\s-]?(\d{6})[\s-]?([A-Z0-9]{3})\b`)
	reFolio       = regexp.MustCompile(`\b(FOLIO|TICKET|TKT|TRANSACCION|TRANS|TRX|OPERACION|NOTA|NO\.?\s*DE\s*VENTA)\b\.?\s*(?:NO\.?|NUM\.?|#)?\s*[:#]?\s*-?\s*([A-Z0-9][A-Z0-9-]{2,})`)
	reCodigo      = regexp.MustCompile(`\b(CODIGO|CLAVE|WEB\s*ID|ID\s*WEB|REFERENCIA|ID\s+DE\s+FACTURACION|ID\s+FACTURA)\b`)
	reToken       = regexp.MustCompile(`[A-Z0-9][A-Z0-9-]{3,}`)
	reDominio     = regexp.MustCompile(`(?i)(?:^|[^@\w.])((?:https?://)?(?:[a-z0-9-]+\.)+(?:com\.mx|gob\.mx|org\.mx|com|mx|net|org|app|io)(?:/[^\s]*)?)`)
	reSucursal    = regexp.MustCompile(`^(SUC(?:URSAL)?|TIENDA|ESTACION|EST|UNIDAD)\b\.?\s*(?:NO\.?|#)?\s*[:#]?\s*(.+)$`)
	rePermisoCRE  = regexp.MustCompile(`\b(PL)\s*/\s*(\d{2,6})\s*/\s*(EXP)\s*/\s*(ES)\s*/\s*(\d{4})\b`)
	reCorreoTexto = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	reNoComercio  = regexp.MustCompile(`\bRFC\b|\bTEL|\bAV\.|\bAVENIDA|\bCALLE|\bC\.?\s?P\.?\s*\d|\bCOL\.|\bFECHA|\bTICKET|\bSUC|BIENVENID|\bCAJA|\bHORA|\bR\.?F\.?C|\bDOMICILIO|\bREGIMEN`)
)

// El OCR a veces devuelve letras cirílicas o griegas idénticas a las latinas ("TICKЕT" con Е
// cirílica): se convierten para que las reglas las reconozcan.
var homoglifos = strings.NewReplacer(
	"А", "A", "В", "B", "Е", "E", "К", "K", "М", "M", "Н", "H", "О", "O", "Р", "P", "С", "C", "Т", "T", "Х", "X", "У", "Y",
	"а", "a", "е", "e", "о", "o", "р", "p", "с", "c", "х", "x", "у", "y",
	"Α", "A", "Β", "B", "Ε", "E", "Κ", "K", "Μ", "M", "Ν", "N", "Ο", "O", "Ρ", "P", "Τ", "T", "Χ", "X",
)

var mesesTicket = map[string]time.Month{
	"ENE": 1, "FEB": 2, "MAR": 3, "ABR": 4, "MAY": 5, "JUN": 6, "JUL": 7, "AGO": 8,
	"SEP": 9, "SET": 9, "OCT": 10, "NOV": 11, "DIC": 12,
}

// fechaValida arma la fecha si existe en el calendario y es razonable para un ticket.
func fechaValida(anio, mes, dia int) (time.Time, bool) {
	if anio < 100 {
		anio += 2000
	}
	if anio < 2000 || anio > 2099 || mes < 1 || mes > 12 || dia < 1 || dia > 31 {
		return time.Time{}, false
	}
	f := time.Date(anio, time.Month(mes), dia, 0, 0, 0, 0, time.Local)
	if f.Day() != dia || f.After(time.Now().AddDate(0, 0, 2)) {
		return time.Time{}, false
	}
	return f, true
}

func fechaDeRenglon(r string) time.Time {
	if m := reFechaYMD.FindStringSubmatch(r); m != nil {
		a, _ := strconv.Atoi(m[1])
		me, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if f, ok := fechaValida(a, me, d); ok {
			return f
		}
	}
	if m := reFechaDMY.FindStringSubmatch(r); m != nil {
		d, _ := strconv.Atoi(m[1])
		me, _ := strconv.Atoi(m[2])
		a, _ := strconv.Atoi(m[3])
		if f, ok := fechaValida(a, me, d); ok {
			return f
		}
	}
	if m := reFechaTexto.FindStringSubmatch(r); m != nil {
		d, _ := strconv.Atoi(m[1])
		a, _ := strconv.Atoi(m[3])
		if f, ok := fechaValida(a, int(mesesTicket[m[2]]), d); ok {
			return f
		}
	}
	return time.Time{}
}

func importesDe(r string) []float64 {
	var v []float64
	for _, m := range reImporte.FindAllStringSubmatch(r, -1) {
		if f, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", ""), 64); err == nil {
			v = append(v, f)
		}
	}
	return v
}

// ParsearTextoTicket saca los datos del ticket del texto leído por OCR (un renglón por línea).
func ParsearTextoTicket(texto string) DatosTicket {
	var d DatosTicket
	var originales, renglones []string
	texto = homoglifos.Replace(texto)
	for _, l := range strings.Split(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			originales = append(originales, l)
			renglones = append(renglones, strings.ToUpper(sinAcentos.Replace(l)))
		}
	}

	// Comercio: el primer renglón "de nombre" en el encabezado
	for i, r := range renglones {
		if i >= 6 {
			break
		}
		letras := strings.Count(strings.Map(func(c rune) rune {
			if c >= 'A' && c <= 'Z' {
				return 'x'
			}
			return -1
		}, r), "x")
		if letras >= 3 && !reNoComercio.MatchString(r) && !reRFCTexto.MatchString(r) && len(importesDe(r)) == 0 {
			d.Comercio = strings.Trim(originales[i], " ,-*")
			break
		}
	}

	// Total: el renglón TOTAL (sin SUBTOTAL, IVA, etc.); si su importe quedó en el renglón siguiente, ese
	for i, r := range renglones {
		if !reTotal.MatchString(r) || reNoTotal.MatchString(r) || reNoPago.MatchString(r) {
			continue
		}
		v := importesDe(r)
		if len(v) == 0 && i+1 < len(renglones) && len(reToken.FindAllString(renglones[i+1], -1)) <= 2 {
			v = importesDe(renglones[i+1])
		}
		if len(v) > 0 && v[len(v)-1] > 0 {
			d.Total = v[len(v)-1]
			break
		}
	}
	if d.Total == 0 { // respaldo: el importe más alto que no sea pago en efectivo ni cambio
		for _, r := range renglones {
			if reNoPago.MatchString(r) {
				continue
			}
			for _, v := range importesDe(r) {
				if v > d.Total {
					d.Total = v
				}
			}
		}
	}

	// Fecha: primero el renglón que dice FECHA
	for _, r := range renglones {
		if strings.Contains(r, "FECHA") {
			if f := fechaDeRenglon(r); !f.IsZero() {
				d.Fecha = f
				break
			}
		}
	}
	for _, r := range renglones {
		if !d.Fecha.IsZero() {
			break
		}
		d.Fecha = fechaDeRenglon(r)
	}

	var instrucciones []string
	for i, r := range renglones {
		if d.RFCComercio == "" {
			if m := reRFCTexto.FindStringSubmatch(r); m != nil {
				d.RFCComercio = m[1] + m[2] + m[3]
			}
		}
		if d.Folio == "" {
			if m := reFolio.FindStringSubmatch(r); m != nil && strings.ContainsAny(m[2], "0123456789") && !strings.Contains(r, "FACTUR") {
				d.Folio = m[2]
			}
		}
		if d.CodigoFacturacion == "" && reCodigo.MatchString(r) && (strings.Contains(r, "FACTUR") || strings.Contains(r, "WEB") || strings.Contains(r, "CODIGO")) {
			resto := r[reCodigo.FindStringIndex(r)[1]:]
			if k := strings.LastIndex(resto, ":"); k >= 0 {
				resto = resto[k+1:]
			}
			d.CodigoFacturacion = codigoEn(resto)
			// "WEBID PARA FACTURA" y el código en el renglón de abajo
			if d.CodigoFacturacion == "" && i+1 < len(renglones) && len(strings.Fields(renglones[i+1])) <= 2 {
				d.CodigoFacturacion = codigoEn(renglones[i+1])
			}
		}
		if d.Sucursal == "" {
			if m := reSucursal.FindStringSubmatch(r); m != nil {
				d.Sucursal = strings.Trim(m[2], " .:#")
			}
		}
		if d.FormaPago == "" {
			switch {
			case strings.Contains(r, "CREDITO"):
				d.FormaPago = "Tarjeta de crédito"
			case strings.Contains(r, "DEBITO"):
				d.FormaPago = "Tarjeta de débito"
			case strings.Contains(r, "TRANSFERENCIA"):
				d.FormaPago = "Transferencia"
			case strings.Contains(r, "EFECTIVO"):
				d.FormaPago = "Efectivo"
			}
		}
		if d.PermisoCRE == "" {
			if m := rePermisoCRE.FindStringSubmatch(r); m != nil {
				d.PermisoCRE = strings.Join(m[1:], "/")
			}
		}
		if d.CorreoComercio == "" {
			if c := reCorreoTexto.FindString(originales[i]); c != "" {
				d.CorreoComercio = strings.ToLower(c)
			}
		}
		if strings.Contains(r, "FACTUR") && len(instrucciones) < 4 {
			instrucciones = append(instrucciones, originales[i])
		}
	}
	d.Instrucciones = strings.Join(instrucciones, "\n")

	// Portal: preferir una dirección en un renglón que hable de facturar (o en el siguiente,
	// cuando el ticket dice "Factura en:" y la dirección va abajo)
	var cualquiera string
	for i, r := range renglones {
		linea := originales[i]
		if i+1 < len(originales) && urlCortada(linea) {
			linea += " " + originales[i+1] // el ticket imprimió la dirección en dos renglones
		}
		dom := direccionEnRenglon(linea)
		if dom == "" {
			continue
		}
		previoFactura := i > 0 && strings.Contains(renglones[i-1], "FACTUR")
		if strings.Contains(r, "FACTUR") || previoFactura || strings.Contains(dom, "factur") {
			d.PortalFacturacion = normalizarPortal(dom)
			break
		}
		if cualquiera == "" {
			cualquiera = dom
		}
	}
	if d.PortalFacturacion == "" && cualquiera != "" {
		d.PortalFacturacion = normalizarPortal(cualquiera)
	}
	return d
}

// CamposCorregibles son los datos del ticket que el usuario puede corregir antes de facturar.
var CamposCorregibles = []struct{ Clave, Nombre string }{
	{"comercio", "Comercio"}, {"fecha", "Fecha"}, {"total", "Total"}, {"folio", "Folio / No. de ticket"},
	{"codigo", "Código de facturación"}, {"portal", "Portal de facturación"}, {"sucursal", "Sucursal"},
}

// CorregirCampoTicket aplica la corrección que escribió el usuario, validando el formato.
func CorregirCampoTicket(d *DatosTicket, campo, valor string) error {
	valor = strings.TrimSpace(valor)
	borrar := strings.EqualFold(valor, "ninguno") || valor == "-"
	switch campo {
	case "comercio":
		if len(valor) < 2 {
			return fmt.Errorf("escribe el nombre del comercio")
		}
		d.Comercio = valor
	case "fecha":
		f := fechaDeRenglon(strings.ToUpper(sinAcentos.Replace(valor)))
		if f.IsZero() {
			return fmt.Errorf("no entendí la fecha; escríbela como 15/12/2026")
		}
		d.Fecha = f
	case "total":
		v := importe(valor)
		if v <= 0 {
			return fmt.Errorf("no entendí el total; escríbelo como 89.00")
		}
		d.Total = math.Round(v*100) / 100
	case "folio":
		if borrar {
			d.Folio = ""
		} else {
			d.Folio = strings.ToUpper(valor)
		}
	case "codigo":
		if borrar {
			d.CodigoFacturacion = ""
		} else {
			d.CodigoFacturacion = strings.ToUpper(valor)
		}
	case "portal":
		if borrar {
			d.PortalFacturacion = ""
			return nil
		}
		p := normalizarPortal(valor)
		if p == "" {
			return fmt.Errorf("no parece una dirección web; escríbela como facturacion.tienda.com")
		}
		d.PortalFacturacion = p
	case "sucursal":
		if borrar {
			d.Sucursal = ""
		} else {
			d.Sucursal = valor
		}
	default:
		return fmt.Errorf("campo desconocido: %s", campo)
	}
	return nil
}

var (
	reEsquema      = regexp.MustCompile(`(?i)\b(https?)\s*:\s*/\s*/\s*`)
	reInicioURL    = regexp.MustCompile(`(?i)https?://|\bwww\s*\.`)
	reDominioFinal = regexp.MustCompile(`(?i)\.(com\.mx|gob\.mx|org\.mx|com|mx|net|org|app|io)(/|$)`)
)

// urlCortada indica si el renglón empieza una dirección (http://, www.) que no llega a su dominio,
// es decir, que el ticket la siguió en el renglón de abajo.
func urlCortada(linea string) bool {
	linea = reEsquema.ReplaceAllString(linea, "$1://")
	loc := reInicioURL.FindStringIndex(linea)
	if loc == nil {
		return false
	}
	return !reDominioFinal.MatchString(strings.TrimRight(strings.Join(strings.Fields(linea[loc[0]:]), ""), ".,;)"))
}

// direccionEnRenglon regresa la dirección web del renglón. El OCR a veces parte una dirección con
// espacios ("https://miappg500.g500netwo rk.com/"): si empieza con http:// o www., se van uniendo
// los pedazos hasta que la dirección termina en un dominio (.com, .mx, ...).
func direccionEnRenglon(linea string) string {
	linea = reEsquema.ReplaceAllString(linea, "$1://")
	if loc := reInicioURL.FindStringIndex(linea); loc != nil {
		piezas := strings.Fields(linea[loc[0]:])
		url := ""
		for i, p := range piezas {
			if i > 0 && strings.Contains(p, "@") {
				break
			}
			url += p
			if reDominioFinal.MatchString(strings.TrimRight(url, ".,;)")) {
				return strings.ToLower(strings.TrimRight(url, ".,;)"))
			}
			if i >= 4 {
				break
			}
		}
	}
	if m := reDominio.FindStringSubmatch(linea); m != nil {
		return strings.ToLower(m[1])
	}
	return ""
}

// codigoEn regresa el primer código con dígitos del texto (p. ej. "00847-0065-0CSJME-4").
func codigoEn(texto string) string {
	for _, tok := range reToken.FindAllString(texto, -1) {
		if strings.ContainsAny(tok, "0123456789") && !strings.HasPrefix(tok, "FACTUR") {
			return tok
		}
	}
	return ""
}
