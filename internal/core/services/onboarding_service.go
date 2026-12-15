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

// OnboardingService implementa el caso de uso de configuración inicial (multiusuario)
type OnboardingService struct {
	usuarioRepo   ports.UsuarioEmisorRepository
	rfcEmisorRepo ports.RFCEmisorRepository // HU-38: multi-RFC
	telegram      ports.TelegramService
	drive         ports.DriveService
	sheets        ports.SheetsService
	llm           ports.LLMService
	pdfTexto      ports.ExtractorTextoPDF // HU-17: lectura de la constancia en PDF
	tenantID      int64
}

// NewOnboardingService crea una instancia del servicio de onboarding para un tenant
func NewOnboardingService(
	tenantID int64,
	usuarioRepo ports.UsuarioEmisorRepository,
	rfcEmisorRepo ports.RFCEmisorRepository, // HU-38
	tg ports.TelegramService,
	drive ports.DriveService,
	sheets ports.SheetsService,
	llm ports.LLMService,
) *OnboardingService {
	return &OnboardingService{
		usuarioRepo:   usuarioRepo,
		rfcEmisorRepo: rfcEmisorRepo, // HU-38
		telegram:      tg,
		drive:         drive,
		sheets:        sheets,
		llm:           llm,
		tenantID:      tenantID,
	}
}

// ConfigurarUsuarioEmisor guarda los datos fiscales del usuario después de validarlos (HU-16, HU-21)
// También crea automáticamente el primer RFCEmisor (HU-38)
func (s *OnboardingService) ConfigurarUsuarioEmisor(rfc, nombre, regimen, cp, correo string, chatID int64) error {
	// Validar RFC mexicano (12 o 13 caracteres)
	if !validarRFCMexicano(rfc) {
		return fmt.Errorf("RFC inválido: %s (debe tener 12 o 13 caracteres, formato: 4 letras + 6 números + 3 alfanuméricos)", rfc)
	}

	// Validar código postal (5 dígitos)
	if !validarCP(cp) {
		return fmt.Errorf("Código postal inválido: %s (debe ser 5 dígitos)", cp)
	}

	existe := s.usuarioRepo.ExisteUsuarioEmisor(s.tenantID)
	var u *domain.UsuarioEmisor
	var err error

	if existe {
		u, err = s.usuarioRepo.ObtenerUsuarioEmisor(s.tenantID)
		if err != nil {
			return err
		}
	} else {
		u = &domain.UsuarioEmisor{
			TenantID:      s.tenantID,
			ChatID:        chatID,
			Plan:          "gratis",
			CuotaRestante: 3,
		}
	}

	u.RFC = strings.TrimSpace(rfc)
	u.Nombre = strings.TrimSpace(nombre)
	u.RegimenFiscal = strings.TrimSpace(regimen)
	u.CodigoPostal = strings.TrimSpace(cp)
	u.Correo = strings.TrimSpace(correo)
	u.Configurado = true
	u.ChatID = chatID
	u.FechaAlta = time.Now().Format("2006-01-02")

	if err := s.usuarioRepo.GuardarUsuarioEmisor(u); err != nil {
		return err
	}

	// El RFC principal refleja estos datos (HU-38): se crea la primera vez y después se
	// actualiza, para que corregir datos o cambiar el correo no duplique RFCs.
	if s.rfcEmisorRepo != nil {
		rfcEmisor, errPrincipal := s.rfcEmisorRepo.ObtenerRFCPrincipal(s.tenantID)
		if errPrincipal != nil || rfcEmisor == nil {
			rfcEmisor = &domain.RFCEmisor{
				TenantID:    s.tenantID,
				EsPrincipal: true, // El primer RFC es el principal por defecto
				FechaAlta:   time.Now().Format("2006-01-02"),
				Activo:      true,
			}
		}
		rfcEmisor.RFC = strings.TrimSpace(rfc)
		rfcEmisor.Nombre = strings.TrimSpace(nombre)
		rfcEmisor.RegimenFiscal = strings.TrimSpace(regimen)
		rfcEmisor.CodigoPostal = strings.TrimSpace(cp)
		rfcEmisor.Correo = strings.TrimSpace(correo)
		if err := s.rfcEmisorRepo.GuardarRFCEmisor(rfcEmisor); err != nil {
			return err
		}
		// Vincular el RFC principal al usuario
		u.RFCPrincipalID = rfcEmisor.ID
	}
	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// GuardarRFCEmisor guarda un nuevo RFC para el usuario (HU-38)
func (s *OnboardingService) GuardarRFCEmisor(rfc, nombre, regimen, cp, correo string, esPrincipal bool) error {
	if s.rfcEmisorRepo == nil {
		return fmt.Errorf("RFCEmisorRepository no configurado")
	}
	if !validarRFCMexicano(rfc) {
		return fmt.Errorf("RFC inválido: %s", rfc)
	}
	if !validarCP(cp) {
		return fmt.Errorf("Código postal inválido: %s", cp)
	}

	fechaAlta := time.Now().Format("2006-01-02")
	rfcEnt := &domain.RFCEmisor{
		TenantID:      s.tenantID,
		RFC:           strings.TrimSpace(rfc),
		Nombre:        strings.TrimSpace(nombre),
		RegimenFiscal: strings.TrimSpace(regimen),
		CodigoPostal:  strings.TrimSpace(cp),
		Correo:        strings.TrimSpace(correo),
		EsPrincipal:   esPrincipal,
		FechaAlta:     fechaAlta,
		Activo:        true,
	}
	if err := s.rfcEmisorRepo.GuardarRFCEmisor(rfcEnt); err != nil {
		return err
	}

	// Si se marca como principal, actualizar el usuario
	if esPrincipal {
		u, err := s.usuarioRepo.ObtenerUsuarioEmisor(s.tenantID)
		if err != nil {
			return err
		}
		u.RFCPrincipalID = rfcEnt.ID
		return s.usuarioRepo.GuardarUsuarioEmisor(u)
	}
	return nil
}

// ListarRFCsEmisor lista todos los RFCs activos del usuario (HU-38)
func (s *OnboardingService) ListarRFCsEmisor() ([]*domain.RFCEmisor, error) {
	if s.rfcEmisorRepo == nil {
		return nil, fmt.Errorf("RFCEmisorRepository no configurado")
	}
	return s.rfcEmisorRepo.ListarRFCsPorTenant(s.tenantID)
}

// EstablecerRFCPrincipal marca un RFC como principal/favorito (HU-38)
func (s *OnboardingService) EstablecerRFCPrincipal(rfcID int64) error {
	if s.rfcEmisorRepo == nil {
		return fmt.Errorf("RFCEmisorRepository no configurado")
	}
	if err := s.rfcEmisorRepo.EstablecerRFCPrincipal(s.tenantID, rfcID); err != nil {
		return err
	}
	u, err := s.usuarioRepo.ObtenerUsuarioEmisor(s.tenantID)
	if err != nil {
		return err
	}
	u.RFCPrincipalID = rfcID
	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// EliminarRFCEmisor desactiva un RFC (soft delete) (HU-38)
func (s *OnboardingService) EliminarRFCEmisor(rfcID int64) error {
	if s.rfcEmisorRepo == nil {
		return fmt.Errorf("RFCEmisorRepository no configurado")
	}
	rfc, err := s.rfcEmisorRepo.ObtenerRFCEmisorPorID(rfcID, s.tenantID)
	if err != nil {
		return fmt.Errorf("RFC no encontrado: %v", err)
	}
	if rfc.EsPrincipal {
		return fmt.Errorf("no se puede eliminar el RFC principal. Cambie primero el RFC principal a otro")
	}
	return s.rfcEmisorRepo.EliminarRFCEmisor(rfcID, s.tenantID)
}

// AceptarPrivacidad registra el consentimiento de privacidad del usuario (HU-22)
// ActualizarCorreo cambia solo el correo donde los comercios mandan las facturas.
func (s *OnboardingService) ActualizarCorreo(correo string) error {
	u, err := s.usuarioRepo.ObtenerUsuarioEmisor(s.tenantID)
	if err != nil || u == nil || !u.Configurado {
		return fmt.Errorf("primero configura tus datos fiscales")
	}
	return s.ConfigurarUsuarioEmisor(u.RFC, u.Nombre, u.RegimenFiscal, u.CodigoPostal, correo, u.ChatID)
}

func (s *OnboardingService) AceptarPrivacidad(chatID int64) error {
	u, err := s.usuarioRepo.ObtenerUsuarioPorChatID(chatID)
	if err != nil {
		return fmt.Errorf("usuario no encontrado para chat_id %d", chatID)
	}
	u.ConsentimientoPrivacidad = true
	u.FechaConsentimiento = time.Now().Format("2006-01-02 15:04:05")
	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// ConfigurarDrive guarda la carpeta de Google Drive destino (HU-18, HU-21)
func (s *OnboardingService) ConfigurarDrive(tenantID int64, carpetaID string) error {
	u, err := s.usuarioRepo.ObtenerUsuarioEmisor(tenantID)
	if err != nil {
		return err
	}
	u.DriveCarpetaID = ExtraerIDGoogle(carpetaID)
	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// ConfigurarSheets configura la hoja de cálculo para registro (HU-20, HU-21)
func (s *OnboardingService) ConfigurarSheets(tenantID int64, sheetsID string) error {
	u, err := s.usuarioRepo.ObtenerUsuarioEmisor(tenantID)
	if err != nil {
		return err
	}
	u.SheetsID = ExtraerIDGoogle(sheetsID)
	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// ActualizarPlan actualiza el plan y la cuota del usuario (HU-24)
func (s *OnboardingService) ActualizarPlan(tenantID int64, plan string, cuota int) error {
	u, err := s.usuarioRepo.ObtenerUsuarioEmisor(tenantID)
	if err != nil {
		return err
	}
	u.Plan = plan
	u.CuotaRestante = cuota
	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// BorrarCuenta elimina todos los datos del usuario (derecho al olvido, HU-22)
func (s *OnboardingService) BorrarCuenta(tenantID int64) error {
	// En SQLite, eliminamos el usuario emisor. Las facturas y comercios
	// quedan huérfanas pero sin tenant_id válido (o se podrían eliminar por tenant_id).
	// Para MVP comercial, se marca como no configurado y se borran datos sensibles.
	u, err := s.usuarioRepo.ObtenerUsuarioEmisor(tenantID)
	if err != nil {
		return err
	}
	u.RFC = ""
	u.Nombre = ""
	u.RegimenFiscal = ""
	u.CodigoPostal = ""
	u.Correo = ""
	u.Configurado = false
	u.ConsentimientoPrivacidad = false
	u.DriveCarpetaID = ""
	u.SheetsID = ""
	return s.usuarioRepo.GuardarUsuarioEmisor(u)
}

// ObtenerUsuarioEmisor delega al repositorio (multiusuario)
func (s *OnboardingService) ObtenerUsuarioEmisor() (*domain.UsuarioEmisor, error) {
	return s.usuarioRepo.ObtenerUsuarioEmisor(s.tenantID)
}

// ObtenerUsuarioPorChatID busca un usuario por su chat_id de Telegram
func (s *OnboardingService) ObtenerUsuarioPorChatID(chatID int64) (*domain.UsuarioEmisor, error) {
	return s.usuarioRepo.ObtenerUsuarioPorChatID(chatID)
}

// SetExtractorPDF conecta el adaptador que lee el texto de PDFs (HU-17).
func (s *OnboardingService) SetExtractorPDF(e ports.ExtractorTextoPDF) {
	s.pdfTexto = e
}

// textoPDF regresa el texto del PDF, o "" si no hay extractor o el PDF no tiene texto.
func (s *OnboardingService) textoPDF(pdf []byte) string {
	if s.pdfTexto == nil {
		return ""
	}
	texto, err := s.pdfTexto.ExtraerTexto(pdf)
	if err != nil {
		log.Printf("No se pudo leer el texto del PDF: %v", err)
		return ""
	}
	return texto
}

// EsConstanciaSituacionFiscal indica si el contenido del PDF es una constancia del SAT,
// sin depender del nombre del archivo.
func (s *OnboardingService) EsConstanciaSituacionFiscal(pdf []byte) bool {
	return EsConstanciaSituacionFiscal(s.textoPDF(pdf))
}

// ExtraerCartaSituacion extrae los datos fiscales de la Constancia de Situación Fiscal del SAT
// (HU-17). Lee el texto del PDF y lo interpreta con reglas fijas; si no hay extractor de PDF o
// el texto no trae RFC, recurre al LLM.
func (s *OnboardingService) ExtraerCartaSituacion(pdf []byte) (map[string]interface{}, error) {
	if texto := s.textoPDF(pdf); texto != "" {
		d := ParsearConstanciaSituacionFiscal(texto)
		if d.RFC != "" {
			return map[string]interface{}{
				"rfc":                 d.RFC,
				"nombre":              d.Nombre,
				"regimen_fiscal":      d.RegimenFiscal,
				"regimen_descripcion": d.RegimenDescripcion,
				"codigo_postal":       d.CodigoPostal,
				"correo":              d.Correo,
				"faltantes":           d.Faltantes(),
			}, nil
		}
	}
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

// validarRFCMexicano valida que el RFC tenga el formato correcto de México
func validarRFCMexicano(rfc string) bool {
	rfc = strings.ToUpper(strings.TrimSpace(rfc))
	if len(rfc) != 12 && len(rfc) != 13 {
		return false
	}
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

var reIDGoogle = regexp.MustCompile(`(?:/folders/|/spreadsheets/d/|/d/|[?&]id=)([A-Za-z0-9_-]{10,})`)

// ExtraerIDGoogle obtiene el ID de una carpeta de Drive o una hoja de Sheets a partir de la URL
// que comparte el usuario (o regresa el texto tal cual si ya es un ID).
func ExtraerIDGoogle(valor string) string {
	valor = strings.TrimSpace(valor)
	if m := reIDGoogle.FindStringSubmatch(valor); m != nil {
		return m[1]
	}
	return valor
}
