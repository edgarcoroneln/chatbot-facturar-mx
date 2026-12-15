package playwright

import (
	"os"
	"testing"
)

// Antes, con "--single-process", cerrar la primera pestaña tumbaba Chromium y la segunda fallaba
// con "target closed". Requiere Chromium de Playwright instalado: se omite con SIN_NAVEGADOR=1.
func TestVariasPaginasSeguidas(t *testing.T) {
	if os.Getenv("SIN_NAVEGADOR") != "" || testing.Short() {
		t.Skip("sin navegador")
	}
	s := NewService(true, "")
	if err := s.Iniciar(); err != nil {
		t.Skipf("Chromium no disponible: %v", err)
	}
	defer s.Cerrar()
	for i := 0; i < 3; i++ {
		p, err := s.nuevaPagina()
		if err != nil {
			t.Fatalf("pestaña %d: %v", i+1, err)
		}
		p.Close()
	}
}

// Si el navegador se cerró, nuevaPagina lo vuelve a lanzar.
func TestNuevaPagina_RelanzaSiSeCerro(t *testing.T) {
	if os.Getenv("SIN_NAVEGADOR") != "" || testing.Short() {
		t.Skip("sin navegador")
	}
	s := NewService(true, "")
	if err := s.Iniciar(); err != nil {
		t.Skipf("Chromium no disponible: %v", err)
	}
	defer s.Cerrar()
	s.browser.Close()
	p, err := s.nuevaPagina()
	if err != nil {
		t.Fatalf("no se relanzó el navegador: %v", err)
	}
	p.Close()
}
