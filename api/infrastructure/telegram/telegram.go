package telegram

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"asistente-facturacion/internal/core/services"
)

// Bot implementa el bot de Telegram con polling y botones inline
type Bot struct {
	api            *tgbotapi.BotAPI
	token          string
	mode           string
	facturacionSvc *services.FacturacionService
	onboardingSvc  *services.OnboardingService
	chatID         int64 // chat ID del usuario propietario
}

// NewBot crea una instancia del bot de Telegram
func NewBot(token, mode string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("error creando bot de Telegram: %v", err)
	}

	api.Debug = false

	log.Printf("Autorizado en cuenta %s", api.Self.UserName)

	return &Bot{
		api:   api,
		token: token,
		mode:  mode,
	}, nil
}

// SetServicios conecta los servicios de dominio al bot
func (b *Bot) SetServicios(facturacion *services.FacturacionService, onboarding *services.OnboardingService) {
	b.facturacionSvc = facturacion
	b.onboardingSvc = onboarding
	log.Println("Servicios de dominio conectados al bot de Telegram")
}

// IniciarPolling inicia el bot en modo polling (local)
func (b *Bot) IniciarPolling() error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	log.Println("Bot de Telegram iniciado en modo polling. Esperando mensajes...")

	for update := range updates {
		// Manejar callback queries de botones inline
		if update.CallbackQuery != nil {
			b.manejarCallback(update.CallbackQuery)
			continue
		}

		if update.Message == nil {
			continue
		}

		// Guardar el chat ID del primer usuario que interactúe
		if b.chatID == 0 {
			b.chatID = update.Message.Chat.ID
			log.Printf("Chat ID registrado: %d", b.chatID)
		}

		// Manejar comandos
		if update.Message.IsCommand() {
			b.manejarComando(update.Message)
			continue
		}

		// Manejar fotos (tickets)
		if update.Message.Photo != nil {
			b.manejarFoto(update.Message)
			continue
		}

		// Manejar documentos (PDFs)
		if update.Message.Document != nil {
			b.manejarDocumento(update.Message)
			continue
		}

		// Manejar texto (respuestas a solicitudes del agente)
		if update.Message.Text != "" {
			b.manejarTexto(update.Message)
			continue
		}
	}

	return nil
}

// IniciarWebhook inicia el bot en modo webhook (producción en VPS)
func (b *Bot) IniciarWebhook(url string) error {
	log.Printf("Modo webhook no implementado aún. URL: %s", url)
	return fmt.Errorf("webhook no implementado, usar polling")
}

// EnviarMensaje envía un texto por Telegram
func (b *Bot) EnviarMensaje(chatID int64, texto string) error {
	msg := tgbotapi.NewMessage(chatID, texto)
	msg.ParseMode = "Markdown"
	_, err := b.api.Send(msg)
	return err
}

// EnviarMensajeConBotones envía un texto con botones inline
func (b *Bot) EnviarMensajeConBotones(chatID int64, texto string, botones [][]tgbotapi.InlineKeyboardButton) error {
	msg := tgbotapi.NewMessage(chatID, texto)
	msg.ParseMode = "Markdown"
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(botones...)
	_, err := b.api.Send(msg)
	return err
}

// EnviarDocumento envía un archivo por Telegram
func (b *Bot) EnviarDocumento(chatID int64, contenido []byte, nombreArchivo string) error {
	fileBytes := tgbotapi.FileBytes{
		Name:  nombreArchivo,
		Bytes: contenido,
	}
	msg := tgbotapi.NewDocument(chatID, fileBytes)
	_, err := b.api.Send(msg)
	return err
}

// descargarArchivoDeTelegram descarga un archivo de los servidores de Telegram
func (b *Bot) descargarArchivoDeTelegram(fileID string) ([]byte, error) {
	file, err := b.api.GetFile(tgbotapi.FileConfig{FileID: fileID})
	if err != nil {
		return nil, fmt.Errorf("error obteniendo metadata de archivo: %v", err)
	}

	fileURL := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", b.token, file.FilePath)
	resp, err := http.Get(fileURL)
	if err != nil {
		return nil, fmt.Errorf("error descargando archivo: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error descargando archivo: status %d", resp.StatusCode)
	}

	contenido, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error leyendo contenido de archivo: %v", err)
	}

	return contenido, nil
}

// responderCallback responde a un callback query para quitar el "loading" del botón
func (b *Bot) responderCallback(callbackID string, texto string) error {
	callback := tgbotapi.NewCallback(callbackID, texto)
	_, err := b.api.Request(callback)
	return err
}

// manejarCallback procesa las pulsaciones de botones inline
func (b *Bot) manejarCallback(query *tgbotapi.CallbackQuery) {
	chatID := query.Message.Chat.ID
	data := query.Data

	// Responder al callback para quitar el reloj de carga
	b.responderCallback(query.ID, "")

	switch data {
	case "menu_principal":
		b.enviarMenuPrincipal(chatID)
	case "btn_config":
		b.cmdConfig(chatID)
	case "btn_estado":
		b.cmdEstado(chatID)
	case "btn_comercios":
		b.cmdComercios(chatID)
	case "btn_ayuda":
		b.cmdAyuda(chatID)
	case "btn_facturar":
		b.btnFacturar(chatID)
	case "btn_drive":
		b.btnConfigurarDrive(chatID)
	case "btn_sheets":
		b.btnConfigurarSheets(chatID)
	default:
		b.EnviarMensaje(chatID, "❓ Opción no reconocida. Usa el menú principal.")
	}
}

// enviarMenuPrincipal muestra el menú con botones inline
func (b *Bot) enviarMenuPrincipal(chatID int64) {
	texto := `
🤖 *Asistente de Facturación CFDI (México)*

Bienvenido. Selecciona una opción del menú:
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{
			tgbotapi.NewInlineKeyboardButtonData("⚙️ Configurar datos fiscales", "btn_config"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("📊 Estado de facturas", "btn_estado"),
			tgbotapi.NewInlineKeyboardButtonData("🏪 Comercios", "btn_comercios"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("📷 Facturar ticket", "btn_facturar"),
			tgbotapi.NewInlineKeyboardButtonData("☁️ Google Drive", "btn_drive"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("📋 Google Sheets", "btn_sheets"),
			tgbotapi.NewInlineKeyboardButtonData("❓ Ayuda", "btn_ayuda"),
		},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// btnFacturar solicita al usuario que envíe una foto de ticket
func (b *Bot) btnFacturar(chatID int64) {
	if b.onboardingSvc == nil {
		b.EnviarMensaje(chatID, "⚠️ Servicio no disponible")
		return
	}

	usuario, err := b.onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil || !usuario.Configurado {
		b.EnviarMensajeConBotones(chatID,
			"⚠️ Primero configura tus datos fiscales antes de facturar.",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("⚙️ Configurar ahora", "btn_config")},
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
		return
	}

	b.EnviarMensaje(chatID, "📷 Envía una foto de tu ticket o factura para empezar la facturación CFDI.")
}

// btnConfigurarDrive solicita configurar Google Drive
func (b *Bot) btnConfigurarDrive(chatID int64) {
	b.EnviarMensaje(chatID, "☁️ Envía el ID o URL de la carpeta de Google Drive donde guardar las facturas.")
}

// btnConfigurarSheets solicita configurar Google Sheets
func (b *Bot) btnConfigurarSheets(chatID int64) {
	b.EnviarMensaje(chatID, "📋 Envía el ID o URL de la hoja de Google Sheets para registrar las facturas.")
}

// manejarComando procesa los comandos de Telegram
func (b *Bot) manejarComando(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	comando := msg.Command()

	switch comando {
	case "start":
		b.enviarMenuPrincipal(chatID)
	case "config":
		b.cmdConfig(chatID)
	case "estado":
		b.cmdEstado(chatID)
	case "comercios":
		b.cmdComercios(chatID)
	case "ayuda":
		b.cmdAyuda(chatID)
	default:
		b.EnviarMensajeConBotones(chatID,
			"❓ Comando no reconocido. Usa los botones del menú o /start.",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
	}
}

// cmdStart envía el menú principal con botones
func (b *Bot) cmdStart(chatID int64) {
	b.enviarMenuPrincipal(chatID)
}

// cmdConfig inicia el proceso de configuración
func (b *Bot) cmdConfig(chatID int64) {
	texto := `
⚙️ *Configuración Inicial*

Para configurar el sistema necesito tus datos fiscales. Envía la información en este formato:

*RFC|Nombre|Régimen Fiscal|Código Postal|Correo*

Ejemplo:
` + "`XEXX010101000|Juan Pérez|601|06500|juan@email.com`" + `

*Opcional:* También puedes enviar tu carta de situación fiscal (PDF del SAT) y el agente extraerá los datos automáticamente.

Luego configuraremos Google Drive y Google Sheets.
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdEstado muestra el estado de las facturas
func (b *Bot) cmdEstado(chatID int64) {
	if b.facturacionSvc == nil {
		b.EnviarMensaje(chatID, "⚠️ Servicio de facturación no disponible")
		return
	}

	pendientes, _ := b.facturacionSvc.ListarFacturasPorEstado("PENDIENTE")
	completadas, _ := b.facturacionSvc.ListarFacturasPorEstado("COMPLETADA")
	fallidas, _ := b.facturacionSvc.ListarFacturasPorEstado("FALLIDA")

	texto := fmt.Sprintf("📊 *Estado de Facturas*\n\n")
	texto += fmt.Sprintf("✅ Completadas: %d\n", len(completadas))
	texto += fmt.Sprintf("⏳ Pendientes: %d\n", len(pendientes))
	texto += fmt.Sprintf("❌ Fallidas: %d\n", len(fallidas))

	if len(fallidas) > 0 {
		texto += "\n⚠️ Hay facturas falladas que requieren tu atención."
	}

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdComercios muestra el catálogo de comercios
func (b *Bot) cmdComercios(chatID int64) {
	comercios, err := b.facturacionSvc.ListarComercios()
	if err != nil {
		b.EnviarMensaje(chatID, "⚠️ Error obteniendo catálogo de comercios")
		return
	}

	if len(comercios) == 0 {
		b.EnviarMensajeConBotones(chatID,
			"📭 No hay comercios en el catálogo aún. Empieza a facturar tickets para que el agente los aprenda.",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
		return
	}

	texto := "🏪 *Catálogo de Comercios*\n\n"
	for _, c := range comercios {
		credenciales := "No"
		if c.RequiereCredencial {
			credenciales = "Sí"
		}
		texto += fmt.Sprintf("• %s\n  Portal: %s\n  Requiere credenciales: %s\n\n", c.Nombre, c.PortalURL, credenciales)
	}

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdAyuda muestra la ayuda
func (b *Bot) cmdAyuda(chatID int64) {
	texto := `
❓ *Ayuda - Asistente de Facturación CFDI*

*Menú disponible:*
• ⚙️ Configurar datos fiscales
• 📊 Estado de facturas
• 🏪 Comercios aprendidos
• 📷 Facturar ticket
• ☁️ Google Drive
• 📋 Google Sheets

*Flujo de facturación:*
1. Configura tus datos fiscales
2. Configura Google Drive y Sheets
3. Envía una foto de tu ticket
4. El agente genera la CFDI
5. Recibes XML y PDF en Google Drive

*Reporte diario:*
Cada día a las 23:59 (CDMX) si hay facturas nuevas.
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// manejarFoto procesa una foto enviada por el usuario (ticket)
func (b *Bot) manejarFoto(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID

	if b.facturacionSvc == nil || b.onboardingSvc == nil {
		b.EnviarMensaje(chatID, "⚠️ El sistema no está configurado completamente. Usa /config primero.")
		return
	}

	// Verificar que el usuario emisor esté configurado
	usuario, err := b.onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil || !usuario.Configurado {
		b.EnviarMensajeConBotones(chatID,
			"⚠️ Primero configura tus datos fiscales antes de enviar tickets.",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("⚙️ Configurar ahora", "btn_config")},
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
		return
	}

	// Obtener el archivo de la foto (resolución más alta)
	foto := msg.Photo[len(msg.Photo)-1]
	fileID := foto.FileID

	// Descargar la imagen de los servidores de Telegram
	contenido, err := b.descargarArchivoDeTelegram(fileID)
	if err != nil {
		log.Printf("Error descargando foto: %v", err)
		b.EnviarMensaje(chatID, "❌ Error descargando la imagen. Intenta de nuevo.")
		return
	}

	b.EnviarMensaje(chatID, "📷 Foto recibida. Procesando ticket...")

	// Procesar el ticket a través del servicio de facturación
	err = b.facturacionSvc.ProcesarTicket(chatID, contenido)
	if err != nil {
		log.Printf("Error procesando ticket: %v", err)
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error procesando ticket: %s", err.Error()))
		return
	}

	b.EnviarMensaje(chatID, "✅ Ticket recibido y en proceso de facturación.")
}

// manejarDocumento procesa un documento enviado (PDF, carta de situación fiscal)
func (b *Bot) manejarDocumento(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	documento := msg.Document

	log.Printf("Documento recibido: %s (%d bytes)", documento.FileName, documento.FileSize)

	// Descargar el documento
	contenido, err := b.descargarArchivoDeTelegram(documento.FileID)
	if err != nil {
		log.Printf("Error descargando documento: %v", err)
		b.EnviarMensaje(chatID, "❌ Error descargando el documento.")
		return
	}

	// Verificar si es una carta de situación fiscal
	nombreLower := strings.ToLower(documento.FileName)
	if strings.Contains(nombreLower, "carta") ||
		strings.Contains(nombreLower, "situacion") ||
		strings.Contains(nombreLower, "situación") {
		b.EnviarMensaje(chatID, "📄 Carta de situación fiscal recibida. Procesando...")

		datos, err := b.onboardingSvc.ExtraerCartaSituacion(contenido)
		if err != nil {
			b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error extrayendo datos de la carta: %s", err.Error()))
			return
		}

		rfc, _ := datos["rfc"].(string)
		nombre, _ := datos["nombre"].(string)
		regimen, _ := datos["regimen_fiscal"].(string)
		cp, _ := datos["codigo_postal"].(string)
		correo, _ := datos["correo"].(string)

		if rfc != "" {
			err = b.onboardingSvc.ConfigurarUsuarioEmisor(rfc, nombre, regimen, cp, correo)
			if err != nil {
				b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error guardando datos fiscales: %s", err.Error()))
				return
			}
			b.EnviarMensaje(chatID, "✅ Datos fiscales extraídos de la carta de situación fiscal y guardados.")
		} else {
			b.EnviarMensaje(chatID, "⚠️ No se pudo extraer el RFC de la carta de situación fiscal. Configura los datos manualmente.")
		}
		return
	}

	// Si es un PDF de ticket, procesarlo
	if strings.HasSuffix(nombreLower, ".pdf") {
		b.EnviarMensaje(chatID, "📄 PDF recibido. Procesando ticket...")

		err = b.facturacionSvc.ProcesarTicket(chatID, contenido)
		if err != nil {
			log.Printf("Error procesando PDF: %v", err)
			b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error procesando PDF: %s", err.Error()))
			return
		}

		b.EnviarMensaje(chatID, "✅ PDF procesado y en proceso de facturación.")
		return
	}

	b.EnviarMensaje(chatID, "📎 Documento recibido. Tipo no reconocido para facturación.")
}

// manejarTexto procesa mensajes de texto (respuestas a solicitudes del agente)
func (b *Bot) manejarTexto(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	texto := msg.Text

	log.Printf("Texto recibido de chat %d: %s", chatID, texto)

	// Intentar parsear como datos fiscales (formato: RFC|Nombre|Régimen|CP|Correo)
	if strings.Contains(texto, "|") {
		partes := strings.Split(texto, "|")
		if len(partes) == 5 {
			err := b.onboardingSvc.ConfigurarUsuarioEmisor(
				strings.TrimSpace(partes[0]),
				strings.TrimSpace(partes[1]),
				strings.TrimSpace(partes[2]),
				strings.TrimSpace(partes[3]),
				strings.TrimSpace(partes[4]),
			)
			if err != nil {
				b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error: %s", err.Error()))
				return
			}
			b.EnviarMensajeConBotones(chatID,
				"✅ Datos fiscales configurados correctamente.\n\nAhora configura tu carpeta de Google Drive. Envía el ID o URL de la carpeta.",
				[][]tgbotapi.InlineKeyboardButton{
					{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
				},
			)
			return
		}
	}

	// Si no es formato de datos fiscales, mostrar menú principal
	b.enviarMenuPrincipal(chatID)
}

// ObtenerChatID retorna el chat ID registrado
func (b *Bot) ObtenerChatID() int64 {
	return b.chatID
}
