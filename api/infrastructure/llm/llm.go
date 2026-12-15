package llm

import (
	"encoding/base64"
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

// ExtraerDatosTicket extrae datos estructurados de una imagen de ticket usando llava (visión)
func (s *Service) ExtraerDatosTicket(imagen []byte) (map[string]interface{}, error) {
	log.Printf("Extrayendo datos de ticket con llava (tamaño: %d bytes)", len(imagen))

	// Convertir imagen a base64 para enviarla a Ollama
	imagenBase64 := base64.StdEncoding.EncodeToString(imagen)

	prompt := `
Eres un asistente experto en facturación CFDI (México). La imagen es un ticket de compra.
La factura se pide en el portal del comercio que emitió el ticket, siguiendo las instrucciones
impresas en él. Extrae SOLO lo que aparece impreso en el ticket. NO inventes datos: si algo no
aparece, deja el texto vacío "" (no escribas "VACIO", "N/A" ni nada parecido).

Los datos del cliente (su RFC, nombre o régimen) NO vienen en el ticket: no los busques.

Responde SOLO con este JSON válido, sin texto adicional:
{
  "comercio": "nombre comercial del negocio",
  "rfc_comercio": "RFC del negocio que emite el ticket, si aparece",
  "portal_facturacion": "dirección web impresa para facturar (p. ej. facturacion.tienda.com)",
  "instrucciones_facturacion": "pasos o leyenda para facturar impresos en el ticket",
  "folio": "folio, número de ticket o de transacción",
  "codigo_facturacion": "código, ID web o referencia para facturar, si aparece",
  "sucursal": "número o nombre de tienda/estación",
  "fecha": "fecha de la compra en formato YYYY-MM-DD",
  "total": 0.0,
  "forma_pago": "efectivo, tarjeta de crédito, tarjeta de débito, transferencia...",
  "correo_comercio": "correo para solicitar factura, si aparece"
}
`

	// 1er intento con formato JSON forzado; si el modelo se cicla o no regresa JSON válido, un
	// 2o intento sin forzar el formato (extrayendo el objeto JSON de la respuesta).
	var ultimoErr error
	for intento, formato := range []string{"json", ""} {
		respuesta, err := s.ollamaClient.GenerarConImagen("llava:7b", "", prompt, formato, []string{imagenBase64})
		if err != nil {
			log.Printf("llava falló (intento %d): %v", intento+1, err)
			ultimoErr = err
			continue
		}
		datos, err := parsearRespuestaLLM(extraerObjetoJSON(respuesta))
		if err != nil {
			log.Printf("llava no regresó JSON válido (intento %d): %v", intento+1, err)
			ultimoErr = err
			continue
		}
		return datos, nil
	}
	return nil, fmt.Errorf("%w: %v", ports.ErrLectorNoDisponible, ultimoErr)
}

// ExtraerDatosCartaSituacion extrae datos fiscales de la carta del SAT
func (s *Service) ExtraerDatosCartaSituacion(pdf []byte) (map[string]interface{}, error) {
	log.Printf("Extrayendo datos de carta de situación fiscal (tamaño: %d bytes)", len(pdf))

	// Nota: Ollama no lee PDF directamente. Se requiere convertir el PDF a texto primero
	// (usando pdftotext o similar) y luego enviar el texto al LLM.
	// Por ahora, retornamos estructura vacía para que el usuario capture manualmente.

	datos := map[string]interface{}{
		"rfc":            "",
		"nombre":         "",
		"regimen_fiscal": "",
		"codigo_postal":  "",
		"fecha_alta":     "",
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
			"tipo":      "otro",
			"confianza": 0.0,
			"error_llm": err.Error(),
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

// extraerObjetoJSON toma el primer objeto {...} de la respuesta (el modelo a veces agrega texto o
// bloques de markdown alrededor).
func extraerObjetoJSON(texto string) string {
	texto = limpiarJSON(texto)
	ini, fin := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini >= 0 && fin > ini {
		return texto[ini : fin+1]
	}
	return texto
}

// limpiarJSON elimina posibles bloques de markdown del JSON
func limpiarJSON(texto string) string {
	texto = strings.TrimSpace(texto)
	texto = strings.TrimPrefix(texto, "```json")
	texto = strings.TrimPrefix(texto, "```")
	texto = strings.TrimSuffix(texto, "```")
	return strings.TrimSpace(texto)
}
