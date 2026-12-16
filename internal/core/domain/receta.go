package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// AccionPaso es lo que hace un paso de una receta de portal.
type AccionPaso string

const (
	PasoIr          AccionPaso = "ir"          // abrir una URL (Valor)
	PasoLlenar      AccionPaso = "llenar"      // escribir Valor en el campo Selector
	PasoSeleccionar AccionPaso = "seleccionar" // elegir la opción Valor en la lista Selector
	PasoClic        AccionPaso = "clic"        // dar clic en Selector
	PasoCaptcha     AccionPaso = "captcha"     // pedir al usuario el CAPTCHA (imagen ImagenSelector) y escribirlo en Selector
	PasoDescargar   AccionPaso = "descargar"   // clic en Selector que descarga un archivo (Tipo: xml o pdf)
	PasoEsperar     AccionPaso = "esperar"     // esperar a que aparezca Selector
)

// PasoReceta es una instrucción de la receta. Valor puede usar variables: "{{folio}}".
type PasoReceta struct {
	Accion         AccionPaso `json:"accion"`
	Selector       string     `json:"selector,omitempty"`
	Valor          string     `json:"valor,omitempty"`
	ImagenSelector string     `json:"imagen_selector,omitempty"`
	Tipo           string     `json:"tipo,omitempty"`
	Descripcion    string     `json:"descripcion,omitempty"` // para que la IA pueda repararlo si el portal cambia
	Opcional       bool       `json:"opcional,omitempty"`
}

// EstadoReceta indica si la receta se puede usar en automático.
type EstadoReceta string

const (
	RecetaBorrador EstadoReceta = "borrador" // aprendida, falta que el usuario la apruebe
	RecetaAprobada EstadoReceta = "aprobada"
	RecetaRota     EstadoReceta = "rota" // falló y la IA no pudo repararla: hay que enseñarla de nuevo
)

// RecetaPortal es el paso a paso para facturar en un portal. Se comparte entre usuarios: los
// datos de cada quien entran como variables, nunca quedan escritos en la receta.
type RecetaPortal struct {
	ID          int64
	Dominio     string // host del portal, p. ej. g500facturagas.azurewebsites.net
	Nombre      string
	Pasos       []PasoReceta
	Origen      string // "grabada" (modo enséñame) o "ia" (agente explorador)
	Estado      EstadoReceta
	Exitos      int
	Fallas      int
	Actualizada time.Time
}

// VariablesReceta son los datos que una receta puede usar, con su descripción.
var VariablesReceta = map[string]string{
	"portal":             "dirección del portal de facturación",
	"rfc":                "RFC del receptor (el usuario)",
	"nombre":             "nombre o razón social del receptor",
	"regimen":            "régimen fiscal del receptor (clave SAT)",
	"cp":                 "código postal fiscal del receptor",
	"correo":             "correo del receptor",
	"uso_cfdi":           "uso de CFDI (clave SAT, p. ej. G03)",
	"folio":              "folio o número de ticket",
	"codigo_facturacion": "código de facturación o WebID del ticket",
	"total":              "total del ticket (p. ej. 300.00)",
	"fecha":              "fecha del ticket dd/mm/aaaa",
	"sucursal":           "sucursal o estación",
	"permiso_cre":        "permiso CRE de la gasolinera",
	"rfc_comercio":       "RFC del comercio",
	"forma_pago":         "forma de pago del ticket",
	"usuario_portal":     "usuario de la cuenta del portal",
	"contrasena_portal":  "contraseña de la cuenta del portal",
}

// ReVariable reconoce una variable de receta, con filtro opcional: {{folio}}, {{folio|sin_ceros}}
var ReVariable = regexp.MustCompile(`\{\{\s*([a-z_]+)\s*(?:\|\s*([a-z_]+)\s*)?\}\}`)

// FiltrosReceta transforman el dato antes de escribirlo en el portal.
var FiltrosReceta = map[string]func(string) string{
	// sin_ceros: "000000669692" -> "669692" (portales que piden el folio sin ceros a la izquierda)
	"sin_ceros": func(v string) string {
		if t := strings.TrimLeft(v, "0"); t != "" {
			return t
		}
		return "0"
	},
}

// RellenarValor sustituye las variables {{nombre}} de un valor de receta.
func RellenarValor(plantilla string, vars map[string]string) (string, error) {
	var faltante string
	res := ReVariable.ReplaceAllStringFunc(plantilla, func(m string) string {
		sub := ReVariable.FindStringSubmatch(m)
		clave := sub[1]
		v, ok := vars[clave]
		if !ok || v == "" {
			faltante = clave
		}
		if f := FiltrosReceta[sub[2]]; f != nil && v != "" {
			v = f(v)
		}
		return v
	})
	if faltante != "" {
		return "", fmt.Errorf("falta el dato %q (%s)", faltante, VariablesReceta[faltante])
	}
	return res, nil
}
