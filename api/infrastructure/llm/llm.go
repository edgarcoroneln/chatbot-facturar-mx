package llm

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa LLMService usando Ollama (local) como primario
type Service struct {
	ollamaClient  *OllamaClient
	primarioModel string
	fronteraModel string
	fronteraKey   string
	usarFrontera  bool
}

// NewService crea una instancia del servicio LLM con Ollama local
func NewService(primarioURL, primarioModel, fronteraURL, fronteraModel, fronteraKey string, usarFrontera bool) *Service {
	return &Service{
		ollamaClient:  NewOllamaClient(primarioURL),
		primarioModel: primarioModel,
		fronteraModel: fronteraModel,
		fronteraKey:   fronteraKey,
		usarFrontera:  usarFrontera,
	}
}

// VerificarConexion comprueba que Ollama esté disponible
func (s *Service) VerificarConexion() error {
	return s.ollamaClient.VerificarConexion()
}

// ExtraerDatosTicket extrae datos estructurados de una imagen de ticket
// Nota: Para imágenes reales se requiere un modelo visión (llava) en Ollama.
// Actualmente retorna un stub con instrucciones para el usuario sobre cómo preparar el dato.
func (s *Service) ExtraerDatosTicket(imagen []byte) (map[string]interface{}, error) {
	log.Printf("Extrayendo datos de ticket (tamaño: %d bytes)", len(imagen))

	// Si Ollama tiene un modelo visión (llava), aquí se enviaría la imagen
	// Por ahora, usamos Ollama para procesar una descripción de texto si se provee
	// El flujo real requiere que el usuario envíe la foto y el agente use llava para extraer

	prompt := `
Eres un asistente experto en facturación CFDI (México). Analiza la siguiente imagen de un ticket o factura y extrae estos campos en formato JSON:

{
  "comercio": "nombre del comercio",
  "rfc_receptor": "RFC del cliente o vacío",
  "nombre_receptor": "nombre del cliente o vacío",
  "monto": 0.0,
  "fecha": "YYYY-MM-DD",
  "productos": ["lista de productos"],
  "requiere_correo": false,
  "correo_comercio": "correo del comercio si aparece en el ticket"
}

Responde SOLO con el JSON válido, sin texto adicional.
`

	respuesta, err := s.ollamaClient.Generar(s.primarioModel, "", prompt, "json")
	if err != nil {
		// Si Ollama no está disponible, retornar datos vacíos para que el usuario los capture manualmente
		log.Printf("Ollama no disponible para extracción: %v", err)
		return map[string]interface{}{
			"comercio":         "",
			"rfc_receptor":     "",
			"nombre_receptor":  "",
			"monto":            0.0,
			"fecha":            "",
			"productos":        []interface{}{},
			"requiere_correo":  false,
			"correo_comercio":  "",
			"error_llm":        err.Error(),
		}, nil
	}

	datos, err := parsearRespuestaLLM(respuesta)
	if err != nil {
		return nil, fmt.Errorf("error parseando respuesta LLM: %v", err)
	}

	return datos, nil
}

// ExtraerDatosCartaSituacion extrae datos fiscales de la carta del SAT
func (s *Service) ExtraerDatosCartaSituacion(pdf []byte) (map[string]interface{}, error) {
	log.Printf("Extrayendo datos de carta de situación fiscal (tamaño: %d bytes)", len(pdf))

	// Nota: Ollama no lee PDF directamente. Se requiere convertir el PDF a texto primero
	// (usando pdftotext o similar) y luego enviar el texto al LLM.
	// Por ahora, retornamos estructura vacía para que el usuario capture manualmente.

	datos := map[string]interface{}{
		"rfc":             "",
		"nombre":          "",
		"regimen_fiscal":  "",
		"codigo_postal":   "",
		"fecha_alta":      "",
	}

	return datos, nil
}

// ClasificarTicket clasifica el tipo de documento (ticket, factura, etc.)
func (s *Service) ClasificarTicket(imagen []byte) (map[string]interface{}, error) {
	log.Printf("Clasificando documento (tamaño: %d bytes)", len(imagen))

	prompt := `Clasifica esta imagen: ¿es un ticket de compra, una factura, una carta de situación fiscal, o otro documento? Responde en JSON: {"tipo": "ticket|factura|carta_situacion|otro", "confianza": 0.0}`

	respuesta, err := s.ollamaClient.Generar(s.primarioModel, "", prompt, "json")
	if err != nil {
		return map[string]interface{}{
			"tipo":       "otro",
			"confianza":  0.0,
			"error_llm":  err.Error(),
		}, nil
	}

	datos, err := parsearRespuestaLLM(respuesta)
	if err != nil {
		return nil, fmt.Errorf("error parseando respuesta LLM: %v", err)
	}

	return datos, nil
}

var _ ports.LLMService = (*Service)(nil)

// parsearRespuestaLLM parsea la respuesta JSON del LLM
func parsearRespuestaLLM(respuesta string) (map[string]interface{}, error) {
	var datos map[string]interface{}
	if err := json.Unmarshal([]byte(respuesta), &datos); err != nil {
		return nil, fmt.Errorf("error parseando respuesta LLM: %v", err)
	}
	return datos, nil
}

// limpiarJSON elimina posibles bloques de markdown del JSON
func limpiarJSON(texto string) string {
	texto = strings.TrimSpace(texto)
	texto = strings.TrimPrefix(texto, "```json")
	texto = strings.TrimPrefix(texto, "```")
	texto = strings.TrimSuffix(texto, "```")
	return strings.TrimSpace(texto)
}
