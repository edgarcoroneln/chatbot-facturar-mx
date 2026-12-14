package services

import (
	"regexp"
	"strings"
)

// DatosConstancia son los datos del receptor que se leen de la Constancia de Situación Fiscal
// del SAT (HU-17). Son los que exige CFDI 4.0: RFC, nombre o razón social, régimen y CP.
type DatosConstancia struct {
	RFC                string
	Nombre             string // persona física: nombre y apellidos; persona moral: razón social sin régimen capital
	RegimenFiscal      string // clave del catálogo c_RegimenFiscal del SAT (p. ej. 626)
	RegimenDescripcion string
	CodigoPostal       string
	Correo             string
}

// Faltantes regresa los campos obligatorios que no se pudieron leer.
func (d DatosConstancia) Faltantes() []string {
	var f []string
	if d.RFC == "" {
		f = append(f, "RFC")
	}
	if d.Nombre == "" {
		f = append(f, "nombre o razón social")
	}
	if d.RegimenFiscal == "" {
		f = append(f, "régimen fiscal")
	}
	if d.CodigoPostal == "" {
		f = append(f, "código postal")
	}
	return f
}

// Catálogo c_RegimenFiscal del SAT: frase (normalizada, sin acentos) que aparece en la
// constancia -> clave. El orden importa: las frases más específicas van primero.
var catalogoRegimenes = []struct {
	frase       string
	clave       string
	descripcion string
}{
	{"simplificado de confianza", "626", "Régimen Simplificado de Confianza"},
	{"general de ley personas morales", "601", "General de Ley Personas Morales"},
	{"personas morales con fines no lucrativos", "603", "Personas Morales con Fines no Lucrativos"},
	{"sueldos y salarios", "605", "Sueldos y Salarios e Ingresos Asimilados a Salarios"},
	{"plataformas tecnologicas", "625", "Actividades Empresariales con ingresos a través de Plataformas Tecnológicas"},
	{"actividades empresariales y profesionales", "612", "Personas Físicas con Actividades Empresariales y Profesionales"},
	{"incorporacion fiscal", "621", "Incorporación Fiscal"},
	{"arrendamiento", "606", "Arrendamiento"},
	{"enajenacion o adquisicion de bienes", "607", "Enajenación o Adquisición de Bienes"},
	{"demas ingresos", "608", "Demás ingresos"},
	{"residentes en el extranjero", "610", "Residentes en el Extranjero sin Establecimiento Permanente en México"},
	{"dividendos", "611", "Ingresos por Dividendos (socios y accionistas)"},
	{"ingresos por intereses", "614", "Ingresos por intereses"},
	{"obtencion de premios", "615", "Ingresos por obtención de premios"},
	{"sin obligaciones fiscales", "616", "Sin obligaciones fiscales"},
	{"sociedades cooperativas de produccion", "620", "Sociedades Cooperativas de Producción que optan por diferir sus ingresos"},
	{"agricolas, ganaderas", "622", "Actividades Agrícolas, Ganaderas, Silvícolas y Pesqueras"},
	{"grupos de sociedades", "623", "Opcional para Grupos de Sociedades"},
	{"coordinados", "624", "Coordinados"},
}

// El texto que sale del PDF del SAT a veces no trae espacios ("CódigoPostal:52167",
// "Denominación/RazónSocial:LONASEIMPRESOS") y pega valores con la siguiente etiqueta
// ("RFC:LIR2405255F9Denominación"), por eso las etiquetas toleran \s* y el RFC no exige \b final.
var (
	reRFCEtiqueta = regexp.MustCompile(`(?i)RFC\s*:?\s*([A-ZÑ&]{3,4}\d{6}[A-Z0-9]{3})`)
	reRFCSuelto   = regexp.MustCompile(`\b([A-ZÑ&]{3,4}\d{6}[A-Z0-9]{3})`)
	reCP          = regexp.MustCompile(`(?i)C[oó]digo\s*Postal\s*:?\s*(\d{5})`)
	reCorreo      = regexp.MustCompile(`(?i)Correo\s*Electr[oó]nico\s*:?\s*([A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,})`)
	// Encabezado de la cédula: "<RFC>Registro Federal de Contribuyentes<NOMBRE>Nombre, denominación
	// o razón social". Aquí el nombre conserva sus espacios, a diferencia de la sección de datos.
	reEncabezado    = regexp.MustCompile(`(?is)Registro\s*Federal\s*de\s*Contribuyentes\s*(.+?)\s*Nombre\s*,\s*denominaci[oó]n\s*o\s*raz[oó]n\s*social`)
	reRazonSocial   = regexp.MustCompile(`(?is)Denominaci[oó]n\s*/\s*Raz[oó]n\s*Social\s*:\s*(.+?)\s*(?:R[eé]gimen\s*Capital\s*:|Nombre\s*Comercial\s*:|Fecha\s*inicio|Estatus\s*en|$)`)
	rePersonaFisica = regexp.MustCompile(`(?is)Nombre\s*\(s\)\s*:\s*(.+?)\s*Primer\s*Apellido\s*:\s*(.*?)\s*Segundo\s*Apellido\s*:\s*(.*?)\s*(?:Fecha\s*inicio|Estatus\s*en|Nombre\s*Comercial|$)`)
	reEspacios      = regexp.MustCompile(`\s+`)
)

var sinAcentos = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
	"Á", "a", "É", "e", "Í", "i", "Ó", "o", "Ú", "u", "Ü", "u",
)

// normalizar quita acentos, colapsa espacios y pasa a minúsculas. Solo se usa para buscar
// frases, no para recortar valores.
func normalizar(s string) string {
	return strings.ToLower(reEspacios.ReplaceAllString(sinAcentos.Replace(s), " "))
}

// compactar normaliza y además quita todos los espacios, para comparar frases aunque el PDF
// haya perdido los espacios entre palabras.
func compactar(s string) string {
	return reEspacios.ReplaceAllString(normalizar(s), "")
}

// EsConstanciaSituacionFiscal indica si el texto extraído de un PDF corresponde a la
// Constancia de Situación Fiscal (Cédula de Identificación Fiscal) del SAT.
func EsConstanciaSituacionFiscal(texto string) bool {
	c := compactar(texto)
	return strings.Contains(c, "constanciadesituacionfiscal") ||
		strings.Contains(c, "ceduladeidentificacionfiscal")
}

// ParsearConstanciaSituacionFiscal lee los datos fiscales del texto de la constancia.
// No falla: los campos que no encuentra quedan vacíos (ver Faltantes).
func ParsearConstanciaSituacionFiscal(texto string) DatosConstancia {
	var d DatosConstancia

	if m := reRFCEtiqueta.FindStringSubmatch(texto); m != nil {
		d.RFC = strings.ToUpper(m[1])
	} else if m := reRFCSuelto.FindStringSubmatch(strings.ToUpper(texto)); m != nil {
		d.RFC = m[1]
	}

	if m := reEncabezado.FindStringSubmatch(texto); m != nil && limpiarValor(m[1]) != "" {
		d.Nombre = limpiarValor(m[1])
	} else if m := reRazonSocial.FindStringSubmatch(texto); m != nil {
		d.Nombre = limpiarValor(m[1])
	} else if m := rePersonaFisica.FindStringSubmatch(texto); m != nil {
		d.Nombre = limpiarValor(strings.Join([]string{m[1], m[2], m[3]}, " "))
	}

	if m := reCP.FindStringSubmatch(texto); m != nil {
		d.CodigoPostal = m[1]
	}

	if m := reCorreo.FindStringSubmatch(texto); m != nil {
		d.Correo = strings.ToLower(m[1])
	}

	d.RegimenFiscal, d.RegimenDescripcion = buscarRegimen(texto)
	return d
}

// buscarRegimen busca el primer régimen del catálogo dentro de la sección "Regímenes" de la
// constancia (para no confundirlo con la sección de actividades económicas).
func buscarRegimen(texto string) (clave, descripcion string) {
	c := compactar(texto)
	seccion := c
	if i := strings.Index(c, "regimenes"); i >= 0 {
		seccion = c[i:]
		if j := strings.Index(seccion, "obligaciones"); j > 0 {
			seccion = seccion[:j]
		}
	}
	mejor := -1
	for _, r := range catalogoRegimenes {
		if i := strings.Index(seccion, compactar(r.frase)); i >= 0 && (mejor < 0 || i < mejor) {
			mejor, clave, descripcion = i, r.clave, r.descripcion
		}
	}
	return clave, descripcion
}

func limpiarValor(s string) string {
	return strings.TrimSpace(reEspacios.ReplaceAllString(s, " "))
}
