package telegram

import (
	"log"

	"asistente-facturacion/internal/core/services"
)

// Bot implementa TelegramService usando polling o webhook
type Bot struct {
	token          string
	mode           string
	facturacionSvc *services.FacturacionService
	onboardingSvc  *services.OnboardingService
}

// NewBot crea una instancia del bot de Telegram
func NewBot(token, mode string) (*Bot, error) {
	log.Printf("Inicializando bot de Telegram en modo: %s", mode)
	return &Bot{token: token, mode: mode}, nil
}

// SetServicios conecta los servicios de dominio al bot
func (b *Bot) SetServicios(facturacion *services.FacturacionService, onboarding *services.OnboardingService) {
	b.facturacionSvc = facturacion
	b.onboardingSvc = onboarding
	log.Println("Servicios de dominio conectados al bot")
}

// IniciarPolling inicia el bot en modo polling (local)
func (b *Bot) IniciarPolling() error {
	log.Println("Bot iniciado en modo polling (local)")
	// Aquí se usa github.com/go-telegram-bot-api/telegram-bot-api/v5
	// Los handlers llaman a b.facturacionSvc y b.onboardingSvc
	return nil
}

// IniciarWebhook inicia el bot en modo webhook (producción en VPS)
func (b *Bot) IniciarWebhook(url string) error {
	log.Println("Bot iniciado en modo webhook")
	return nil
}

// EnviarMensaje envía un texto por Telegram
func (b *Bot) EnviarMensaje(chatID int64, texto string) error {
	log.Printf("Enviando mensaje a chat %d: %s", chatID, texto)
	return nil
}

// EnviarDocumento envía un archivo por Telegram
func (b *Bot) EnviarDocumento(chatID int64, contenido []byte, nombreArchivo string) error {
	log.Printf("Enviando documento %s a chat %d", nombreArchivo, chatID)
	return nil
}
