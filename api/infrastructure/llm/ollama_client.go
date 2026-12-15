package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// OllamaRequest representa una petición a la API de Ollama
type OllamaRequest struct {
	Model   string   `json:"model"`
	Prompt  string   `json:"prompt"`
	Stream  bool     `json:"stream"`
	Format  string   `json:"format,omitempty"`
	System  string   `json:"system,omitempty"`
	Options Options  `json:"options,omitempty"`
	Images  []string `json:"images,omitempty"`
	Think   *bool    `json:"think,omitempty"` // false: sin "modo pensamiento" (qwen3), más rápido
}

// OllamaResponse representa una respuesta de Ollama
type OllamaResponse struct {
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	Response  string    `json:"response"`
	Done      bool      `json:"done"`
}

// Options son opciones de generación para Ollama
type Options struct {
	Temperature   float64 `json:"temperature,omitempty"`
	TopP          float64 `json:"top_p,omitempty"`
	TopK          int     `json:"top_k,omitempty"`
	RepeatPenalty float64 `json:"repeat_penalty,omitempty"` // evita que el modelo se cicle repitiendo texto
	NumPredict    int     `json:"num_predict,omitempty"`    // tope de tokens de la respuesta
	NumCtx        int     `json:"num_ctx,omitempty"`
}

// OllamaClient es un cliente HTTP para Ollama local
type OllamaClient struct {
	baseURL string
	client  *http.Client
}

// NewOllamaClient crea un cliente para Ollama
func NewOllamaClient(baseURL string) *OllamaClient {
	return &OllamaClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// Generar envía un prompt a Ollama y retorna la respuesta
func (c *OllamaClient) Generar(model, system, prompt string, format string) (string, error) {
	req := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
		Format: format,
		System: system,
		Options: Options{
			Temperature: 0.1,
			TopP:        0.9,
			TopK:        40,
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("error serializando petición: %v", err)
	}

	resp, err := c.client.Post(c.baseURL+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("error conectando a Ollama: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama retornó status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("error decodificando respuesta: %v", err)
	}

	return ollamaResp.Response, nil
}

// GenerarConImagen envía un prompt con imágenes a Ollama (para modelos visión como llava)
func (c *OllamaClient) GenerarConImagen(model, system, prompt string, format string, images []string) (string, error) {
	req := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
		Format: format,
		System: system,
		Images: images,
		// Sin estas opciones llava:7b a veces se cicla repitiendo texto y Ollama aborta con
		// "token repeat limit reached".
		Options: Options{
			Temperature:   0.1,
			TopP:          0.9,
			TopK:          40,
			RepeatPenalty: 1.15,
			NumPredict:    700,
			NumCtx:        4096,
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("error serializando petición con imagen: %v", err)
	}

	resp, err := c.client.Post(c.baseURL+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("error conectando a Ollama con imagen: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama retornó status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("error decodificando respuesta con imagen: %v", err)
	}

	return ollamaResp.Response, nil
}

// VerificarConexion comprueba que Ollama esté disponible
func (c *OllamaClient) VerificarConexion() error {
	req := OllamaRequest{
		Model:   "llama3.2:3b",
		Prompt:  "Hola",
		Stream:  false,
		Options: Options{Temperature: 0.0},
	}

	body, _ := json.Marshal(req)
	resp, err := c.client.Post(c.baseURL+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("no se puede conectar a Ollama en %s: %v", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Ollama retornó status %d", resp.StatusCode)
	}
	return nil
}

// GenerarJSON pide al modelo una respuesta JSON, sin modo pensamiento y con temperatura 0
// (decisiones del agente: deben ser estables).
func (c *OllamaClient) GenerarJSON(model, system, prompt string) (string, error) {
	sinPensar := false
	req := OllamaRequest{Model: model, Prompt: prompt, System: system, Stream: false, Format: "json", Think: &sinPensar,
		Options: Options{Temperature: 0, NumCtx: 8192, NumPredict: 300}}
	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	resp, err := c.client.Post(c.baseURL+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("error conectando a Ollama: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama retornó status %d: %s", resp.StatusCode, string(b))
	}
	var r OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	return r.Response, nil
}
