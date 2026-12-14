package main

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"strconv"
	"sync"

	"asistente-facturacion/api/infrastructure/googledrive"
	"asistente-facturacion/api/infrastructure/googlesheets"
	"asistente-facturacion/api/infrastructure/llm"
	"asistente-facturacion/api/infrastructure/pdftexto"
	"asistente-facturacion/api/infrastructure/playwright"
	"asistente-facturacion/api/infrastructure/smtp"
	"asistente-facturacion/api/infrastructure/sqlite"
	"asistente-facturacion/api/infrastructure/telegram"

	"asistente-facturacion/internal/core/services"
)

// ServiceFactory crea servicios de dominio por tenant (multiusuario)
type ServiceFactory struct {
	repo             *sqlite.Repository
	driveSvc         *googledrive.Service
	sheetsSvc        *googlesheets.Service
	smtpSvc          *smtp.Service
	pwSvc            *playwright.Service
	llmSvc           *llm.Service
	bot              *telegram.Bot
	encryptionKey    []byte // clave maestra de cifrado (HU-23)
	mu               sync.Mutex
	servicesByTenant map[int64]*tenantServices
}

type tenantServices struct {
	facturacion *services.FacturacionService
	onboarding  *services.OnboardingService
	encryption  *services.EncryptionService
}

func NewServiceFactory(dbPath, botToken, botMode, driveCarpetaID, sheetsID, encryptionKey string) (*ServiceFactory, error) {
	repo, err := sqlite.NewRepository(dbPath)
	if err != nil {
		return nil, err
	}

	tgBot, err := telegram.NewBot(botToken, botMode)
	if err != nil {
		return nil, err
	}

	driveSvc := googledrive.NewService(driveCarpetaID)
	sheetsSvc := googlesheets.NewService(sheetsID)

	smtpSvc := smtp.NewService(
		getEnv("SMTP_HOST", "smtp.gmail.com"),
		getEnvInt("SMTP_PORT", 587),
		getEnv("SMTP_USER", ""),
		getEnv("SMTP_PASS", ""),
	)

	pwSvc := playwright.NewService(true, getEnv("PLAYWRIGHT_BROWSERS_PATH", ""))
	if err := pwSvc.Iniciar(); err != nil {
		log.Printf("Advertencia: Playwright/Chromium no disponible: %v", err)
	} else {
		defer pwSvc.Cerrar()
	}

	llmSvc := llm.NewService(
		getEnv("LLM_PRIMARIO_URL", "http://localhost:11434"),
		getEnv("LLM_PRIMARIO_MODEL", "llama3.2:3b"),
		getEnv("LLM_FRONTERA_URL", "https://generativelanguage.googleapis.com/v1"),
		getEnv("LLM_FRONTERA_MODEL", "gemini-1.5-flash"),
		getEnv("LLM_FRONTERA_API_KEY", ""),
		getEnvBool("LLM_FRONTERA_SOLO_SI_ESTRICTAMENTE_NECESARIO", true),
	)
	if err := llmSvc.VerificarConexion(); err != nil {
		log.Printf("Advertencia: Ollama no disponible: %v", err)
	}

	// Clave maestra de cifrado (requerida para AES-256-GCM, HU-23)
	var key []byte
	if encryptionKey != "" {
		key = []byte(encryptionKey)
		if len(key) != 32 {
			log.Fatalf("ENCRYPTION_KEY debe tener exactamente 32 bytes (256 bits). Longitud actual: %d", len(key))
		}
	} else {
		log.Fatal("ENCRYPTION_KEY no está configurada. Defínela en .env con 32 bytes exactos.")
	}

	factory := &ServiceFactory{
		repo:             repo,
		driveSvc:         driveSvc,
		sheetsSvc:        sheetsSvc,
		smtpSvc:          smtpSvc,
		pwSvc:            pwSvc,
		llmSvc:           llmSvc,
		bot:              tgBot,
		encryptionKey:    key,
		servicesByTenant: make(map[int64]*tenantServices),
	}

	// Conectar servicios al bot
	tgBot.SetFactory(factory)

	return factory, nil
}

// getOrCreateTenantServices obtiene o crea los servicios para un tenant
func (f *ServiceFactory) getOrCreateTenantServices(tenantID int64) *tenantServices {
	f.mu.Lock()
	defer f.mu.Unlock()

	if ts, ok := f.servicesByTenant[tenantID]; ok {
		return ts
	}

	// Derivar clave de cifrado por tenant (HU-23)
	claveTenant := services.DerivarClavePorTenant(f.encryptionKey, tenantID)
	encryptionSvc, err := services.NewEncryptionService(claveTenant)
	if err != nil {
		log.Printf("Advertencia: no se pudo crear servicio de cifrado para tenant %d: %v", tenantID, err)
	}

	ts := &tenantServices{
		facturacion: services.NewFacturacionService(
			tenantID, f.repo, f.repo, f.repo, f.repo, // HU-38: f.repo también implementa RFCEmisorRepository
			f.bot, f.driveSvc, f.sheetsSvc, f.smtpSvc, f.pwSvc, f.llmSvc, encryptionSvc,
		),
		onboarding: services.NewOnboardingService(
			tenantID, f.repo, f.repo, // HU-38: f.repo también implementa RFCEmisorRepository
			f.bot, f.driveSvc, f.sheetsSvc, f.llmSvc,
		),
		encryption: encryptionSvc,
	}
	ts.onboarding.SetExtractorPDF(pdftexto.New()) // HU-17: lectura de la constancia en PDF
	f.servicesByTenant[tenantID] = ts
	return ts
}

// GetOrCreateTenantServicesByChatID implementa ServiceFactory: busca el tenant_id por chat_id y retorna los servicios
func (f *ServiceFactory) GetOrCreateTenantServicesByChatID(chatID int64) (*services.FacturacionService, *services.OnboardingService, int64, error) {
	// Buscar el usuario por chat_id para obtener el tenant_id
	usuario, err := f.repo.ObtenerUsuarioPorChatID(chatID)
	if errors.Is(err, sql.ErrNoRows) {
		// Primer contacto de este chat: crear su tenant para que pueda hacer el onboarding (HU-21)
		usuario, err = f.repo.RegistrarTenantParaChat(chatID)
		if err == nil {
			log.Printf("Tenant %d creado para un chat nuevo", usuario.TenantID)
		}
	}
	if err != nil {
		return nil, nil, 0, err
	}
	ts := f.getOrCreateTenantServices(usuario.TenantID)
	return ts.facturacion, ts.onboarding, usuario.TenantID, nil
}

func main() {
	log.Println("Iniciando Asistente Facturación CFDI (México) - MVP Comercial")

	// 1. Cargar configuración desde variables de entorno
	dbPath := getEnv("DB_PATH", "/app/data/asistente.db")
	botToken := getEnv("TELEGRAM_BOT_TOKEN", "")
	botMode := getEnv("TELEGRAM_MODE", "polling")
	driveCarpetaID := getEnv("GOOGLE_DRIVE_CARPETA_ID", "")
	sheetsID := getEnv("GOOGLE_SHEETS_ID", "")

	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN no está configurado. Configúralo en .env")
	}

	// 2. Crear fábrica de servicios
	encryptionKey := getEnv("ENCRYPTION_KEY", "")
	factory, err := NewServiceFactory(dbPath, botToken, botMode, driveCarpetaID, sheetsID, encryptionKey)
	if err != nil {
		log.Fatalf("Error inicializando fábrica de servicios: %v", err)
	}
	defer factory.repo.Cerrar()

	// 3. Ejecutar según el modo configurado
	switch botMode {
	case "webhook":
		log.Println("Modo webhook activado")
		factory.bot.IniciarWebhook("")
	case "polling":
		log.Println("Modo polling activado (local)")
		factory.bot.IniciarPolling()
	default:
		log.Fatalf("Modo de Telegram no válido: %s", botMode)
	}
}

func getEnv(key, defaultValue string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if val, ok := os.LookupEnv(key); ok {
		if v, err := strconv.Atoi(val); err == nil {
			return v
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if val, ok := os.LookupEnv(key); ok {
		return val == "true" || val == "1"
	}
	return defaultValue
}
