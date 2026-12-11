package services

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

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

// ConfigurarUsuarioEmisor guarda los datos fiscales del usuario después de validarlos
func (s *OnboardingService) ConfigurarUsuarioEmisor(rfc, nombre, regimen, cp, correo string) error {
	// Validar RFC mexicano (12 o 13 caracteres)
	if !validarRFCMexicano(rfc) {
		return fmt.Errorf("RFC inválido: %s (debe tener 12 o 13 caracteres, formato: 4 letras + 6 números + 3 alfanuméricos)", rfc)
	}

	// Validar código postal (5 dígitos)
	if !validarCP(cp) {
		return fmt.Errorf("Código postal inválido: %s (debe ser 5 dígitos)", cp)
	}

	existe := s.usuarioRepo.ExisteUsuarioEmisor()
	var u *domain.UsuarioEmisor
	var err error

	if existe {
		u, err = s.usuarioRepo.ObtenerUsuarioEmisor()
		if err != nil {
			return err
		}
	} else {
		u = &domain.UsuarioEmisor{}
	}

	u.RFC = strings.TrimSpace(rfc)
	u.Nombre = strings.TrimSpace(nombre)
	u.RegimenFiscal = strings.TrimSpace(regimen)
	u.CodigoPostal = strings.TrimSpace(cp)
	u.Correo = strings.TrimSpace(correo)
	u.Configurado = true
	u.FechaAlta = time.Now().Format("2006-01-02")

	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// validarRFCMexicano valida que el RFC tenga el formato correcto de México
// Persona moral: 3 letras + 6 números + 3 alfanuméricos (12 caracteres)
// Persona física: 4 letras + 6 números + 3 alfanuméricos (13 caracteres)
func validarRFCMexicano(rfc string) bool {
	rfc = strings.ToUpper(strings.TrimSpace(rfc))
	if len(rfc) != 12 && len(rfc) != 13 {
		return false
	}
	// Patrón: 3 o 4 letras, 6 dígitos, 3 alfanuméricos
	patron := `^[A-ZÑ]{3,4}[0-9]{6}[A-Z0-9]{3}$`
	match, _ := regexp.MatchString(patron, rfc)
	return match
}

// validarCP valida que el código postal sea 5 dígitos
func validarCP(cp string) bool {
	cp = strings.TrimSpace(cp)
	if len(cp) != 5 {
		return false
	}
	for _, c := range cp {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// ExtraerCartaSituacion extrae datos fiscales de la carta del SAT usando LLM
func (s *OnboardingService) ExtraerCartaSituacion(pdf []byte) (map[string]interface{}, error) {
	if s.llm == nil {
		return nil, fmt.Errorf("LLM service no configurado")
	}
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
	return nil
}

// ConfigurarSheets configura la hoja de cálculo para registro
func (s *OnboardingService) ConfigurarSheets(sheetsID string) error {
	log.Printf("Configurando Google Sheets: %s", sheetsID)
	return nil
}

// ObtenerUsuarioEmisor delega al repositorio
func (s *OnboardingService) ObtenerUsuarioEmisor() (*domain.UsuarioEmisor, error) {
	return s.usuarioRepo.ObtenerUsuarioEmisor()
}

