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
	Temperature float64 `json:"temperature,omitempty"`
	TopP        float64 `json:"top_p,omitempty"`
	TopK        int     `json:"top_k,omitempty"`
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
		Model:   model,
		Prompt:  prompt,
		Stream:  false,
		Format:  format,
		System:  system,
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
		Model:   model,
		Prompt:  prompt,
		Stream:  false,
		Format:  format,
		System:  system,
		Images:  images,
		Options: Options{
			Temperature: 0.1,
			TopP:        0.9,
			TopK:        40,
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
