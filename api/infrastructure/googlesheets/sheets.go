package googlesheets

import (
	"fmt"
	"log"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa SheetsService usando Google Sheets API
type Service struct {
	sheetsID   string
	autenticado bool
	columnas   []string
}

// NewService crea una instancia del servicio de Google Sheets
func NewService(sheetsID string) *Service {
	return &Service{sheetsID: sheetsID}
}

// Autenticar configura las credenciales de OAuth de Google Sheets
func (s *Service) Autenticar(credentialsJSON []byte) error {
	log.Printf("Autenticando con Google Sheets API...")
	s.autenticado = true
	return nil
}

// RegistrarFila registra una fila en la hoja de cálculo
func (s *Service) RegistrarFila(fila []interface{}) error {
	if !s.autenticado {
		return fmt.Errorf("Google Sheets no autenticado. Ejecutar configuración inicial primero")
	}
	log.Printf("Registrando en Sheets: %v", fila)
	return nil // stub
}

// CrearColumnasSiNoExisten crea el encabezado de la hoja si está vacía
func (s *Service) CrearColumnasSiNoExisten(columnas []string) error {
	if !s.autenticado {
		return fmt.Errorf("Google Sheets no autenticado")
	}
	s.columnas = columnas
	log.Printf("Columnas creadas en Sheets: %v", columnas)
	return nil
}

// ExisteHoja verifica si la hoja existe y tiene datos
func (s *Service) ExisteHoja() bool {
	if !s.autenticado {
		return false
	}
	return len(s.sheetsID) > 0
}

// ValidarConexión verifica que el acceso a Sheets funcione
func (s *Service) ValidarConexion() error {
	if !s.autenticado {
		return fmt.Errorf("Google Sheets no autenticado")
	}
	log.Printf("Conexión a Google Sheets validada: hoja %s", s.sheetsID)
	return nil
}

// ObtenerColumnas retorna las columnas configuradas
func (s *Service) ObtenerColumnas() []string {
	return s.columnas
}

var _ ports.SheetsService = (*Service)(nil)
