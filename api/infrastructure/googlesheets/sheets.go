package googlesheets

import (
	"log"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa SheetsService usando Google Sheets API
type Service struct {
	sheetsID string
}

// NewService crea una instancia del servicio de Google Sheets
func NewService(sheetsID string) *Service {
	return &Service{sheetsID: sheetsID}
}

// RegistrarFila registra una fila en la hoja de cálculo
func (s *Service) RegistrarFila(fila []interface{}) error {
	log.Printf("Registrando en Sheets: %v", fila)
	return nil // stub
}

// ExisteHoja verifica si la hoja existe
func (s *Service) ExisteHoja() bool {
	return false // stub
}
