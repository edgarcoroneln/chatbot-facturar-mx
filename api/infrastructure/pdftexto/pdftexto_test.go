package pdftexto

import (
	"errors"
	"os"
	"testing"

	"asistente-facturacion/internal/core/services"
)

func TestExtraerTexto_PDFInvalido(t *testing.T) {
	if _, err := New().ExtraerTexto([]byte("esto no es un PDF")); err == nil {
		t.Error("se esperaba error con un archivo que no es PDF")
	}
}

// Prueba con una constancia real del SAT. Los PDF reales tienen datos personales y no se
// guardan en el repositorio: se indica la ruta con CSF_PDF.
//
//	CSF_PDF="/ruta/a/constancia.pdf" go test ./api/infrastructure/pdftexto/ -run Real -v
func TestConstanciaReal(t *testing.T) {
	ruta := os.Getenv("CSF_PDF")
	if ruta == "" {
		t.Skip("define CSF_PDF con la ruta de una Constancia de Situación Fiscal para correr esta prueba")
	}
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	texto, err := New().ExtraerTexto(contenido)
	if errors.Is(err, ErrSinTexto) {
		t.Fatal("el PDF no tiene texto (¿es un escaneo?)")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !services.EsConstanciaSituacionFiscal(texto) {
		t.Fatal("el texto no se reconoce como Constancia de Situación Fiscal")
	}
	d := services.ParsearConstanciaSituacionFiscal(texto)
	t.Logf("RFC=%s | Nombre=%s | Régimen=%s %s | CP=%s | Correo=%s",
		d.RFC, d.Nombre, d.RegimenFiscal, d.RegimenDescripcion, d.CodigoPostal, d.Correo)
	if f := d.Faltantes(); len(f) > 0 {
		t.Errorf("faltan campos: %v", f)
	}
}
