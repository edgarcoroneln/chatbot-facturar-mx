package playwright

import (
	"log"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa PlaywrightService para navegación autónoma
type Service struct {
	headless bool
	chromePath string
}

// NewService crea una instancia del servicio de navegación
func NewService(headless bool, chromePath string) *Service {
	return &Service{headless: headless, chromePath: chromePath}
}

// NavegarPortal navega el portal del comercio y descarga XML/PDF
func (s *Service) NavegarPortal(url string, campos map[string]string) (xml []byte, pdf []byte, err error) {
	log.Printf("Navegando portal: %s", url)
	log.Printf("Campos a llenar: %v", campos)
	// Aquí se usa Playwright con Chromium headless
	return nil, nil, nil // stub
}
