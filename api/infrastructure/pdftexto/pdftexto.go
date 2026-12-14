// Package pdftexto extrae el texto de PDFs con texto embebido, como la Constancia de
// Situación Fiscal que descarga el SAT (HU-17). No sirve para PDFs escaneados (imágenes).
package pdftexto

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"

	"asistente-facturacion/internal/core/ports"
)

// ErrSinTexto indica que el PDF no tiene texto que extraer (p. ej. un escaneo).
var ErrSinTexto = errors.New("el PDF no contiene texto")

// Extractor implementa ports.ExtractorTextoPDF.
type Extractor struct{}

// New crea el extractor de texto de PDF.
func New() *Extractor { return &Extractor{} }

// ExtraerTexto regresa el texto plano de todas las páginas del PDF.
func (e *Extractor) ExtraerTexto(contenido []byte) (texto string, err error) {
	// La librería puede entrar en pánico con PDFs dañados: se convierte en error.
	defer func() {
		if r := recover(); r != nil {
			texto, err = "", fmt.Errorf("PDF ilegible: %v", r)
		}
	}()

	r, err := pdf.NewReader(bytes.NewReader(contenido), int64(len(contenido)))
	if err != nil {
		return "", fmt.Errorf("no se pudo abrir el PDF: %w", err)
	}
	plano, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("no se pudo leer el texto del PDF: %w", err)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(plano); err != nil {
		return "", fmt.Errorf("no se pudo leer el texto del PDF: %w", err)
	}
	if strings.TrimSpace(buf.String()) == "" {
		return "", ErrSinTexto
	}
	return buf.String(), nil
}

var _ ports.ExtractorTextoPDF = (*Extractor)(nil)
