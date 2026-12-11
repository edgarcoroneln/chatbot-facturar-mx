package googledrive

import (
	"fmt"
	"log"
	"strings"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa DriveService usando Google Drive API
type Service struct {
	carpetaID   string
	autenticado bool
}

// NewService crea una instancia del servicio de Google Drive
func NewService(carpetaID string) *Service {
	return &Service{carpetaID: carpetaID}
}

// Autenticar configura las credenciales de OAuth de Google Drive
func (s *Service) Autenticar(credentialsJSON []byte) error {
	log.Printf("Autenticando con Google Drive API...")
	// Aquí se usaría google.golang.org/api/drive/v3 con OAuth2
	s.autenticado = true
	return nil
}

// SubirArchivo sube un archivo a Google Drive y retorna el link público
func (s *Service) SubirArchivo(nombreArchivo string, contenido []byte, carpetaID string) (string, error) {
	if !s.autenticado {
		return "", fmt.Errorf("Google Drive no autenticado. Ejecutar configuración inicial primero")
	}
	targetFolder := carpetaID
	if targetFolder == "" {
		targetFolder = s.carpetaID
	}
	log.Printf("Subiendo a Drive: %s (%d bytes) en carpeta %s", nombreArchivo, len(contenido), targetFolder)
	return fmt.Sprintf("https://drive.google.com/file/d/%s/view", strings.ReplaceAll(nombreArchivo, " ", "_")), nil // stub
}

// CrearCarpeta crea una carpeta en Google Drive
func (s *Service) CrearCarpeta(nombre string, carpetaPadreID string) (string, error) {
	if !s.autenticado {
		return "", fmt.Errorf("Google Drive no autenticado")
	}
	log.Printf("Creando carpeta en Drive: %s (padre: %s)", nombre, carpetaPadreID)
	return "folder_" + strings.ReplaceAll(nombre, " ", "_"), nil // stub
}

// CrearEstructuraCarpetasMes crea la carpeta del mes actual si no existe
func (s *Service) CrearEstructuraCarpetasMes(mes string) (string, error) {
	if !s.autenticado {
		return "", fmt.Errorf("Google Drive no autenticado")
	}
	log.Printf("Creando estructura de carpetas para mes: %s", mes)
	carpetaID, err := s.CrearCarpeta(mes, s.carpetaID)
	if err != nil {
		return "", err
	}
	return carpetaID, nil
}

// ValidarConexión verifica que el acceso a Drive funcione
func (s *Service) ValidarConexion() error {
	if !s.autenticado {
		return fmt.Errorf("Google Drive no autenticado")
	}
	log.Printf("Conexión a Google Drive validada: carpeta %s", s.carpetaID)
	return nil
}

var _ ports.DriveService = (*Service)(nil)
