package ocr

import (
	"os"
	"strings"
	"testing"

	"asistente-facturacion/internal/core/services"
)

// TestOCRReal lee una foto real. Solo corre con TICKET_IMG=ruta.jpg.
func TestOCRReal(t *testing.T) {
	ruta := os.Getenv("TICKET_IMG")
	if ruta == "" {
		t.Skip("define TICKET_IMG para probar el OCR")
	}
	l, err := New()
	if err != nil {
		t.Skip(err)
	}
	img, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	texto, err := l.ExtraerTexto(img)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("motor %s:\n%s", l.Motor(), texto)
	if strings.TrimSpace(texto) == "" {
		t.Fatal("el OCR no regresó texto")
	}
	d := services.ParsearTextoTicket(texto)
	t.Logf("datos: comercio=%q fecha=%s total=%.2f folio=%q código=%q portal=%q sucursal=%q pago=%q",
		d.Comercio, d.Fecha.Format("2006-01-02"), d.Total, d.Folio, d.CodigoFacturacion, d.PortalFacturacion, d.Sucursal, d.FormaPago)
	if f := d.Faltantes(); len(f) > 0 {
		t.Errorf("faltan datos indispensables: %v", f)
	}
}

func TestExtraerTexto_ImagenVacia(t *testing.T) {
	l := &Lector{motor: "tesseract", binario: "tesseract"}
	if _, err := l.ExtraerTexto(nil); err == nil {
		t.Fatal("una imagen vacía debe dar error")
	}
}
