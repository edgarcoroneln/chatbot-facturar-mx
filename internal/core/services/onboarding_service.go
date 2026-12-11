package services

import (
	"log"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// OnboardingService implementa el caso de uso de configuración inicial
type OnboardingService struct {
	usuarioRepo ports.UsuarioEmisorRepository
	telegram    ports.TelegramService
	drive       ports.DriveService
	sheets      ports.SheetsService
	llm         ports.LLMService
}

// NewOnboardingService crea una instancia del servicio de onboarding
func NewOnboardingService(
	usuarioRepo ports.UsuarioEmisorRepository,
	tg ports.TelegramService,
	drive ports.DriveService,
	sheets ports.SheetsService,
	llm ports.LLMService,
) *OnboardingService {
	return &OnboardingService{
		usuarioRepo: usuarioRepo,
		telegram:    tg,
		drive:       drive,
		sheets:      sheets,
		llm:         llm,
	}
}

// ConfigurarUsuarioEmisor guarda los datos fiscales del usuario
func (s *OnboardingService) ConfigurarUsuarioEmisor(rfc, nombre, regimen, cp, correo string) error {
	existe := s.usuarioRepo.Existe()
	var u *domain.UsuarioEmisor
	var err error

	if existe {
		u, err = s.usuarioRepo.Obtener()
		if err != nil {
			return err
		}
	} else {
		u = &domain.UsuarioEmisor{}
	}

	u.RFC = rfc
	u.Nombre = nombre
	u.RegimenFiscal = regimen
	u.CodigoPostal = cp
	u.Correo = correo
	u.Configurado = true
	u.FechaAlta = "2026-12-10" // placeholder, usar fecha real

	return s.usuarioRepo.Guardar(u)
}

// ExtraerCartaSituacion extrae datos fiscales de la carta del SAT
func (s *OnboardingService) ExtraerCartaSituacion(pdf []byte) (map[string]interface{}, error) {
	datos, err := s.llm.ExtraerDatosCartaSituacion(pdf)
	if err != nil {
		log.Printf("Error extrayendo carta de situación fiscal: %v", err)
		return nil, err
	}
	return datos, nil
}

// ConfigurarDrive guarda la carpeta de Google Drive destino
func (s *OnboardingService) ConfigurarDrive(carpetaID string) error {
	log.Printf("Configurando carpeta de Drive: %s", carpetaID)
	// Aquí se validaría la conexión con Drive API
	return nil
}

// ConfigurarSheets configura la hoja de cálculo para registro
func (s *OnboardingService) ConfigurarSheets(sheetsID string) error {
	log.Printf("Configurando Google Sheets: %s", sheetsID)
	return nil
}
