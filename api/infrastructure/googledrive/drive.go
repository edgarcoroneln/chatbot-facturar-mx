package googledrive

import (
	"log"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa DriveService usando Google Drive API
type Service struct {
	carpetaID string
}

// NewService crea una instancia del servicio de Google Drive
func NewService(carpetaID string) *Service {
	return &Service{carpetaID: carpetaID}
}

// SubirArchivo sube un archivo a Google Drive y retorna el link
func (s *Service) SubirArchivo(nombreArchivo string, contenido []byte, carpetaID string) (string, error) {
	log.Printf("Subiendo a Drive: %s (%d bytes)", nombreArchivo, len(contenido))
	return "https://drive.google.com/file/d/placeholder", nil // stub
}

// CrearCarpeta crea una carpeta en Google Drive
func (s *Service) CrearCarpeta(nombre string, carpetaPadreID string) (string, error) {
	log.Printf("Creando carpeta en Drive: %s", nombre)
	return "folder_placeholder_id", nil // stub
}
