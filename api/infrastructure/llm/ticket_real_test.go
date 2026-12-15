package llm

import (
	"os"
	"testing"

	"asistente-facturacion/internal/core/services"
)

// TestTicketReal manda una foto de ticket al llava local. Solo corre con TICKET_IMG=ruta.jpg
// (y Ollama encendido en OLLAMA_URL o http://localhost:11434).
func TestTicketReal(t *testing.T) {
	ruta := os.Getenv("TICKET_IMG")
	if ruta == "" {
		t.Skip("define TICKET_IMG para probar contra Ollama")
	}
	img, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	url := os.Getenv("OLLAMA_URL")
	if url == "" {
		url = "http://localhost:11434"
	}
	datos, err := NewService(url, "llama3.2:3b", "", "", "", false).ExtraerDatosTicket(img)
	if err != nil {
		t.Fatalf("ExtraerDatosTicket: %v", err)
	}
	t.Logf("respuesta de llava: %v", datos)
	d := services.NormalizarDatosTicket(datos)
	t.Logf("normalizado: %+v", d)
	if f := d.Faltantes(); len(f) > 0 {
		t.Errorf("faltan datos indispensables: %v", f)
	}
}
