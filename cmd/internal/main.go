package main

import (
	"log"
	"os"
	"strconv"

	"asistente-facturacion/api/infrastructure/playwright"
	"asistente-facturacion/api/infrastructure/smtp"
	"asistente-facturacion/api/infrastructure/sqlite"
	"asistente-facturacion/api/infrastructure/telegram"
	"asistente-facturacion/api/infrastructure/googledrive"
	"asistente-facturacion/api/infrastructure/googlesheets"

	"asistente-facturacion/internal/core/services"
)

func main() {
	log.Println("Iniciando Asistente Facturación CFDI (México)")

	// 1. Cargar configuración desde variables de entorno
	dbPath := getEnv("DB_PATH", "/app/data/asistente.db")
	botToken := getEnv("TELEGRAM_BOT_TOKEN", "")
	botMode := getEnv("TELEGRAM_MODE", "polling")
	driveCarpetaID := getEnv("GOOGLE_DRIVE_CARPETA_ID", "")
	sheetsID := getEnv("GOOGLE_SHEETS_ID", "")

	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN no está configurado")
	}

	// 2. Inicializar repositorio SQLite (adaptador de persistencia)
	repo, err := sqlite.NewRepository(dbPath)
	if err != nil {
		log.Fatalf("Error inicializando SQLite: %v", err)
	}
	defer repo.Cerrar()

	// 3. Inicializar adaptadores de infraestructura
	tgBot, err := telegram.NewBot(botToken, botMode)
	if err != nil {
		log.Fatalf("Error inicializando Telegram bot: %v", err)
	}

	driveSvc := googledrive.NewService(driveCarpetaID)
	sheetsSvc := googlesheets.NewService(sheetsID)

	smtpSvc := smtp.NewService(
		getEnv("SMTP_HOST", "smtp.gmail.com"),
		getEnvInt("SMTP_PORT", 587),
		getEnv("SMTP_USER", ""),
		getEnv("SMTP_PASS", ""),
	)

	pwSvc := playwright.NewService(true, getEnv("CHROME_PATH", "/usr/bin/chromium-browser"))

	// 4. Inicializar servicios del dominio (casos de uso) con sus dependencias
	facturacionSvc := services.NewFacturacionService(
		repo, repo, repo,
		tgBot, driveSvc, sheetsSvc, smtpSvc, pwSvc, nil, // LLM se inyecta después
	)

	onboardingSvc := services.NewOnboardingService(
		repo, tgBot, driveSvc, sheetsSvc, nil, // LLM se inyecta después
	)

	// 5. Conectar los servicios al bot de Telegram
	tgBot.SetServicios(facturacionSvc, onboardingSvc)

	// 6. Ejecutar según el modo configurado
	switch botMode {
	case "webhook":
		log.Println("Modo webhook activado")
		tgBot.IniciarWebhook("") // URL se configura en producción
	case "polling":
		log.Println("Modo polling activado (local)")
		tgBot.IniciarPolling()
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
