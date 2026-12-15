package llm

// Agente navegador con un modelo local de Ollama (por defecto qwen3:8b). Ve la lista de
// elementos de la página (tipo + etiqueta) y los NOMBRES de los datos disponibles; nunca ve los
// valores del usuario. Responde una acción en JSON.

import (
	"encoding/json"
	"fmt"
	"strings"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// Agente implementa ports.AgenteNavegador.
type Agente struct {
	cliente *OllamaClient
	modelo  string
}

func NewAgente(urlOllama, modelo string) *Agente {
	if modelo == "" {
		modelo = "qwen3:8b"
	}
	return &Agente{cliente: NewOllamaClient(urlOllama), modelo: modelo}
}

const sistemaAgente = `Eres un agente que llena portales web de facturación CFDI en México para el cliente.
El objetivo es generar la factura de un ticket y descargar el XML y el PDF.
Reglas:
- Solo puedes usar los elementos de la lista, por su número.
- Para escribir o elegir un dato usa el NOMBRE de la variable que corresponde (p. ej. folio, rfc, total). No inventes datos.
- Si un campo pide un dato que no está en la lista de variables y es una opción fija del portal (p. ej. "Persona Moral"), pon ese texto en "variable".
- Si ves un campo de captcha o código de seguridad, usa la acción "captcha" (se le pedirá al usuario).
- Usuario y contraseña del portal: variables usuario_portal y contrasena_portal.
- Llena todos los campos de la página antes de dar clic en el botón para continuar.
- No repitas una acción que ya aparece como OK en el historial.
- Cuando veas enlaces o botones para descargar XML o PDF, usa la acción "descargar" en cada uno.
- Si ya se descargaron el XML y el PDF, o la página muestra un error que no puedes resolver, usa "terminar".
Responde SOLO un JSON: {"accion":"llenar|seleccionar|captcha|clic|descargar|terminar","elemento":N,"variable":"nombre o texto","razon":"breve"}`

func formatearElementos(elementos []ports.ElementoPagina) string {
	var sb strings.Builder
	for _, e := range elementos {
		sb.WriteString(fmt.Sprintf("[%d] %s %q", e.Indice, e.Tipo, e.Etiqueta))
		if len(e.Opciones) > 0 {
			sb.WriteString(" opciones: " + strings.Join(e.Opciones, " | "))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func extraerJSON(s string) string {
	s = strings.TrimSpace(s)
	if i, j := strings.Index(s, "{"), strings.LastIndex(s, "}"); i >= 0 && j > i {
		return s[i : j+1]
	}
	return s
}

// SiguienteAccion decide qué hacer en la página actual.
func (a *Agente) SiguienteAccion(objetivo string, variables []string, elementos []ports.ElementoPagina, textoPagina string, historial []string) (ports.AccionAgente, error) {
	var vars strings.Builder
	for _, v := range variables {
		vars.WriteString(fmt.Sprintf("- %s: %s\n", v, domain.VariablesReceta[v]))
	}
	hist := "(nada todavía)"
	if len(historial) > 0 {
		inicio := 0
		if len(historial) > 12 {
			inicio = len(historial) - 12
		}
		hist = strings.Join(historial[inicio:], "\n")
	}
	prompt := fmt.Sprintf("Objetivo: %s\n\nVariables disponibles:\n%s\nTexto visible de la página:\n%s\n\nElementos:\n%s\nHistorial:\n%s\n\n¿Cuál es la siguiente acción?",
		objetivo, vars.String(), textoPagina, formatearElementos(elementos), hist)
	respuesta, err := a.cliente.GenerarJSON(a.modelo, sistemaAgente, prompt)
	if err != nil {
		return ports.AccionAgente{}, err
	}
	var acc ports.AccionAgente
	if err := json.Unmarshal([]byte(extraerJSON(respuesta)), &acc); err != nil {
		return ports.AccionAgente{}, fmt.Errorf("respuesta del agente no es JSON: %q", respuesta)
	}
	acc.Accion = strings.ToLower(strings.TrimSpace(acc.Accion))
	return acc, nil
}

// ElegirElemento encuentra el elemento que corresponde a la descripción de un paso (reparación).
// Primero por etiqueta igual; si no, le pregunta al modelo.
func (a *Agente) ElegirElemento(descripcion string, elementos []ports.ElementoPagina) (int, error) {
	buscado := strings.ToLower(strings.TrimSpace(descripcion))
	for _, pre := range []string{"campo ", "botón ", "lista ", "captcha ", "descargar "} {
		buscado = strings.TrimPrefix(buscado, pre)
	}
	for _, e := range elementos {
		if strings.EqualFold(strings.TrimSpace(e.Etiqueta), buscado) {
			return e.Indice, nil
		}
	}
	prompt := fmt.Sprintf("Un paso de una receta era: %q. La página cambió. ¿Qué elemento de la lista cumple esa misma función?\n\nElementos:\n%s\nResponde SOLO un JSON: {\"elemento\":N} o {\"elemento\":-1} si ninguno.",
		descripcion, formatearElementos(elementos))
	respuesta, err := a.cliente.GenerarJSON(a.modelo, "Eres un asistente que repara automatizaciones web.", prompt)
	if err != nil {
		return -1, err
	}
	var r struct {
		Elemento int `json:"elemento"`
	}
	if err := json.Unmarshal([]byte(extraerJSON(respuesta)), &r); err != nil {
		return -1, fmt.Errorf("respuesta no es JSON: %q", respuesta)
	}
	if r.Elemento < 0 || r.Elemento >= len(elementos) {
		return -1, fmt.Errorf("el modelo no encontró un elemento para %q", descripcion)
	}
	return r.Elemento, nil
}

var _ ports.AgenteNavegador = (*Agente)(nil)
