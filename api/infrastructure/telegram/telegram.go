package telegram

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"asistente-facturacion/internal/core/services"
)

// EstadoUsuario representa en qué paso está el usuario en la configuración
type EstadoUsuario string

const (
	EstadoInicial          EstadoUsuario = "inicial"
	EstadoEsperaRFC        EstadoUsuario = "espera_rfc"
	EstadoEsperaNombre     EstadoUsuario = "espera_nombre"
	EstadoEsperaRegimen    EstadoUsuario = "espera_regimen"
	EstadoEsperaCP         EstadoUsuario = "espera_cp"
	EstadoEsperaCorreo     EstadoUsuario = "espera_correo"
	EstadoEsperaDrive         EstadoUsuario = "espera_drive"
	EstadoEsperaSheets        EstadoUsuario = "espera_sheets"
	EstadoEsperaPortalComercio EstadoUsuario = "espera_portal_comercio"
	EstadoEsperaCredencialesComercio EstadoUsuario = "espera_credenciales_comercio"
)

// Bot implementa el bot de Telegram con polling y botones inline
type Bot struct {
	api            *tgbotapi.BotAPI
	token          string
	mode           string
	facturacionSvc *services.FacturacionService
	onboardingSvc  *services.OnboardingService
	chatID         int64                                    // chat ID del usuario propietario
	estadosUsuarios map[int64]EstadoUsuario                 // estado de configuración por usuario
	datosUsuario       map[int64]map[string]string             // datos temporales del usuario en configuración
	comercioPendiente  map[int64]string                          // comercio pendiente de configurar por usuario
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
		api:             api,
		token:           token,
		mode:            mode,
		estadosUsuarios:  make(map[int64]EstadoUsuario),
		datosUsuario:     make(map[int64]map[string]string),
		comercioPendiente: make(map[int64]string),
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
		b.iniciarConfiguracion(chatID)
	case "btn_config_rfc":
		b.pedirRFC(chatID)
	case "btn_config_nombre":
		b.pedirNombre(chatID)
	case "btn_config_regimen":
		b.pedirRegimen(chatID)
	case "btn_config_cp":
		b.pedirCP(chatID)
	case "btn_config_correo":
		b.pedirCorreo(chatID)
	case "btn_config_drive":
		b.pedirDrive(chatID)
	case "btn_config_sheets":
		b.pedirSheets(chatID)
	case "btn_config_saltar":
		b.saltarPasoConfig(chatID)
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
	case "btn_credenciales_saltar":
		b.finalizarComercioNuevo(chatID)
	default:
		b.EnviarMensaje(chatID, "❓ Opción no reconocida. Usa el menú principal.")
	}
}

// enviarMenuPrincipal muestra el menú principal con botones grandes y claros
func (b *Bot) enviarMenuPrincipal(chatID int64) {
	texto := `
🤖 *Asistente de Facturación CFDI*

Selecciona una opción:
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{
			tgbotapi.NewInlineKeyboardButtonData("⚙️ 1. Configurar mis datos", "btn_config"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("📊 2. Estado de mis facturas", "btn_estado"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("🏪 3. Comercios registrados", "btn_comercios"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("📷 4. Facturar un ticket", "btn_facturar"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("☁️ 5. Configurar Google Drive", "btn_drive"),
			tgbotapi.NewInlineKeyboardButtonData("📋 6. Configurar Google Sheets", "btn_sheets"),
		},
		{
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
		b.iniciarConfiguracion(chatID)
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

// iniciarConfiguracion comienza el flujo paso a paso de configuración
func (b *Bot) iniciarConfiguracion(chatID int64) {
	b.limpiarDatosUsuario(chatID)
	b.pedirRFC(chatID)
}

// pedirRFC solicita el RFC del usuario
func (b *Bot) pedirRFC(chatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaRFC)

	texto := `
⚙️ *Configuración - Paso 1 de 7*

Ingresa tu *RFC* (con homoclave, 12 o 13 caracteres):

Ejemplo: ` + "`XEXX010101000`" + `

También puedes enviar tu carta de situación fiscal (PDF del SAT) para extraerlo automáticamente.
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// pedirNombre solicita el nombre o razón social
func (b *Bot) pedirNombre(chatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaNombre)

	texto := `
⚙️ *Configuración - Paso 2 de 7*

Ingresa tu *nombre o razón social*:

Ejemplo: ` + "`Juan Pérez`" + ` o ` + "`Mi Empresa S.A. de C.V.`" + `
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// pedirRegimen solicita el régimen fiscal
func (b *Bot) pedirRegimen(chatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaRegimen)

	texto := `
⚙️ *Configuración - Paso 3 de 7*

Ingresa tu *régimen fiscal* (SAT):

Ejemplo: ` + "`601`" + ` (General de personas físicas)

Si no lo sabes, escribe "Desconocido".
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// pedirCP solicita el código postal
func (b *Bot) pedirCP(chatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaCP)

	texto := `
⚙️ *Configuración - Paso 4 de 7*

Ingresa tu *código postal* (5 dígitos):

Ejemplo: ` + "`06500`" + `
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// pedirCorreo solicita el correo electrónico
func (b *Bot) pedirCorreo(chatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaCorreo)

	texto := `
⚙️ *Configuración - Paso 5 de 7*

Ingresa tu *correo electrónico*:

Ejemplo: ` + "`usuario@email.com`" + `
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// pedirDrive solicita la carpeta de Google Drive
func (b *Bot) pedirDrive(chatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaDrive)

	texto := `
☁️ *Configuración - Paso 6 de 7*

Envía el *ID o URL de la carpeta de Google Drive* donde se guardarán tus facturas (XML y PDF).

Ejemplo: ` + "`https://drive.google.com/drive/folders/abc123`" + ` o solo ` + "`abc123`" + `
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// pedirSheets solicita la hoja de Google Sheets
func (b *Bot) pedirSheets(chatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaSheets)

	texto := `
📋 *Configuración - Paso 7 de 7*

Envía el *ID o URL de tu hoja de Google Sheets* donde se registrarán las facturas.

Ejemplo: ` + "`https://docs.google.com/spreadsheets/d/abc123`" + ` o solo ` + "`abc123`" + `
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// saltarPasoConfig avanza al siguiente paso omitiendo el actual
func (b *Bot) saltarPasoConfig(chatID int64) {
	estado := b.getEstadoUsuario(chatID)

	switch estado {
	case EstadoEsperaRFC:
		b.pedirNombre(chatID)
	case EstadoEsperaNombre:
		b.pedirRegimen(chatID)
	case EstadoEsperaRegimen:
		b.pedirCP(chatID)
	case EstadoEsperaCP:
		b.pedirCorreo(chatID)
	case EstadoEsperaCorreo:
		b.pedirDrive(chatID)
	case EstadoEsperaDrive:
		b.pedirSheets(chatID)
	case EstadoEsperaSheets:
		b.finalizarConfiguracion(chatID)
	default:
		b.enviarMenuPrincipal(chatID)
	}
}

// finalizarConfiguracion guarda todos los datos y termina la configuración
func (b *Bot) finalizarConfiguracion(chatID int64) {
	datos := b.datosUsuario[chatID]

	if datos == nil {
		b.enviarMenuPrincipal(chatID)
		return
	}

	rfc := datos["rfc"]
	nombre := datos["nombre"]
	regimen := datos["regimen"]
	cp := datos["cp"]
	correo := datos["correo"]

	if rfc == "" {
		b.EnviarMensajeConBotones(chatID,
			"⚠️ El RFC es obligatorio para configurar tus datos fiscales.",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("⚙️ Ingresar RFC", "btn_config_rfc")},
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
		return
	}

	err := b.onboardingSvc.ConfigurarUsuarioEmisor(rfc, nombre, regimen, cp, correo)
	if err != nil {
		b.EnviarMensajeConBotones(chatID,
			fmt.Sprintf("❌ Error: %s", err.Error()),
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Intentar de nuevo", "btn_config")},
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
		return
	}

	b.limpiarDatosUsuario(chatID)

	texto := `
✅ *Configuración completada*

Tus datos fiscales han sido guardados:
• RFC: ` + rfc + `
• Nombre: ` + nombre + `
• Régimen: ` + regimen + `
• CP: ` + cp + `

Ahora puedes facturar tickets por este chat.
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("📷 Facturar ticket", "btn_facturar")},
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

	// Si el servicio detectó un comercio nuevo, entrar en flujo de configuración de comercio (HU-05, HU-06)
	comercioDetectado := b.facturacionSvc.ObtenerComercioDetectado()
	if comercioDetectado != nil {
		b.setEstadoUsuario(chatID, EstadoEsperaPortalComercio)
		b.setDatoUsuario(chatID, "comercio_nombre", comercioDetectado.Nombre)
		b.EnviarMensaje(chatID, "✅ Ticket recibido. Detectamos un comercio nuevo. Ahora configura su portal de facturación.")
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
	texto := strings.TrimSpace(msg.Text)

	log.Printf("Texto recibido de chat %d: %s", chatID, texto)

	// Si el usuario está en un estado de configuración, procesar el dato según el paso
	estado := b.getEstadoUsuario(chatID)

	switch estado {
	case EstadoEsperaRFC:
		b.procesarRFC(chatID, texto)
		return
	case EstadoEsperaNombre:
		b.procesarNombre(chatID, texto)
		return
	case EstadoEsperaRegimen:
		b.procesarRegimen(chatID, texto)
		return
	case EstadoEsperaCP:
		b.procesarCP(chatID, texto)
		return
	case EstadoEsperaCorreo:
		b.procesarCorreo(chatID, texto)
		return
	case EstadoEsperaDrive:
		b.procesarDrive(chatID, texto)
		return
	case EstadoEsperaSheets:
		b.procesarSheets(chatID, texto)
		return
	case EstadoEsperaPortalComercio:
		b.procesarPortalComercio(chatID, texto)
		return
	case EstadoEsperaCredencialesComercio:
		b.procesarCredencialesComercio(chatID, texto)
		return
	}

	// Detectar saludos, agradecimientos, despedidas y preguntas personales
	respuestaPersonal := b.generarRespuestaPersonal(texto)
	if respuestaPersonal != "" {
		// Si es un saludo o pregunta de ayuda, mostrar menú después de la respuesta personal
		if b.esPreguntaDeAyuda(texto) {
			b.EnviarMensaje(chatID, respuestaPersonal)
			b.enviarMenuPrincipal(chatID)
		} else {
			b.EnviarMensaje(chatID, respuestaPersonal)
		}
		return
	}

	// Intentar parsear como datos fiscales (formato legacy: RFC|Nombre|Régimen|CP|Correo)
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
			b.limpiarDatosUsuario(chatID)
			b.EnviarMensajeConBotones(chatID,
				"✅ Datos fiscales configurados correctamente.",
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

// esPreguntaDeAyuda detecta si el usuario pregunta qué puede hacer el bot
func (b *Bot) esPreguntaDeAyuda(texto string) bool {
	textoLower := strings.ToLower(texto)
	palabrasClave := []string{"ayuda", "ayudar", "que puedes", "qué puedes", "que haces", "qué haces", "funciones", "qué hacer", "que hacer", "menu", "menú", "opciones", "start", "iniciar", "hola", "buenos", "buenas", "saludo"}
	for _, palabra := range palabrasClave {
		if strings.Contains(textoLower, palabra) {
			return true
		}
	}
	return false
}

// generarRespuestaPersonal devuelve una respuesta natural y formal según el mensaje del usuario
func (b *Bot) generarRespuestaPersonal(texto string) string {
	textoLower := strings.ToLower(strings.TrimSpace(texto))

	// Saludos
	if strings.Contains(textoLower, "hola") || strings.Contains(textoLower, "buenos") || strings.Contains(textoLower, "buenas") || strings.Contains(textoLower, "saludo") {
		return "¡Hola! Es un gusto saludarle. Soy el Asistente de Facturación CFDI, diseñado para ayudarle a emitir sus facturas electrónicas de forma sencilla y autónoma a partir de sus tickets de compra."
	}

	// Agradecimientos
	if strings.Contains(textoLower, "gracias") || strings.Contains(textoLower, "thank") || strings.Contains(textoLower, "agradezco") {
		return "Le agradezco su amabilidad. Quedo a su disposición para cualquier otra gestión de facturación que requiera."
	}

	// Despedidas
	if strings.Contains(textoLower, "adios") || strings.Contains(textoLower, "adiós") || strings.Contains(textoLower, "hasta luego") || strings.Contains(textoLower, "nos vemos") || strings.Contains(textoLower, "chao") {
		return "Que tenga un excelente día. Quedo atento cuando necesite facturar nuevamente."
	}

	// Preguntas sobre qué hace el bot / ayuda
	if b.esPreguntaDeAyuda(texto) {
		return "Con gusto le explico. Soy un asistente especializado en facturación CFDI (México). Puedo ayudarle a:\n\n1. Configurar sus datos fiscales (RFC, nombre, régimen, código postal).\n2. Facturar tickets y facturas de forma autónoma navegando los portales de los comercios.\n3. Descargar y organizar sus XML y PDF en Google Drive.\n4. Registrar cada factura en Google Sheets.\n5. Enviar solicitudes de factura por correo electrónico cuando el comercio no tiene portal.\n6. Enviarle un reporte ejecutivo diario de sus facturas.\n\nSeleccione una opción del menú para comenzar."
	}

	// Preguntas sobre el nombre/identidad del bot
	if strings.Contains(textoLower, "quien eres") || strings.Contains(textoLower, "quién eres") || strings.Contains(textoLower, "como te llamas") || strings.Contains(textoLower, "cómo te llamas") || strings.Contains(textoLower, "que eres") || strings.Contains(textoLower, "qué eres") {
		return "Soy el Asistente de Facturación CFDI, un agente especializado en la emisión de facturas electrónicas mexicanas a partir de tickets de compra. Mi propósito es simplificar su proceso de facturación para que no tenga que navegar manualmente por los portales de cada comercio."
	}

	// Preguntas sobre precio/costo
	if strings.Contains(textoLower, "cuesta") || strings.Contains(textoLower, "precio") || strings.Contains(textoLower, "costo") || strings.Contains(textoLower, "gratis") || strings.Contains(textoLower, "pagar") {
		return "El sistema está diseñado para operar con costo mínimo, utilizando modelos de lenguaje locales para la mayoría de las tareas y reservando modelos de frontera solo cuando es estrictamente necesario. Quedo a su disposición para configurarlo según sus necesidades."
	}

	return ""
}

// procesarRFC guarda el RFC y pide el nombre
func (b *Bot) procesarRFC(chatID int64, texto string) {
	if !validarRFCMexicano(texto) {
		b.EnviarMensajeConBotones(chatID,
			"❌ RFC inválido. Debe tener 12 o 13 caracteres.\n\nEjemplo: `XEXX010101000`",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("⏭️ Saltar paso", "btn_config_saltar")},
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
		return
	}
	b.setDatoUsuario(chatID, "rfc", texto)
	b.pedirNombre(chatID)
}

// procesarNombre guarda el nombre y pide el régimen
func (b *Bot) procesarNombre(chatID int64, texto string) {
	if texto == "" {
		b.pedirRegimen(chatID)
		return
	}
	b.setDatoUsuario(chatID, "nombre", texto)
	b.pedirRegimen(chatID)
}

// procesarRegimen guarda el régimen y pide el CP
func (b *Bot) procesarRegimen(chatID int64, texto string) {
	if texto == "" {
		b.pedirCP(chatID)
		return
	}
	b.setDatoUsuario(chatID, "regimen", texto)
	b.pedirCP(chatID)
}

// procesarCP guarda el CP y pide el correo
func (b *Bot) procesarCP(chatID int64, texto string) {
	if texto == "" {
		b.pedirCorreo(chatID)
		return
	}
	b.setDatoUsuario(chatID, "cp", texto)
	b.pedirCorreo(chatID)
}

// procesarCorreo guarda el correo y pide Drive
func (b *Bot) procesarCorreo(chatID int64, texto string) {
	if texto == "" {
		b.pedirDrive(chatID)
		return
	}
	b.setDatoUsuario(chatID, "correo", texto)
	b.pedirDrive(chatID)
}

// procesarDrive guarda el ID de Drive y pide Sheets
func (b *Bot) procesarDrive(chatID int64, texto string) {
	if texto == "" {
		b.pedirSheets(chatID)
		return
	}
	b.setDatoUsuario(chatID, "drive", texto)
	b.pedirSheets(chatID)
}

// procesarSheets guarda el ID de Sheets y finaliza
func (b *Bot) procesarSheets(chatID int64, texto string) {
	if texto == "" {
		b.finalizarConfiguracion(chatID)
		return
	}
	b.setDatoUsuario(chatID, "sheets", texto)
	b.finalizarConfiguracion(chatID)
}

// procesarPortalComercio procesa la URL del portal de facturación del comercio nuevo (HU-06)
func (b *Bot) procesarPortalComercio(chatID int64, texto string) {
	if texto == "" {
		b.EnviarMensaje(chatID, "❌ Por favor proporciona una URL válida del portal de facturación.")
		return
	}
	b.setDatoUsuario(chatID, "portal", texto)
	b.setEstadoUsuario(chatID, EstadoEsperaCredencialesComercio)

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Sin credenciales (facturación anónima)", "btn_credenciales_saltar")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID,
		"🔗 Portal registrado: "+texto+"\n\n¿El portal requiere usuario y contraseña para facturar?",
		botones,
	)
}

// procesarCredencialesComercio procesa las credenciales del comercio nuevo (HU-06)
func (b *Bot) procesarCredencialesComercio(chatID int64, texto string) {
	if texto == "" {
		// Usuario saltó credenciales, continuar con datos vacíos
		b.finalizarComercioNuevo(chatID)
		return
	}

	// Formato esperado: usuario|contraseña|campos_formulario (opcional)
	partes := strings.Split(texto, "|")
	usuario := strings.TrimSpace(partes[0])
	contrasena := ""
	camposFormulario := ""
	if len(partes) >= 2 {
		contrasena = strings.TrimSpace(partes[1])
	}
	if len(partes) >= 3 {
		camposFormulario = strings.TrimSpace(partes[2])
	}

	portal := b.getDatoUsuario(chatID, "portal")
	nombreComercio := b.getDatoUsuario(chatID, "comercio_nombre")

	if portal == "" {
		b.EnviarMensaje(chatID, "❌ No se encontró el portal del comercio. Intenta de nuevo.")
		return
	}

	// Registrar comercio en el catálogo y continuar facturación (HU-05, HU-06)
	err := b.facturacionSvc.ContinuarFacturacionComercioNuevo(
		chatID,
		nombreComercio,
		portal,
		usuario != "", // requiere credenciales si hay usuario
		usuario,
		contrasena,
		camposFormulario,
	)
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error configurando comercio: %v", err))
		b.limpiarDatosUsuario(chatID)
		b.enviarMenuPrincipal(chatID)
		return
	}

	b.limpiarDatosUsuario(chatID)
	b.EnviarMensaje(chatID, "✅ Comercio configurado correctamente. La facturación continuará automáticamente.")
}

// finalizarComercioNuevo finaliza la configuración de comercio nuevo sin credenciales
func (b *Bot) finalizarComercioNuevo(chatID int64) {
	portal := b.getDatoUsuario(chatID, "portal")
	nombreComercio := b.getDatoUsuario(chatID, "comercio_nombre")

	if portal == "" || nombreComercio == "" {
		b.EnviarMensaje(chatID, "❌ Faltan datos del comercio. Intenta de nuevo.")
		b.limpiarDatosUsuario(chatID)
		b.enviarMenuPrincipal(chatID)
		return
	}

	err := b.facturacionSvc.ContinuarFacturacionComercioNuevo(
		chatID,
		nombreComercio,
		portal,
		false, // no requiere credenciales
		"",
		"",
		"",
	)
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error configurando comercio: %v", err))
		b.limpiarDatosUsuario(chatID)
		b.enviarMenuPrincipal(chatID)
		return
	}

	b.limpiarDatosUsuario(chatID)
	b.EnviarMensaje(chatID, "✅ Comercio configurado (sin credenciales). La facturación continuará automáticamente.")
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

// ObtenerChatID retorna el chat ID registrado
func (b *Bot) ObtenerChatID() int64 {
	return b.chatID
}

// getEstadoUsuario retorna el estado actual de configuración del usuario
func (b *Bot) getEstadoUsuario(chatID int64) EstadoUsuario {
	if estado, ok := b.estadosUsuarios[chatID]; ok {
		return estado
	}
	return EstadoInicial
}

// setEstadoUsuario establece el estado de configuración del usuario
func (b *Bot) setEstadoUsuario(chatID int64, estado EstadoUsuario) {
	b.estadosUsuarios[chatID] = estado
}

// getDatoUsuario retorna un dato temporal del usuario
func (b *Bot) getDatoUsuario(chatID int64, clave string) string {
	if datos, ok := b.datosUsuario[chatID]; ok {
		return datos[clave]
	}
	return ""
}

// setDatoUsuario guarda un dato temporal del usuario
func (b *Bot) setDatoUsuario(chatID int64, clave, valor string) {
	if b.datosUsuario[chatID] == nil {
		b.datosUsuario[chatID] = make(map[string]string)
	}
	b.datosUsuario[chatID][clave] = valor
}

// limpiarDatosUsuario limpia los datos temporales del usuario
func (b *Bot) limpiarDatosUsuario(chatID int64) {
	delete(b.datosUsuario, chatID)
	b.estadosUsuarios[chatID] = EstadoInicial
}
