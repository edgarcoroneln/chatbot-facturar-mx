package telegram

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
	"asistente-facturacion/internal/core/services"
)

// EstadoUsuario representa en qué paso está el usuario en la configuración
type EstadoUsuario string

const (
	EstadoInicial                    EstadoUsuario = "inicial"
	EstadoEsperaRFC                  EstadoUsuario = "espera_rfc"
	EstadoEsperaNombre               EstadoUsuario = "espera_nombre"
	EstadoEsperaRegimen              EstadoUsuario = "espera_regimen"
	EstadoEsperaCP                   EstadoUsuario = "espera_cp"
	EstadoEsperaCorreo               EstadoUsuario = "espera_correo"
	EstadoEsperaDrive                EstadoUsuario = "espera_drive"
	EstadoEsperaSheets               EstadoUsuario = "espera_sheets"
	EstadoEsperaPortalComercio       EstadoUsuario = "espera_portal_comercio"
	EstadoEsperaCredencialesComercio EstadoUsuario = "espera_credenciales_comercio"
	EstadoEsperaCaptcha              EstadoUsuario = "espera_captcha"
	EstadoEsperaAgregarRFC           EstadoUsuario = "espera_agregar_rfc"
	EstadoEsperaSeleccionRFC         EstadoUsuario = "espera_seleccion_rfc"
	EstadoCorrigeTicket              EstadoUsuario = "corrige_ticket"
)

// Bot implementa el bot de Telegram con polling y botones inline (multiusuario)
type Bot struct {
	api                   *tgbotapi.BotAPI
	token                 string
	mode                  string
	factory               ServiceFactory                                     // fábrica de servicios por tenant
	chatID                int64                                              // chat ID del usuario propietario (legacy)
	estadosUsuarios       map[int64]EstadoUsuario                            // estado de configuración por usuario
	datosUsuario          map[int64]map[string]string                        // datos temporales del usuario en configuración
	comercioPendiente     map[int64]string                                   // comercio pendiente de configurar por usuario
	chatIDsAutorizados    map[int64]bool                                     // lista blanca de chat_ids autorizados (V-03)
	rateLimiter           *RateLimiter                                       // rate limiting por usuario (V-04)
	seguridadMu           sync.Mutex                                         // protege chatIDsAutorizados
	captchaPendiente      map[int64]*captchaPendienteData                    // comercio y factura pendientes de resolver CAPTCHA (HU-26)
	rfcSeleccionPendiente map[int64]*rfcSeleccionPendienteData               // factura pendiente de seleccion RFC (HU-38)
	sendFn                func(tgbotapi.Chattable) (tgbotapi.Message, error) // solo pruebas: reemplaza a api.Send
	ticketPendiente       map[int64]*services.DatosTicket                    // ticket leído, esperando que el usuario lo confirme
}

// captchaPendienteData almacena los datos necesarios para retomar la facturación tras resolver el CAPTCHA
type captchaPendienteData struct {
	comercio *domain.Comercio
	factura  *domain.Factura
	chatID   int64
}

// rfcSeleccionPendienteData almacena la factura pendiente de seleccionar un RFC emisor (HU-38)
type rfcSeleccionPendienteData struct {
	factura *domain.Factura
	chatID  int64
}

// RateLimiter implementa control de tasa de mensajes por usuario (V-04)
type RateLimiter struct {
	mu       sync.Mutex
	mensajes map[int64][]time.Time // timestamps de mensajes por chat_id
	limite   int                   // máximo de mensajes por ventana
	ventana  time.Duration         // ventana de tiempo
}

// NewRateLimiter crea un rate limiter
func NewRateLimiter(limite int, ventana time.Duration) *RateLimiter {
	return &RateLimiter{
		mensajes: make(map[int64][]time.Time),
		limite:   limite,
		ventana:  ventana,
	}
}

// Permitir verifica si un mensaje está permitido según el rate limit
func (r *RateLimiter) Permitir(chatID int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	corte := now.Add(-r.ventana)

	// Filtrar mensajes dentro de la ventana
	var validos []time.Time
	for _, t := range r.mensajes[chatID] {
		if t.After(corte) {
			validos = append(validos, t)
		}
	}

	if len(validos) >= r.limite {
		return false // excedió el límite
	}

	r.mensajes[chatID] = append(validos, now)
	return true
}

// ServiceFactory se define en cmd/internal/main.go (interfaz para evitar import circular)
type ServiceFactory interface {
	GetOrCreateTenantServicesByChatID(chatID int64) (facturacionSvc *services.FacturacionService, onboardingSvc *services.OnboardingService, tenantID int64, err error)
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
		api:                   api,
		token:                 token,
		mode:                  mode,
		estadosUsuarios:       make(map[int64]EstadoUsuario),
		datosUsuario:          make(map[int64]map[string]string),
		comercioPendiente:     make(map[int64]string),
		chatIDsAutorizados:    make(map[int64]bool),
		rateLimiter:           NewRateLimiter(30, time.Minute), // 30 mensajes por minuto por usuario
		captchaPendiente:      make(map[int64]*captchaPendienteData),
		rfcSeleccionPendiente: make(map[int64]*rfcSeleccionPendienteData),
	}, nil
}

// SetFactory conecta la fábrica de servicios al bot (multiusuario)
func (b *Bot) SetFactory(factory ServiceFactory) {
	b.factory = factory
	log.Println("Fábrica de servicios conectada al bot de Telegram")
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

		chatID := update.Message.Chat.ID
		comando := ""
		if update.Message.IsCommand() {
			comando = update.Message.Command()
		}

		// /start y /config siempre funcionan, sin importar autorización ni tenant
		if comando == "start" {
			if !b.estaAutorizado(chatID) {
				b.registrarChatIDAutorizado(chatID)
			}
			_, onboardingSvc, _, err := b.getServiciosParaChat(chatID)
			if err != nil {
				log.Printf("No se pudo obtener la cuenta del chat %d: %v", chatID, err)
				b.enviarMenuPrincipal(chatID)
				continue
			}
			b.cmdStart(chatID, onboardingSvc)
			continue
		}
		if comando == "config" {
			if !b.estaAutorizado(chatID) {
				b.EnviarMensaje(chatID, "⚠️ Primero envía /start para registrar tu cuenta, luego usa /config.")
				continue
			}
			// Verificar rate limiting
			if !b.rateLimiter.Permitir(chatID) {
				b.EnviarMensaje(chatID, "⚠️ Has excedido el límite de mensajes. Intenta de nuevo en un minuto.")
				continue
			}
			// Para /config solo necesitamos onboardingSvc
			_, onboardingSvc, _, err := b.getServiciosParaChat(chatID)
			if err != nil {
				b.EnviarMensaje(chatID, "⚠️ No se pudo obtener tu cuenta. Envía /start primero.")
				continue
			}
			b.btnMisDatos(chatID, onboardingSvc)
			continue
		}

		// Para cualquier otra cosa, requerir autorización y tenant
		if !b.estaAutorizado(chatID) {
			b.enviarBienvenida(chatID)
			continue
		}

		// Verificación de seguridad: rate limiting por usuario (V-04)
		if !b.rateLimiter.Permitir(chatID) {
			b.EnviarMensaje(chatID, "⚠️ Has excedido el límite de mensajes. Intenta de nuevo en un minuto.")
			continue
		}

		// Registrar el chat ID del primer usuario que interactúe (legacy)
		if b.chatID == 0 {
			b.chatID = chatID
			log.Printf("Chat ID registrado: %d", b.chatID)
		}

		// Obtener servicios del tenant asociado a este chat_id
		facturacionSvc, onboardingSvc, tenantID, err := b.getServiciosParaChat(chatID)
		if err != nil {
			b.EnviarMensaje(chatID, "⚠️ Primero configura tu cuenta con /start y completa el onboarding con /config.")
			continue
		}

		// Manejar comandos
		if update.Message.IsCommand() {
			b.manejarComando(update.Message, facturacionSvc, onboardingSvc, tenantID)
			continue
		}

		// Manejar fotos (tickets)
		if update.Message.Photo != nil {
			b.manejarFoto(update.Message, facturacionSvc, onboardingSvc, tenantID)
			continue
		}

		// Manejar documentos (PDFs)
		if update.Message.Document != nil {
			b.manejarDocumento(update.Message, facturacionSvc, onboardingSvc, tenantID)
			continue
		}

		// Manejar texto (respuestas a solicitudes del agente)
		if update.Message.Text != "" {
			b.manejarTexto(update.Message, facturacionSvc, onboardingSvc, tenantID)
			continue
		}
	}

	return nil
}

// getServiciosParaChat busca el tenant_id asociado al chat_id y retorna los servicios de ese tenant
func (b *Bot) getServiciosParaChat(chatID int64) (*services.FacturacionService, *services.OnboardingService, int64, error) {
	if b.factory == nil {
		return nil, nil, 0, errors.New("fábrica de servicios no inicializada")
	}
	return b.factory.GetOrCreateTenantServicesByChatID(chatID)
}

// IniciarWebhook inicia el bot en modo webhook (producción en VPS)
func (b *Bot) IniciarWebhook(url string) error {
	log.Printf("Modo webhook no implementado aún. URL: %s", url)
	return fmt.Errorf("webhook no implementado, usar polling")
}

// reComandoConGuion encuentra comandos como /mis_datos o /aceptar_privacidad. En Markdown de
// Telegram el "_" abre una cursiva: sin escaparlo, Telegram rechaza el mensaje completo.
var reComandoConGuion = regexp.MustCompile(`/[A-Za-z0-9]+(?:_[A-Za-z0-9]+)+`)

// protegerMarkdown escapa los "_" de los comandos para que el mensaje sea Markdown válido.
func protegerMarkdown(texto string) string {
	return reComandoConGuion.ReplaceAllStringFunc(texto, func(c string) string {
		return strings.ReplaceAll(c, "_", `\_`)
	})
}

// reCredencial reconoce mensajes como "Password: xxx", "contraseña es xxx" o "pwd=xxx".
var reCredencial = regexp.MustCompile(`(?i)\b(password|passwd|contrase(ñ|n)a|pwd|pass|clave de acceso)\s*(:|=|es\b)\s*\S+`)

// pareceCredencial dice si el texto trae una contraseña escrita.
func pareceCredencial(texto string) bool { return reCredencial.MatchString(texto) }

// borrarMensaje quita un mensaje del chat (p. ej. el que trae una contraseña).
func (b *Bot) borrarMensaje(chatID int64, messageID int) {
	if b.sendFn != nil {
		b.sendFn(tgbotapi.NewDeleteMessage(chatID, messageID))
		return
	}
	if b.api == nil {
		return
	}
	if _, err := b.api.Request(tgbotapi.NewDeleteMessage(chatID, messageID)); err != nil {
		log.Printf("No pude borrar el mensaje %d del chat %d: %v", messageID, chatID, err)
		b.EnviarMensaje(chatID, "⚠️ No pude borrar tu mensaje con la contraseña; bórralo tú del chat, por favor.")
	}
}

// send envía a Telegram (o a sendFn en pruebas).
func (b *Bot) send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	if b.sendFn != nil {
		return b.sendFn(c)
	}
	return b.api.Send(c)
}

// enviarTexto manda un mensaje en Markdown. Si Telegram rechaza el formato (p. ej. un nombre
// con "_" o "*"), lo registra y lo reenvía como texto plano para que el usuario no se quede sin
// respuesta.
func (b *Bot) enviarTexto(msg tgbotapi.MessageConfig) error {
	msg.Text = protegerMarkdown(msg.Text)
	msg.ParseMode = "Markdown"
	_, err := b.send(msg)
	if err == nil {
		return nil
	}
	log.Printf("Telegram rechazó un mensaje para chat %d: %v", msg.ChatID, err)
	if !strings.Contains(strings.ToLower(err.Error()), "parse") {
		return err
	}
	msg.ParseMode = ""
	msg.Text = strings.ReplaceAll(msg.Text, `\_`, "_")
	if _, err2 := b.send(msg); err2 != nil {
		log.Printf("Tampoco se pudo enviar como texto plano a chat %d: %v", msg.ChatID, err2)
		return err2
	}
	return nil
}

// EnviarMensaje envía un texto por Telegram
func (b *Bot) EnviarMensaje(chatID int64, texto string) error {
	return b.enviarTexto(tgbotapi.NewMessage(chatID, texto))
}

// EnviarMensajeConBotones envía un texto con botones inline
// EnviarOpciones manda un mensaje con un botón por opción (ports.TelegramConOpciones).
func (b *Bot) EnviarOpciones(chatID int64, texto string, opciones []ports.Opcion) error {
	var filas [][]tgbotapi.InlineKeyboardButton
	for _, o := range opciones {
		filas = append(filas, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(o.Texto, o.Dato)))
	}
	// texto plano: estos mensajes traen nombres de campos del portal ("*Folio", "rstation_Input")
	// que romperían el Markdown
	msg := tgbotapi.NewMessage(chatID, texto)
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(filas...)
	_, err := b.send(msg)
	return err
}

func (b *Bot) EnviarMensajeConBotones(chatID int64, texto string, botones [][]tgbotapi.InlineKeyboardButton) error {
	msg := tgbotapi.NewMessage(chatID, texto)
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(botones...)
	return b.enviarTexto(msg)
}

// EnviarDocumento envía un archivo por Telegram
func (b *Bot) EnviarDocumento(chatID int64, contenido []byte, nombreArchivo string) error {
	fileBytes := tgbotapi.FileBytes{
		Name:  nombreArchivo,
		Bytes: contenido,
	}
	msg := tgbotapi.NewDocument(chatID, fileBytes)
	_, err := b.send(msg)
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
	if b.api == nil { // pruebas
		return nil
	}
	callback := tgbotapi.NewCallback(callbackID, texto)
	_, err := b.api.Request(callback)
	return err
}

// manejarCallback procesa las pulsaciones de botones inline (multiusuario)
func (b *Bot) manejarCallback(query *tgbotapi.CallbackQuery) {
	chatID := query.Message.Chat.ID
	data := query.Data

	// Responder al callback para quitar el reloj de carga
	b.responderCallback(query.ID, "")

	// Obtener servicios del tenant asociado a este chat_id
	facturacionSvc, onboardingSvc, tenantID, err := b.getServiciosParaChat(chatID)
	if err != nil {
		// Si no hay servicios, permitir solo menú principal, config y iniciar cuenta (bienvenida)
		if data == "menu_principal" {
			b.enviarMenuPrincipal(chatID)
		} else if data == "btn_config" {
			// No se puede iniciar config sin onboardingSvc, mostrar error
			b.EnviarMensaje(chatID, "⚠️ Primero configura tu cuenta con /start.")
		} else if data == "btn_iniciar" {
			// Botón de bienvenida: arranca el flujo de /start (registro + onboarding)
			b.registrarChatIDAutorizado(chatID)
			_, onboardingSvc, _, err2 := b.getServiciosParaChat(chatID)
			if err2 != nil {
				b.enviarMenuPrincipal(chatID)
				return
			}
			b.cmdStart(chatID, onboardingSvc)
		}
		return
	}

	// HU-51: cuentas de /mis_portales: "btn_cuenta_act_2", "btn_cuenta_del_2"
	if strings.HasPrefix(data, "btn_cuenta_act_") || strings.HasPrefix(data, "btn_cuenta_del_") {
		n, _ := strconv.Atoi(data[len("btn_cuenta_act_"):])
		if strings.HasPrefix(data, "btn_cuenta_act_") {
			facturacionSvc.ActualizarCuentaListada(chatID, n)
		} else {
			facturacionSvc.BorrarCuentaListada(chatID, n)
		}
		return
	}

	// Dato del ticket a corregir: "btn_ticket_campo_total"
	if strings.HasPrefix(data, "btn_ticket_campo_") {
		b.pedirCorreccionTicket(chatID, strings.TrimPrefix(data, "btn_ticket_campo_"))
		return
	}

	// Régimen elegido con botón en la captura manual: "btn_regimen_626"
	if strings.HasPrefix(data, "btn_regimen_") {
		if b.getEstadoUsuario(chatID) != EstadoEsperaRegimen {
			b.continuarConfiguracion(chatID, onboardingSvc, false)
			return
		}
		b.procesarRegimen(chatID, strings.TrimPrefix(data, "btn_regimen_"), onboardingSvc, tenantID, chatID)
		return
	}

	switch data {
	case "menu_principal":
		b.limpiarDatosUsuario(chatID) // salir de cualquier paso a medias
		b.enviarMenuPrincipal(chatID)
	case "btn_config":
		b.btnMisDatos(chatID, onboardingSvc)
	case "btn_cfg_manual":
		b.iniciarConfiguracion(chatID, onboardingSvc, tenantID, chatID)
	case "btn_cfg_continuar":
		b.btnContinuarConfig(chatID, onboardingSvc)
	case "btn_cfg_omitir_correo":
		b.limpiarDatosUsuario(chatID)
		b.continuarConfiguracion(chatID, onboardingSvc, false)
	case "btn_rechazar_privacidad":
		b.btnRechazarPrivacidad(chatID)
	case "btn_config_rfc":
		b.pedirRFC(chatID, onboardingSvc, tenantID, chatID)
	case "btn_config_nombre":
		b.pedirNombre(chatID, onboardingSvc, tenantID, chatID)
	case "btn_config_regimen":
		b.pedirRegimen(chatID, onboardingSvc, tenantID, chatID)
	case "btn_config_cp":
		b.pedirCP(chatID, onboardingSvc, tenantID, chatID)
	case "btn_config_correo":
		b.pedirCorreo(chatID, onboardingSvc, tenantID, chatID)
	case "btn_config_drive":
		b.btnConfigurarDrive(chatID, onboardingSvc, tenantID)
	case "btn_config_sheets":
		b.btnConfigurarSheets(chatID, onboardingSvc, tenantID)
	case "btn_config_saltar": // botón de mensajes anteriores al asistente nuevo
		b.continuarConfiguracion(chatID, onboardingSvc, false)
	case "btn_estado":
		b.cmdEstado(chatID, facturacionSvc)
	case "btn_comercios":
		b.cmdComercios(chatID, facturacionSvc)
	case "btn_ayuda":
		b.cmdAyuda(chatID)
	case "btn_mis_rfcs":
		b.cmdMisRFCs(chatID, facturacionSvc, onboardingSvc, tenantID)
	case "btn_facturar":
		b.btnFacturar(chatID, onboardingSvc)
	case "btn_drive":
		b.btnConfigurarDrive(chatID, onboardingSvc, tenantID)
	case "btn_sheets":
		b.btnConfigurarSheets(chatID, onboardingSvc, tenantID)
	case "btn_ticket_confirmar":
		b.confirmarTicket(chatID, facturacionSvc)
	case "btn_ticket_corregir":
		b.elegirCampoTicket(chatID)
	case "btn_ticket_ver":
		b.mostrarTicketLeido(chatID)
	case "btn_ticket_cancelar":
		b.limpiarDatosUsuario(chatID)
		delete(b.ticketPendiente, chatID)
		b.EnviarMensaje(chatID, "Listo, descarté ese ticket. Cuando quieras, mándame otro.")
	case "btn_portal_ticket":
		if portal := b.getDatoUsuario(chatID, "portal_sugerido"); portal != "" && b.getEstadoUsuario(chatID) == EstadoEsperaPortalComercio {
			b.procesarPortalComercio(chatID, portal, facturacionSvc, tenantID)
		} else {
			b.enviarMenuPrincipal(chatID)
		}
	case "btn_cuenta_capturar":
		facturacionSvc.IniciarCapturaCuenta(chatID)
	case "btn_receta_ensenar":
		go facturacionSvc.EnsenarPortal(chatID)
	case "btn_receta_ia":
		facturacionSvc.ExplorarConIA(chatID)
	case "btn_receta_manual":
		facturacionSvc.FacturaManual(chatID)
	case "btn_receta_aprobar":
		facturacionSvc.AprobarReceta(chatID, true)
	case "btn_receta_descartar":
		facturacionSvc.AprobarReceta(chatID, false)
	case "btn_credenciales_saltar":
		b.finalizarComercioNuevo(chatID, facturacionSvc, tenantID)
	case "btn_aceptar_privacidad":
		b.btnAceptarPrivacidad(chatID, onboardingSvc, chatID)
	case "btn_confirmar_borrar":
		b.btnConfirmarBorrar(chatID, onboardingSvc, tenantID, facturacionSvc)
	default:
		b.EnviarMensaje(chatID, "❓ Opción no reconocida. Usa el menú principal.")
	}
}

// enviarMenuPrincipal muestra el menú principal con botones grandes y claros (una opción por fila para evitar truncamiento)
func (b *Bot) enviarMenuPrincipal(chatID int64) {
	texto := `
🤖 *Asistente de Facturación CFDI*

Selecciona una opción:
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{
			tgbotapi.NewInlineKeyboardButtonData("⚙️ 1. Mis datos fiscales", "btn_config"),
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
			tgbotapi.NewInlineKeyboardButtonData("🆔 5. Mis RFCs (multi-RFC)", "btn_mis_rfcs"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("☁️ 6. Configurar Google Drive", "btn_drive"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("📋 7. Configurar Google Sheets", "btn_sheets"),
		},
		{
			tgbotapi.NewInlineKeyboardButtonData("❓ 8. Ayuda", "btn_ayuda"),
		},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// enviarBienvenida da la bienvenida a un usuario nuevo y le invita a iniciar su cuenta
// con /start (o con el botón "Iniciar cuenta") en lugar de exigir el comando a mano.
func (b *Bot) enviarBienvenida(chatID int64) {
	texto := `
👋 ¡Hola! Soy tu *Asistente de Facturación CFDI*.

Puedo ayudarte a:
• Leer tickets y facturarlos automáticamente
• Descargar XML y PDF de portales de comercios
• Guardar todo en Google Drive y registrarlo en Google Sheets
• Gestionar múltiples RFC

Para comenzar, escribe */start* o presiona el botón de abajo:
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{
			tgbotapi.NewInlineKeyboardButtonData("🚀 Iniciar cuenta", "btn_iniciar"),
		},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}
func (b *Bot) btnConfigurarDrive(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64) {
	if onboardingSvc == nil {
		b.EnviarMensaje(chatID, "⚠️ Servicio no disponible")
		return
	}
	usuario, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil || !usuario.Configurado {
		b.EnviarMensaje(chatID, "⚠️ Primero configura tus datos fiscales.")
		return
	}
	b.EnviarMensaje(chatID, "☁️ Envía el ID o URL de la carpeta de Google Drive donde guardar las facturas.")
	b.setEstadoUsuario(chatID, EstadoEsperaDrive)
	b.setDatoUsuario(chatID, "tenant_id_drive", fmt.Sprintf("%d", tenantID))
}

// btnConfigurarSheets solicita configurar Google Sheets (multiusuario)
func (b *Bot) btnConfigurarSheets(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64) {
	if onboardingSvc == nil {
		b.EnviarMensaje(chatID, "⚠️ Servicio no disponible")
		return
	}
	usuario, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil || !usuario.Configurado {
		b.EnviarMensaje(chatID, "⚠️ Primero configura tus datos fiscales.")
		return
	}
	b.EnviarMensaje(chatID, "📋 Envía el ID o URL de la hoja de Google Sheets para registrar las facturas.")
	b.setEstadoUsuario(chatID, EstadoEsperaSheets)
	b.setDatoUsuario(chatID, "tenant_id_sheets", fmt.Sprintf("%d", tenantID))
}

// manejarComando procesa los comandos de Telegram (multiusuario)
func (b *Bot) manejarComando(msg *tgbotapi.Message, facturacionSvc *services.FacturacionService, onboardingSvc *services.OnboardingService, tenantID int64) {
	chatID := msg.Chat.ID
	comando := msg.Command()

	switch comando {
	case "start":
		b.cmdStart(chatID, onboardingSvc)
	case "config":
		b.btnMisDatos(chatID, onboardingSvc)
	case "aceptar_privacidad":
		b.btnAceptarPrivacidad(chatID, onboardingSvc, chatID)
	case "estado":
		b.cmdEstado(chatID, facturacionSvc)
	case "comercios":
		b.cmdComercios(chatID, facturacionSvc)
	case "mis_portales":
		facturacionSvc.MisPortales(chatID)
	case "ayuda":
		b.cmdAyuda(chatID)
	case "privacidad":
		b.cmdPrivacidad(chatID, onboardingSvc)
	case "mis_datos":
		b.cmdMisDatos(chatID, onboardingSvc)
	case "borrar_cuenta":
		b.cmdBorrarCuenta(chatID, onboardingSvc, tenantID)
	case "plan":
		b.cmdPlan(chatID, onboardingSvc, tenantID)
	case "agregar_rfc":
		b.cmdAgregarRFC(chatID, onboardingSvc, tenantID)
	case "rfc_principal":
		b.cmdRFCPrincipal(chatID, onboardingSvc, facturacionSvc, textoComando(msg))
	case "eliminar_rfc":
		b.cmdEliminarRFC(chatID, onboardingSvc, textoComando(msg))
	case "casos_manuales":
		b.cmdCasosManuales(chatID, facturacionSvc)
	case "consola_operador":
		b.cmdConsolaOperador(chatID, facturacionSvc)
	case "canario_diario":
		b.cmdCanarioDiario(chatID, facturacionSvc, textoComando(msg))
	case "metricas_exito":
		b.cmdMetricasExito(chatID, facturacionSvc, textoComando(msg))
	default:
		b.EnviarMensajeConBotones(chatID,
			"❓ Comando no reconocido. Usa los botones del menú o /start.",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
			},
		)
	}
}

// cmdStart: si la cuenta no está configurada arranca (o retoma) el asistente; si ya lo está,
// muestra el menú principal.
func (b *Bot) cmdStart(chatID int64, onboardingSvc *services.OnboardingService) {
	b.limpiarDatosUsuario(chatID)
	paso := pasoPendiente(onboardingSvc)
	if paso == pasoListo {
		b.enviarMenuPrincipal(chatID)
		return
	}
	b.continuarConfiguracion(chatID, onboardingSvc, paso == pasoDatosFiscales)
}

// cmdEstado muestra el estado de las facturas (multiusuario)
func (b *Bot) cmdEstado(chatID int64, facturacionSvc *services.FacturacionService) {
	if facturacionSvc == nil {
		b.EnviarMensaje(chatID, "⚠️ Servicio de facturación no disponible")
		return
	}

	pendientes, _ := facturacionSvc.ListarFacturasPorEstado(domain.EstadoPendiente)
	completadas, _ := facturacionSvc.ListarFacturasPorEstado(domain.EstadoCompletada)
	fallidas, _ := facturacionSvc.ListarFacturasPorEstado(domain.EstadoFallida)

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

// cmdComercios muestra el catálogo de comercios (multiusuario)
func (b *Bot) cmdComercios(chatID int64, facturacionSvc *services.FacturacionService) {
	comercios, err := facturacionSvc.ListarComercios()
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
		texto += fmt.Sprintf("• %s\n  Portal: %s\n  Requiere credenciales: %s\n  Plazo: %d días\n\n", c.Nombre, c.PortalURL, credenciales, c.PlazoFacturacionDias)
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
• 🔑 Cuentas de portales: /mis_portales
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

// cmdMisDatos muestra los datos del usuario (HU-22)
func (b *Bot) cmdMisDatos(chatID int64, onboardingSvc *services.OnboardingService) {
	usuario, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil {
		b.EnviarMensaje(chatID, "⚠️ No se pudieron obtener tus datos.")
		return
	}

	texto := fmt.Sprintf(`
📋 *Tus datos registrados*

• RFC: %s
• Nombre: %s
• Régimen fiscal: %s
• Código postal: %s
• Correo: %s
• Plan: %s
• Cuota restante: %d
• Consentimiento privacidad: %v
• Configurado: %v
`,
		usuario.RFC, usuario.Nombre, usuario.RegimenFiscal, usuario.CodigoPostal, usuario.Correo,
		usuario.Plan, usuario.CuotaRestante, usuario.ConsentimientoPrivacidad, usuario.Configurado,
	)

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdBorrarCuenta elimina los datos del usuario (derecho al olvido, HU-22)
func (b *Bot) cmdBorrarCuenta(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64) {
	texto := `
⚠️ *Borrar cuenta*

Esto eliminará permanentemente:
• Tus datos fiscales (RFC, nombre, régimen, CP, correo)
• Tu configuración de Google Drive y Sheets
• Tu historial de facturas y comercios

Esta acción no se puede deshacer.

¿Estás seguro de continuar?
`

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("✅ Sí, borrar mi cuenta", "btn_confirmar_borrar")},
		{tgbotapi.NewInlineKeyboardButtonData("❌ No, conservar mis datos", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdPlan muestra el plan actual y opciones de cambio (HU-24)
func (b *Bot) cmdPlan(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64) {
	usuario, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil {
		b.EnviarMensaje(chatID, "⚠️ No se pudo obtener tu plan actual.")
		return
	}

	texto := fmt.Sprintf(`
💳 *Tu plan actual*

• Plan: %s
• Cuota restante: %d facturas este mes

*Planes disponibles:*

🆓 Gratis: 3 facturas/mes
💰 Prepago: paquete de facturas sin vencimiento
💼 Profesional: $119/mes - 40 facturas
🏢 Negocio: $299/mes - 120 facturas
🏛️ Despacho: $899/mes - 400 facturas

Para contratar un plan, contacta al administrador.
`,
		usuario.Plan, usuario.CuotaRestante,
	)

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdMisRFCs muestra los RFCs registrados por el usuario (HU-38)
func (b *Bot) cmdMisRFCs(chatID int64, facturacionSvc *services.FacturacionService, onboardingSvc *services.OnboardingService, tenantID int64) {
	usuario, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil {
		b.EnviarMensaje(chatID, "⚠️ No se pudo obtener tu información fiscal.")
		return
	}

	texto := fmt.Sprintf(`
🆔 *Tus RFCs registrados*

• RFC principal: %s
• Nombre: %s

*Puedes registrar múltiples RFC (negocio, personal, familia, etc.) y marcar uno como favorito/principal.*
*El sistema usará automáticamente tu RFC principal al facturar, salvo que elijas otro.*

*Próximamente:* agregar, editar y eliminar RFCs desde este menú.
`,
		usuario.RFC, usuario.Nombre,
	)

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}

	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdCasosManuales lista los casos manuales del operador (HU-33)
func (b *Bot) cmdCasosManuales(chatID int64, facturacionSvc *services.FacturacionService) {
	casos, err := facturacionSvc.ListarCasosManuales(domain.EstadoCasoAbierto)
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error obteniendo casos manuales: %s", err.Error()))
		return
	}

	if len(casos) == 0 {
		b.EnviarMensaje(chatID, "📋 No hay casos manuales abiertos.")
		b.enviarMenuPrincipal(chatID)
		return
	}

	texto := "📋 *Casos Manuales Abiertos*\n\n"
	for _, c := range casos {
		vencido := ""
		if c.Estado == domain.EstadoCasoAbierto && time.Now().After(c.FechaVencimiento) {
			vencido = " ⚠️ VENCIDO"
		}
		texto += fmt.Sprintf("• #%d - %s - $%.2f - %s%s\n", c.ID, c.Comercio, c.Monto, c.TipoCaso, vencido)
	}
	texto += "\nUsa /consola_operador para ver detalles y resolver casos."

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}
	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdConsolaOperador muestra la consola del operador con casos abiertos y vencidos (HU-33)
func (b *Bot) cmdConsolaOperador(chatID int64, facturacionSvc *services.FacturacionService) {
	casosAbiertos, err := facturacionSvc.ListarCasosManuales(domain.EstadoCasoAbierto)
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error obteniendo casos: %s", err.Error()))
		return
	}
	casosVencidos, err := facturacionSvc.ListarCasosVencidos()
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error obteniendo casos vencidos: %s", err.Error()))
		return
	}
	countAbiertos, err := facturacionSvc.ContarCasosAbiertos()
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error contando casos: %s", err.Error()))
		return
	}

	texto := fmt.Sprintf("👨‍💼 *Consola del Operador*\n\n")
	texto += fmt.Sprintf("• Casos abiertos: %d\n", countAbiertos)
	texto += fmt.Sprintf("• Casos vencidos (SLA > 24h): %d\n\n", len(casosVencidos))

	if len(casosAbiertos) > 0 {
		texto += "*Casos abiertos:*\n"
		for _, c := range casosAbiertos {
			vencido := ""
			if time.Now().After(c.FechaVencimiento) {
				vencido = " ⚠️ VENCIDO"
			}
			texto += fmt.Sprintf("• #%d - %s - RFC: %s - $%.2f - %s - %s%s\n",
				c.ID, c.Comercio, c.RFCEmisor, c.Monto, c.TipoCaso, c.Descripcion[:min(30, len(c.Descripcion))], vencido)
		}
	}

	if len(casosVencidos) > 0 {
		texto += "\n*⚠️ Casos vencidos (requieren atención urgente):*\n"
		for _, c := range casosVencidos {
			texto += fmt.Sprintf("• #%d - %s - RFC: %s - $%.2f - %s\n",
				c.ID, c.Comercio, c.RFCEmisor, c.Monto, c.TipoCaso)
		}
	}

	if len(casosAbiertos) == 0 && len(casosVencidos) == 0 {
		texto += "✅ No hay casos pendientes."
	}

	texto += "\n\nUsa /casos_manuales para ver la lista completa."

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}
	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdCanarioDiario ejecuta un canario de navegación contra un portal (HU-34)
// Uso: /canario_diario <nombre_comercio>
func (b *Bot) cmdCanarioDiario(chatID int64, facturacionSvc *services.FacturacionService, comercio string) {
	if comercio == "" {
		b.EnviarMensaje(chatID, "⚠️ Uso: /canario_diario <nombre_comercio>\nEjemplo: /canario_diario Walmart")
		return
	}

	comercios, err := facturacionSvc.ListarComercios()
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error obteniendo comercios: %s", err.Error()))
		return
	}

	var portalURL string
	comercioEncontrado := false
	for _, c := range comercios {
		if strings.EqualFold(c.Nombre, comercio) {
			portalURL = c.PortalURL
			comercioEncontrado = true
			break
		}
	}

	if !comercioEncontrado {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ No se encontró el comercio '%s' en el catálogo.", comercio))
		return
	}

	b.EnviarMensaje(chatID, fmt.Sprintf("🔄 Ejecutando canario diario para %s (%s)...", comercio, portalURL))

	canario, err := facturacionSvc.EjecutarCanarioDiario(comercio, portalURL)
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error ejecutando canario: %s", err.Error()))
		return
	}

	estado := "❌ FALLÓ"
	if canario.Exitoso {
		estado = "✅ ÉXITO"
	}

	captcha := ""
	if canario.DetectoCAPTCHA {
		captcha = " ⚠️ CAPTCHA detectado"
	}

	texto := fmt.Sprintf("🤖 *Canario Diario*\n\n")
	texto += fmt.Sprintf("• Comercio: %s\n", comercio)
	texto += fmt.Sprintf("• Portal: %s\n", portalURL)
	texto += fmt.Sprintf("• Resultado: %s%s\n", estado, captcha)
	texto += fmt.Sprintf("• Tiempo: %.2f segundos\n", canario.TiempoEjecucionSegundos)
	if canario.ErrorMensaje != "" {
		texto += fmt.Sprintf("• Error: %s\n", canario.ErrorMensaje)
	}

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}
	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// cmdMetricasExito muestra las métricas de éxito de un comercio (HU-34)
// Uso: /metricas_exito <nombre_comercio>
func (b *Bot) cmdMetricasExito(chatID int64, facturacionSvc *services.FacturacionService, comercio string) {
	if comercio == "" {
		b.EnviarMensaje(chatID, "⚠️ Uso: /metricas_exito <nombre_comercio>\nEjemplo: /metricas_exito Walmart")
		return
	}

	haceUnaSemana := time.Now().AddDate(0, 0, -7)
	hoy := time.Now()

	metricas, err := facturacionSvc.ListarMetricasExito(comercio, haceUnaSemana, hoy)
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error obteniendo métricas: %s", err.Error()))
		return
	}

	if len(metricas) == 0 {
		b.EnviarMensaje(chatID, fmt.Sprintf("📊 No hay métricas para %s en la última semana.", comercio))
		b.enviarMenuPrincipal(chatID)
		return
	}

	texto := fmt.Sprintf("📊 *Métricas de Éxito - %s*\n\n", comercio)
	totalIntentos := 0
	totalExitosos := 0
	totalFallidos := 0

	for _, m := range metricas {
		totalIntentos += m.TotalIntentos
		totalExitosos += m.Exitosos
		totalFallidos += m.Fallidos
		texto += fmt.Sprintf("• %s: %d intentos, %d exitosos, %d fallidos (%.1f%%)\n",
			m.Fecha.Format("02/01"), m.TotalIntentos, m.Exitosos, m.Fallidos, m.TasaExito)
	}

	tasaGeneral := 0.0
	if totalIntentos > 0 {
		tasaGeneral = float64(totalExitosos) / float64(totalIntentos) * 100.0
	}
	texto += fmt.Sprintf("\n*Total:* %d intentos, %.1f%% de éxito", totalIntentos, tasaGeneral)

	canariosFallidos, err := facturacionSvc.ContarCanariosFallidosUltimaSemana()
	if err == nil {
		texto += fmt.Sprintf("\n*Canarios fallidos (7d):* %d", canariosFallidos)
	}

	botones := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	}
	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// min devuelve el mínimo de dos enteros (utilitario para truncar strings)
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// textoComando extrae el argumento de texto de un comando (ej: "/rfc_principal 3" -> "3")
func textoComando(msg *tgbotapi.Message) string {
	texto := msg.Text
	partes := strings.Fields(texto)
	if len(partes) > 1 {
		return partes[1]
	}
	return ""
}

// cmdAgregarRFC inicia el flujo para registrar un nuevo RFC (HU-38)
func (b *Bot) cmdAgregarRFC(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaAgregarRFC)
	b.setDatoUsuario(chatID, "paso_rfc", "1")
	texto := `
🆔 *Registrar nuevo RFC*

Ingresa tu RFC (con homoclave, 12 o 13 caracteres):
Ejemplo: ` + "`XEXX010101000`" + `
`
	b.EnviarMensaje(chatID, texto)
}

// cmdRFCPrincipal establece un RFC como principal/favorito (HU-38)
// Uso: /rfc_principal <id>
func (b *Bot) cmdRFCPrincipal(chatID int64, onboardingSvc *services.OnboardingService, facturacionSvc *services.FacturacionService, rfcIDStr string) {
	if rfcIDStr == "" {
		b.EnviarMensaje(chatID, "⚠️ Uso: /rfc_principal <id>\nUsa /mis_rfcs para ver la lista de RFCs y sus IDs.")
		return
	}
	var rfcID int64
	_, err := fmt.Scanf(rfcIDStr, &rfcID)
	if err != nil {
		b.EnviarMensaje(chatID, "⚠️ ID de RFC inválido. Usa un número entero.")
		return
	}
	if err := onboardingSvc.EstablecerRFCPrincipal(rfcID); err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error: %s", err.Error()))
		return
	}
	b.EnviarMensaje(chatID, "✅ RFC configurado como principal/favorito.")
	b.enviarMenuPrincipal(chatID)
}

// cmdEliminarRFC elimina (desactiva) un RFC (HU-38)
// Uso: /eliminar_rfc <id>
func (b *Bot) cmdEliminarRFC(chatID int64, onboardingSvc *services.OnboardingService, rfcIDStr string) {
	if rfcIDStr == "" {
		b.EnviarMensaje(chatID, "⚠️ Uso: /eliminar_rfc <id>\nUsa /mis_rfcs para ver la lista de RFCs y sus IDs.")
		return
	}
	var rfcID int64
	_, err := fmt.Scanf(rfcIDStr, &rfcID)
	if err != nil {
		b.EnviarMensaje(chatID, "⚠️ ID de RFC inválido. Usa un número entero.")
		return
	}
	if err := onboardingSvc.EliminarRFCEmisor(rfcID); err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error: %s", err.Error()))
		return
	}
	b.EnviarMensaje(chatID, "✅ RFC eliminado correctamente.")
	b.enviarMenuPrincipal(chatID)
}

// procesarAgregarRFC maneja el flujo paso a paso para registrar un nuevo RFC (HU-38)
func (b *Bot) procesarAgregarRFC(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64) {
	paso := b.getDatoUsuario(chatID, "paso_rfc")

	switch paso {
	case "1":
		// Esperando RFC
		if !validarRFCMexicano(texto) {
			b.EnviarMensaje(chatID, "❌ RFC inválido. Debe tener 12 o 13 caracteres.")
			return
		}
		b.setDatoUsuario(chatID, "rfc_nuevo", texto)
		b.setDatoUsuario(chatID, "paso_rfc", "2")
		b.EnviarMensaje(chatID, "Ingresa el nombre o razón social:")

	case "2":
		// Esperando nombre
		b.setDatoUsuario(chatID, "nombre_nuevo", texto)
		b.setDatoUsuario(chatID, "paso_rfc", "3")
		b.EnviarMensaje(chatID, "Ingresa el régimen fiscal (ej: 601):")

	case "3":
		// Esperando régimen
		b.setDatoUsuario(chatID, "regimen_nuevo", texto)
		b.setDatoUsuario(chatID, "paso_rfc", "4")
		b.EnviarMensaje(chatID, "Ingresa el código postal (5 dígitos):")

	case "4":
		// Esperando CP
		if !validarCP(texto) {
			b.EnviarMensaje(chatID, "❌ Código postal inválido. Debe ser 5 dígitos.")
			return
		}
		b.setDatoUsuario(chatID, "cp_nuevo", texto)
		b.setDatoUsuario(chatID, "paso_rfc", "5")
		b.EnviarMensaje(chatID, "Ingresa el correo electrónico:")

	case "5":
		// Esperando correo
		b.setDatoUsuario(chatID, "correo_nuevo", texto)
		b.setDatoUsuario(chatID, "paso_rfc", "6")
		texto := `
¿Marcar este RFC como principal/favorito?
Responde con "sí" o "no".`
		b.EnviarMensaje(chatID, texto)

	case "6":
		// Esperando confirmación de principal
		esPrincipal := strings.ToLower(strings.TrimSpace(texto)) == "sí" || strings.ToLower(strings.TrimSpace(texto)) == "si"

		rfc := b.getDatoUsuario(chatID, "rfc_nuevo")
		nombre := b.getDatoUsuario(chatID, "nombre_nuevo")
		regimen := b.getDatoUsuario(chatID, "regimen_nuevo")
		cp := b.getDatoUsuario(chatID, "cp_nuevo")
		correo := b.getDatoUsuario(chatID, "correo_nuevo")

		if err := onboardingSvc.GuardarRFCEmisor(rfc, nombre, regimen, cp, correo, esPrincipal); err != nil {
			b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error: %s", err.Error()))
			return
		}

		b.limpiarDatosUsuario(chatID)
		b.EnviarMensaje(chatID, "✅ RFC registrado correctamente.")
		if esPrincipal {
			b.EnviarMensaje(chatID, "⭐ Este RFC se ha marcado como principal/favorito.")
		}
		b.enviarMenuPrincipal(chatID)
	}
}

// procesarSeleccionRFC maneja la selección de un RFC cuando hay múltiples (HU-38)
func (b *Bot) procesarSeleccionRFC(chatID int64, texto string, facturacionSvc *services.FacturacionService) {
	// El usuario responde con el número del RFC (1-based)
	var indice int
	_, err := fmt.Scanf(texto, &indice)
	if err != nil || indice < 1 {
		b.EnviarMensaje(chatID, "⚠️ Responde con el número del RFC (ej: 1, 2, 3).")
		return
	}

	rfcs, err := facturacionSvc.ListarRFCsEmisor()
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error obteniendo RFCs: %s", err.Error()))
		return
	}

	if indice > len(rfcs) {
		b.EnviarMensaje(chatID, "⚠️ Número de RFC fuera de rango.")
		return
	}

	rfcSeleccionado := rfcs[indice-1]

	// Establecer como principal
	if err := facturacionSvc.EstablecerRFCPrincipal(rfcSeleccionado.ID); err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error: %s", err.Error()))
		return
	}

	b.setEstadoUsuario(chatID, EstadoInicial)
	b.EnviarMensaje(chatID, fmt.Sprintf("✅ RFC %s configurado como principal. Ahora envía nuevamente la foto de tu ticket para facturar.", rfcSeleccionado.RFC))
	b.enviarMenuPrincipal(chatID)
}

// btnConfirmarBorrar ejecuta el borrado de cuenta (HU-22)
func (b *Bot) btnConfirmarBorrar(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64, facturacionSvc *services.FacturacionService) {
	if facturacionSvc != nil {
		if err := facturacionSvc.BorrarCuentasPortal(); err != nil {
			b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error borrando tus cuentas de portales: %s", err.Error()))
			return
		}
	}
	err := onboardingSvc.BorrarCuenta(tenantID)
	if err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error borrando cuenta: %s", err.Error()))
		return
	}
	b.EnviarMensaje(chatID, "✅ Tu cuenta ha sido eliminada. Puedes registrarte de nuevo con /config.")
	b.enviarMenuPrincipal(chatID)
}
func (b *Bot) manejarFoto(msg *tgbotapi.Message, facturacionSvc *services.FacturacionService, onboardingSvc *services.OnboardingService, tenantID int64) {
	chatID := msg.Chat.ID

	if facturacionSvc == nil || onboardingSvc == nil {
		b.EnviarMensaje(chatID, "⚠️ El sistema no está configurado completamente. Usa /config primero.")
		return
	}

	// Si la cuenta no está lista (datos fiscales o privacidad), retomar el asistente
	if pasoPendiente(onboardingSvc) != pasoListo {
		b.EnviarMensaje(chatID, "Antes de facturar este ticket terminemos de configurar tu cuenta (solo es una vez). Después me lo vuelves a mandar.")
		b.continuarConfiguracion(chatID, onboardingSvc, false)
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

	b.EnviarMensaje(chatID, "📷 Foto recibida. Leyendo el ticket...")
	b.leerYMostrarTicket(chatID, contenido, facturacionSvc)
}

// manejarErrorTicket responde a un error al leer o facturar un ticket (CAPTCHA, selección de
// RFC o un error que el servicio ya le explicó al usuario).
func (b *Bot) manejarErrorTicket(chatID int64, err error, facturacionSvc *services.FacturacionService) {
	log.Printf("Error procesando ticket: %v", err)
	// Detectar si es un CAPTCHA pendiente (HU-26)
	if errors.Is(err, services.ErrCaptchaPendiente) {
		b.setEstadoUsuario(chatID, EstadoEsperaCaptcha)
		b.EnviarMensaje(chatID, "📋 Esperando tu respuesta con la solución del CAPTCHA. Envía el texto del CAPTCHA como respuesta a este mensaje.")
		return
	}
	// Detectar si requiere selección de RFC (HU-38)
	if errors.Is(err, services.ErrRFCSeleccionRequerida) {
		rfcs, errList := facturacionSvc.ListarRFCsEmisor()
		if errList != nil {
			b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error obteniendo RFCs: %s", errList.Error()))
			return
		}
		if len(rfcs) == 0 {
			b.EnviarMensaje(chatID, "⚠️ No tienes RFCs registrados. Usa /agregar_rfc para registrar uno.")
			return
		}
		b.setEstadoUsuario(chatID, EstadoEsperaSeleccionRFC)
		texto := "🆔 *Selecciona un RFC para facturar:*\n\nResponde con el número del RFC que deseas usar:\n\n"
		for i, r := range rfcs {
			principal := ""
			if r.EsPrincipal {
				principal = " ⭐ (PRINCIPAL)"
			}
			texto += fmt.Sprintf("%d. %s - %s%s\n", i+1, r.RFC, r.Nombre, principal)
		}
		texto += "\nEjemplo: responde '1' para usar el primer RFC."
		b.EnviarMensaje(chatID, texto)
		return
	}
	b.avisarErrorTicket(chatID, err)
}

// avisarErrorTicket solo manda un mensaje si el servicio no le explicó ya el problema al usuario.
func (b *Bot) avisarErrorTicket(chatID int64, err error) {
	if errors.Is(err, services.ErrUsuarioNotificado) {
		return
	}
	b.EnviarMensaje(chatID, "❌ No pude terminar de procesar este ticket. Intenta de nuevo en unos minutos; si se repite, revisa el log del bot.")
}

// despuesDeProcesarTicket: si el comercio es nuevo, propone el portal impreso en el ticket
// (HU-05, HU-06); si no, confirma que la factura está en proceso.
func (b *Bot) despuesDeProcesarTicket(chatID int64, facturacionSvc *services.FacturacionService) {
	comercio := facturacionSvc.ObtenerComercioDetectado()
	if comercio == nil {
		if facturacionSvc.PortalEnCurso(chatID) {
			return // el motor de recetas ya le dijo qué sigue
		}
		b.EnviarMensaje(chatID, "✅ Ticket recibido y en proceso de facturación.")
		return
	}
	b.setEstadoUsuario(chatID, EstadoEsperaPortalComercio)
	b.setDatoUsuario(chatID, "comercio_nombre", comercio.Nombre)

	texto := "🏪 Es la primera vez que facturo en *" + comercio.Nombre + "*."
	if pasos := facturacionSvc.ObtenerInstruccionesDetectadas(); pasos != "" {
		texto += "\n\nEl ticket dice:\n" + pasos
	}
	if comercio.PortalURL != "" {
		b.setDatoUsuario(chatID, "portal_sugerido", comercio.PortalURL)
		texto += "\n\nEncontré en el ticket que se factura en:\n" + comercio.PortalURL +
			"\n\n¿Uso ese portal? Si es otro, escríbeme la dirección."
		b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
			{tgbotapi.NewInlineKeyboardButtonData("✅ Usar este portal", "btn_portal_ticket")},
			{tgbotapi.NewInlineKeyboardButtonData("❌ Cancelar", "menu_principal")},
		})
		return
	}
	texto += "\n\nNo encontré en el ticket la dirección del portal de facturación. Normalmente viene impresa al final del ticket: escríbemela."
	b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("❌ Cancelar", "menu_principal")},
	})
}

// nombreSugiereConstancia reconoce los nombres habituales del PDF de la Constancia de
// Situación Fiscal (p. ej. "CSF LONAS E IMP.pdf", "Constancia.pdf", "carta situación.pdf").
func nombreSugiereConstancia(nombreLower string) bool {
	for _, clave := range []string{"csf", "constancia", "carta", "situacion", "situación"} {
		if strings.Contains(nombreLower, clave) {
			return true
		}
	}
	return false
}

// usuarioConfigurado indica si el usuario ya completó sus datos fiscales.
func usuarioConfigurado(onboardingSvc *services.OnboardingService) bool {
	u, err := onboardingSvc.ObtenerUsuarioEmisor()
	return err == nil && u != nil && u.Configurado
}

// procesarConstancia lee la Constancia de Situación Fiscal y guarda los datos del usuario (HU-17).
func (b *Bot) procesarConstancia(chatID int64, contenido []byte, onboardingSvc *services.OnboardingService) {
	b.EnviarMensaje(chatID, "📄 Constancia de Situación Fiscal recibida. Leyendo tus datos...")

	botonConfigurar := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("✍️ Capturar mis datos", "btn_cfg_manual")},
	}

	datos, err := onboardingSvc.ExtraerCartaSituacion(contenido)
	if err != nil {
		log.Printf("Error leyendo constancia: %v", err)
		b.EnviarMensajeConBotones(chatID, "⚠️ No pude leer tu constancia. Puedes capturar tus datos a mano.", botonConfigurar)
		return
	}

	rfc, _ := datos["rfc"].(string)
	nombre, _ := datos["nombre"].(string)
	regimen, _ := datos["regimen_fiscal"].(string)
	regimenDesc, _ := datos["regimen_descripcion"].(string)
	cp, _ := datos["codigo_postal"].(string)
	correo, _ := datos["correo"].(string)
	faltantes, _ := datos["faltantes"].([]string)

	if rfc == "" {
		b.EnviarMensajeConBotones(chatID,
			"⚠️ No encontré el RFC en el PDF. Verifica que sea la Constancia de Situación Fiscal descargada del SAT, o captura tus datos a mano.",
			botonConfigurar)
		return
	}

	resumen := fmt.Sprintf("RFC: %s\nNombre: %s\nRégimen: %s %s\nCódigo postal: %s", rfc, nombre, regimen, regimenDesc, cp)

	if len(faltantes) > 0 {
		b.EnviarMensajeConBotones(chatID,
			fmt.Sprintf("⚠️ Leí parte de tu constancia, pero me faltó: %s.\n\n%s\n\nCaptura tus datos para completarlos.",
				strings.Join(faltantes, ", "), resumen),
			botonConfigurar)
		return
	}

	if err := onboardingSvc.ConfigurarUsuarioEmisor(rfc, nombre, regimen, cp, correo, chatID); err != nil {
		log.Printf("Error guardando datos de la constancia: %v", err)
		b.EnviarMensajeConBotones(chatID, fmt.Sprintf("❌ No pude guardar tus datos: %s", err.Error()), botonConfigurar)
		return
	}

	// Sale de cualquier paso de captura a medias (antes se quedaba esperando un RFC escrito y
	// tomaba "qué sigue?" como RFC) y sigue el asistente con la confirmación.
	b.limpiarDatosUsuario(chatID)
	b.confirmarDatosFiscales(chatID, onboardingSvc)
}

// manejarDocumento procesa un documento enviado (PDF, carta de situación fiscal) (multiusuario)
func (b *Bot) manejarDocumento(msg *tgbotapi.Message, facturacionSvc *services.FacturacionService, onboardingSvc *services.OnboardingService, tenantID int64) {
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

	// ¿Es la Constancia de Situación Fiscal? Se reconoce por el nombre del archivo, por su
	// contenido, o porque el usuario aún no configura su cuenta (en ese caso un PDF no puede ser
	// un ticket a facturar).
	nombreLower := strings.ToLower(documento.FileName)
	if nombreSugiereConstancia(nombreLower) ||
		onboardingSvc.EsConstanciaSituacionFiscal(contenido) ||
		(strings.HasSuffix(nombreLower, ".pdf") && !usuarioConfigurado(onboardingSvc)) {
		b.procesarConstancia(chatID, contenido, onboardingSvc)
		return
	}

	// Ticket en PDF o foto mandada como archivo
	esImagen := strings.HasPrefix(documento.MimeType, "image/") || strings.HasSuffix(nombreLower, ".jpg") ||
		strings.HasSuffix(nombreLower, ".jpeg") || strings.HasSuffix(nombreLower, ".png") || strings.HasSuffix(nombreLower, ".heic")
	if strings.HasSuffix(nombreLower, ".pdf") || esImagen {
		if pasoPendiente(onboardingSvc) != pasoListo {
			b.EnviarMensaje(chatID, "Antes de facturar este ticket terminemos de configurar tu cuenta (solo es una vez). Después me lo vuelves a mandar.")
			b.continuarConfiguracion(chatID, onboardingSvc, false)
			return
		}
		b.EnviarMensaje(chatID, "📄 Archivo recibido. Leyendo el ticket...")
		b.leerYMostrarTicket(chatID, contenido, facturacionSvc)
		return
	}

	b.EnviarMensaje(chatID, "📎 Documento recibido. Tipo no reconocido para facturación.")
}

// manejarTexto procesa mensajes de texto (respuestas a solicitudes del agente) (multiusuario)
func (b *Bot) manejarTexto(msg *tgbotapi.Message, facturacionSvc *services.FacturacionService, onboardingSvc *services.OnboardingService, tenantID int64) {
	chatID := msg.Chat.ID
	texto := strings.TrimSpace(msg.Text)

	// HU-51: usuario/contraseña de un portal. No se escribe en el log y el mensaje con la
	// contraseña se borra del chat en cuanto se lee.
	if facturacionSvc != nil && facturacionSvc.CapturaCuentaActiva(chatID) {
		log.Printf("Chat %d: dato de cuenta de portal recibido (no se registra)", chatID)
		if facturacionSvc.RecibirDatoCuenta(chatID, msg.Text) {
			b.borrarMensaje(chatID, msg.MessageID)
		}
		return
	}

	// Una contraseña escrita como mensaje normal: borrarla del chat y no registrarla.
	if pareceCredencial(texto) {
		log.Printf("Chat %d: el mensaje parecía traer una contraseña; se borró y no se registra", chatID)
		b.borrarMensaje(chatID, msg.MessageID)
		b.EnviarMensaje(chatID, "🔒 Borré tu mensaje porque parecía traer una contraseña. "+
			"Para guardar la cuenta de un portal usa /mis_portales, o el botón 🔑 cuando te la pida: "+
			"así se guarda cifrada y no queda escrita en el chat. Te recomiendo cambiar esa contraseña en el portal.")
		return
	}

	// El texto libre no se escribe completo en el registro: puede traer datos personales.
	log.Printf("Texto recibido de chat %d (%d caracteres)", chatID, len([]rune(texto)))

	// Un portal está esperando el CAPTCHA de este chat, o hay una ventana de «enséñame» abierta
	if facturacionSvc != nil && facturacionSvc.EsperaCaptcha(chatID) {
		if facturacionSvc.ResponderCaptcha(chatID, texto) {
			b.EnviarMensaje(chatID, "👍 Gracias, sigo con el portal.")
			return
		}
	}
	if facturacionSvc != nil && facturacionSvc.EnsenanzaActiva(chatID) {
		if t := strings.ToLower(texto); strings.HasPrefix(t, "termin") || t == "listo" || t == "ya" {
			go facturacionSvc.TerminarEnsenanza(chatID)
			return
		}
	}

	// Si el usuario está en un estado de configuración, procesar el dato según el paso
	estado := b.getEstadoUsuario(chatID)

	switch estado {
	case EstadoEsperaRFC:
		b.procesarRFC(chatID, texto, onboardingSvc, tenantID, chatID)
		return
	case EstadoEsperaNombre:
		b.procesarNombre(chatID, texto, onboardingSvc, tenantID, chatID)
		return
	case EstadoEsperaRegimen:
		b.procesarRegimen(chatID, texto, onboardingSvc, tenantID, chatID)
		return
	case EstadoEsperaCP:
		b.procesarCP(chatID, texto, onboardingSvc, tenantID, chatID)
		return
	case EstadoEsperaCorreo:
		b.procesarCorreo(chatID, texto, onboardingSvc, tenantID, chatID)
		return
	case EstadoEsperaDrive:
		b.procesarDrive(chatID, texto, onboardingSvc, tenantID, chatID)
		return
	case EstadoEsperaSheets:
		b.procesarSheets(chatID, texto, onboardingSvc, tenantID, chatID)
		return
	case EstadoEsperaPortalComercio:
		b.procesarPortalComercio(chatID, texto, facturacionSvc, tenantID)
		return
	case EstadoEsperaCredencialesComercio:
		b.procesarCredencialesComercio(chatID, texto, facturacionSvc, tenantID)
		return
	case EstadoEsperaCaptcha:
		b.procesarRespuestaCaptcha(chatID, texto, facturacionSvc)
		return
	case EstadoEsperaSeleccionRFC:
		b.procesarSeleccionRFC(chatID, texto, facturacionSvc)
		return
	case EstadoEsperaAgregarRFC:
		b.procesarAgregarRFC(chatID, texto, onboardingSvc, tenantID)
		return
	case EstadoCorrigeTicket:
		b.procesarCorreccionTicket(chatID, texto)
		return
	case EstadoEsperaDatosFiscales:
		// Si escribe directo su RFC, arrancamos la captura con él; si no, recordamos el paso.
		if validarRFCMexicano(texto) {
			b.procesarRFC(chatID, texto, onboardingSvc, tenantID, chatID)
			return
		}
		b.pedirDatosFiscales(chatID, false)
		return
	}

	// Mientras la cuenta no esté configurada, cualquier mensaje retoma el asistente en el paso
	// que falta ("qué sigue?", "hola", "ayuda"...).
	if pasoPendiente(onboardingSvc) != pasoListo {
		b.continuarConfiguracion(chatID, onboardingSvc, false)
		return
	}
	if t := strings.ToLower(texto); strings.Contains(t, "sigue") || strings.Contains(t, "siguiente") {
		b.EnviarMensaje(chatID, "Tu cuenta ya está configurada ✅. Mándame la foto o el PDF de tu ticket y pido la factura.")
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
			err := onboardingSvc.ConfigurarUsuarioEmisor(
				strings.TrimSpace(partes[0]),
				strings.TrimSpace(partes[1]),
				strings.TrimSpace(partes[2]),
				strings.TrimSpace(partes[3]),
				strings.TrimSpace(partes[4]),
				chatID,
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

// esPreguntaDeAyuda detecta si el usuario pregunta qué puede hacer el bot (ampliada para lenguaje natural)
func (b *Bot) esPreguntaDeAyuda(texto string) bool {
	textoLower := strings.ToLower(texto)
	palabrasClave := []string{
		"ayuda", "ayudar", "que puedes", "qué puedes", "que haces", "qué haces",
		"funciones", "qué hacer", "que hacer", "menu", "menú", "opciones",
		"start", "iniciar", "hola", "buenos", "buenas", "saludo",
		"cómo me puedes ayudar", "como me puedes ayudar", "cómo me ayudas",
		"para qué sirves", "para que sirves", "qué haces exactamente",
		"tus funciones", "tus capacidades", "qué servicios ofreces",
		"ayúdame", "ayudame", "soporte", "asistencia",
	}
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

	// Preguntas sobre qué hace el bot / ayuda (ampliada para lenguaje natural)
	if strings.Contains(textoLower, "cómo me puedes ayudar") || strings.Contains(textoLower, "como me puedes ayudar") ||
		strings.Contains(textoLower, "cómo me ayudas") || strings.Contains(textoLower, "como me ayudas") ||
		strings.Contains(textoLower, "qué haces") || strings.Contains(textoLower, "que haces") ||
		strings.Contains(textoLower, "para qué sirves") || strings.Contains(textoLower, "para que sirves") ||
		strings.Contains(textoLower, "tus funciones") || strings.Contains(textoLower, "tus capacidades") ||
		strings.Contains(textoLower, "qué servicios ofreces") || strings.Contains(textoLower, "qué servicios ofrece") ||
		strings.Contains(textoLower, "ayúdame") || strings.Contains(textoLower, "ayudame") ||
		b.esPreguntaDeAyuda(texto) {
		return "Con gusto le explico. Soy un asistente especializado en facturación CFDI (México). Puedo ayudarle a:\n\n1. Configurar sus datos fiscales (RFC, nombre, régimen, código postal) y gestionar múltiples RFC (negocio, personal, etc.).\n2. Facturar tickets y facturas de forma autónoma navegando los portales de los comercios.\n3. Descargar y organizar sus XML y PDF en Google Drive, con estructura por año/mes/RFC.\n4. Registrar cada factura en Google Sheets con estatus, forma de pago y vínculos a Drive.\n5. Enviar solicitudes de factura por correo electrónico cuando el comercio no tiene portal.\n6. Enviarle un reporte ejecutivo diario de sus facturas a las 23:59 (CDMX).\n7. Gestionar múltiples RFC con uno favorito/principal para facturar más rápido.\n\nSeleccione una opción del menú para comenzar."
	}

	// Preguntas sobre el nombre/identidad del bot
	if strings.Contains(textoLower, "quien eres") || strings.Contains(textoLower, "quién eres") || strings.Contains(textoLower, "como te llamas") || strings.Contains(textoLower, "cómo te llamas") || strings.Contains(textoLower, "que eres") || strings.Contains(textoLower, "qué eres") {
		return "Soy el Asistente de Facturación CFDI, un agente especializado en la emisión de facturas electrónicas mexicanas a partir de tickets de compra. Mi propósito es simplificar su proceso de facturación para que no tenga que navegar manualmente por los portales de cada comercio."
	}

	// Preguntas sobre precio/costo
	if strings.Contains(textoLower, "cuesta") || strings.Contains(textoLower, "precio") || strings.Contains(textoLower, "costo") || strings.Contains(textoLower, "gratis") || strings.Contains(textoLower, "pagar") {
		return "El sistema está diseñado para operar con costo mínimo, utilizando modelos de lenguaje locales para la mayoría de las tareas y reservando modelos de frontera solo cuando es estrictamente necesario. Quedo a su disposición para configurarlo según sus necesidades."
	}

	// Preguntas sobre RFC y multi-RFC
	if strings.Contains(textoLower, "varios rfc") || strings.Contains(textoLower, "múltiples rfc") || strings.Contains(textoLower, "varios rfc") ||
		strings.Contains(textoLower, "rfc favorito") || strings.Contains(textoLower, "rfc principal") ||
		strings.Contains(textoLower, "mi rfc") || strings.Contains(textoLower, "mis rfc") ||
		strings.Contains(textoLower, "registrar rfc") {
		return "Sí, puede registrar múltiples RFC (por ejemplo, uno para su negocio y otro personal) y marcar uno como favorito/principal. El sistema usará automáticamente su RFC principal al facturar, pero puede cambiarlo en cualquier momento desde el menú con la opción 'Mis RFCs'."
	}

	return ""
}

// procesarPortalComercio procesa la URL del portal de facturación del comercio nuevo (HU-06, multiusuario)
func (b *Bot) procesarPortalComercio(chatID int64, texto string, facturacionSvc *services.FacturacionService, tenantID int64) {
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

// procesarCredencialesComercio procesa las credenciales del comercio nuevo (HU-06, multiusuario)
func (b *Bot) procesarCredencialesComercio(chatID int64, texto string, facturacionSvc *services.FacturacionService, tenantID int64) {
	if texto == "" {
		// Usuario saltó credenciales, continuar con datos vacíos
		b.finalizarComercioNuevo(chatID, facturacionSvc, tenantID)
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
	err := facturacionSvc.ContinuarFacturacionComercioNuevo(
		chatID,
		nombreComercio,
		portal,
		"",            // dominioOficial (pendiente de implementar HU-32)
		30,            // plazoFacturacionDias (valor por defecto)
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

// finalizarComercioNuevo finaliza la configuración de comercio nuevo sin credenciales (multiusuario)
func (b *Bot) finalizarComercioNuevo(chatID int64, facturacionSvc *services.FacturacionService, tenantID int64) {
	portal := b.getDatoUsuario(chatID, "portal")
	nombreComercio := b.getDatoUsuario(chatID, "comercio_nombre")

	if portal == "" || nombreComercio == "" {
		b.EnviarMensaje(chatID, "❌ Faltan datos del comercio. Intenta de nuevo.")
		b.limpiarDatosUsuario(chatID)
		b.enviarMenuPrincipal(chatID)
		return
	}

	err := facturacionSvc.ContinuarFacturacionComercioNuevo(
		chatID,
		nombreComercio,
		portal,
		"",    // dominioOficial
		30,    // plazoFacturacionDias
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
	if !facturacionSvc.PortalEnCurso(chatID) {
		b.EnviarMensaje(chatID, "✅ Comercio configurado (sin credenciales). La facturación continuará automáticamente.")
	}
}

// procesarRespuestaCaptcha procesa la respuesta del usuario al CAPTCHA (HU-26)
func (b *Bot) procesarRespuestaCaptcha(chatID int64, textoCaptcha string, facturacionSvc *services.FacturacionService) {
	if textoCaptcha == "" {
		b.EnviarMensaje(chatID, "⚠️ Por favor envía el texto del CAPTCHA como respuesta.")
		return
	}

	err := facturacionSvc.ContinuarFacturacionConCaptcha(chatID, textoCaptcha)
	if err != nil {
		if errors.Is(err, services.ErrCaptchaPendiente) {
			b.setEstadoUsuario(chatID, EstadoEsperaCaptcha)
			b.EnviarMensaje(chatID, "🤖 Se detectó otro CAPTCHA. Envía la nueva solución como respuesta a este mensaje.")
			return
		}
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ Error al procesar el CAPTCHA: %s", err.Error()))
		b.setEstadoUsuario(chatID, EstadoInicial)
		return
	}

	b.setEstadoUsuario(chatID, EstadoInicial)
	b.EnviarMensaje(chatID, "✅ Facturación continuada tras resolver el CAPTCHA. Revisa el estado de tu factura con /estado.")
	b.enviarMenuPrincipal(chatID)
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

// estaAutorizado verifica si un chat_id está en la lista blanca (V-03)
func (b *Bot) estaAutorizado(chatID int64) bool {
	b.seguridadMu.Lock()
	defer b.seguridadMu.Unlock()
	return b.chatIDsAutorizados[chatID]
}

// registrarChatIDAutorizado agrega un chat_id a la lista blanca (V-03)
func (b *Bot) registrarChatIDAutorizado(chatID int64) {
	b.seguridadMu.Lock()
	defer b.seguridadMu.Unlock()
	b.chatIDsAutorizados[chatID] = true
	log.Printf("Chat ID autorizado: %d", chatID)
}

// DesautorizarChatID elimina un chat_id de la lista blanca (V-03)
func (b *Bot) DesautorizarChatID(chatID int64) {
	b.seguridadMu.Lock()
	defer b.seguridadMu.Unlock()
	delete(b.chatIDsAutorizados, chatID)
	log.Printf("Chat ID desautorizado: %d", chatID)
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

// validarCP valida que el código postal sea 5 dígitos (duplicado de services.validarCP para uso local)
func validarCP(texto string) bool {
	texto = strings.TrimSpace(texto)
	if len(texto) != 5 {
		return false
	}
	for _, c := range texto {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
