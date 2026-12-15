package telegram

// Asistente de configuración de una sola vez (HU-16, HU-17, HU-22).
//
// El paso pendiente se deduce de la base de datos (no de la memoria del bot), así que el
// asistente retoma donde el usuario se quedó aunque el bot se reinicie:
//
//	1. Datos fiscales  -> Constancia de Situación Fiscal en PDF, o captura a mano (RFC, nombre,
//	                      régimen, CP). Al final se confirman.
//	2. Correo          -> opcional; a donde los portales mandan las facturas.
//	3. Privacidad      -> aceptar el aviso (obligatorio para facturar).
//
// Al terminar, /start y "Mis datos" ya no repiten la configuración: muestran el menú y los
// datos guardados con opciones para corregir algo puntual.

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"asistente-facturacion/internal/core/services"
)

// EstadoEsperaDatosFiscales: el asistente espera la constancia en PDF (o que elija capturar).
const EstadoEsperaDatosFiscales EstadoUsuario = "espera_datos_fiscales"

type pasoConfig int

const (
	pasoDatosFiscales pasoConfig = iota
	pasoPrivacidad
	pasoListo
)

// pasoPendiente deduce de la base de datos qué paso obligatorio le falta al usuario.
func pasoPendiente(onboardingSvc *services.OnboardingService) pasoConfig {
	if onboardingSvc == nil {
		return pasoDatosFiscales
	}
	u, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil || u == nil || !u.Configurado || u.RFC == "" {
		return pasoDatosFiscales
	}
	if !u.ConsentimientoPrivacidad {
		return pasoPrivacidad
	}
	return pasoListo
}

// regímenes más comunes para elegir con un botón (clave del catálogo c_RegimenFiscal).
var regimenesComunes = []struct{ clave, etiqueta string }{
	{"605", "605 · Sueldos y salarios"},
	{"612", "612 · Actividad empresarial y profesional"},
	{"626", "626 · RESICO (Simplificado de Confianza)"},
	{"606", "606 · Arrendamiento"},
	{"601", "601 · Persona moral (General de Ley)"},
	{"616", "616 · Sin obligaciones fiscales"},
}

var clavesRegimenValidas = map[string]bool{
	"601": true, "603": true, "605": true, "606": true, "607": true, "608": true, "610": true,
	"611": true, "612": true, "614": true, "615": true, "616": true, "620": true, "621": true,
	"622": true, "623": true, "624": true, "625": true, "626": true,
}

var (
	reCorreoSimple = regexp.MustCompile(`^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$`)
	reCPSimple     = regexp.MustCompile(`^\d{5}$`)
)

func botonesCancelar() []tgbotapi.InlineKeyboardButton {
	return []tgbotapi.InlineKeyboardButton{tgbotapi.NewInlineKeyboardButtonData("❌ Cancelar", "menu_principal")}
}

// continuarConfiguracion muestra el paso pendiente, o el menú si ya terminó.
func (b *Bot) continuarConfiguracion(chatID int64, onboardingSvc *services.OnboardingService, bienvenida bool) {
	switch pasoPendiente(onboardingSvc) {
	case pasoDatosFiscales:
		b.pedirDatosFiscales(chatID, bienvenida)
	case pasoPrivacidad:
		b.mostrarPrivacidad(chatID, true)
	default:
		b.enviarMenuPrincipal(chatID)
	}
}

// pedirDatosFiscales es el paso 1: constancia en PDF o captura a mano.
func (b *Bot) pedirDatosFiscales(chatID int64, bienvenida bool) {
	b.limpiarDatosUsuario(chatID)
	b.setEstadoUsuario(chatID, EstadoEsperaDatosFiscales)

	texto := ""
	if bienvenida {
		texto = `👋 ¡Hola! Soy tu asistente para facturar tickets.

Vamos a configurar tu cuenta *una sola vez*, en 3 pasos:
1. Tus datos fiscales
2. Correo para recibir facturas (opcional)
3. Aviso de privacidad

`
	}
	texto += `*Paso 1 de 3 · Datos fiscales*

La forma más rápida: mándame aquí tu *Constancia de Situación Fiscal* en PDF (la descargas del portal del SAT). Leo tu RFC, nombre, régimen y código postal.

¿No la tienes a la mano? Captura tus datos.`

	b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("✍️ Capturar mis datos", "btn_cfg_manual")},
	})
}

// iniciarConfiguracion empieza la captura manual de datos fiscales.
func (b *Bot) iniciarConfiguracion(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	b.limpiarDatosUsuario(chatID)
	b.pedirRFC(chatID, onboardingSvc, tenantID, userChatID)
}

func (b *Bot) pedirRFC(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaRFC)
	b.EnviarMensajeConBotones(chatID,
		"✍️ *Datos fiscales (1 de 4)*\n\nEscribe tu *RFC* con homoclave (12 o 13 caracteres).\nEjemplo: `XAXX010101000`",
		[][]tgbotapi.InlineKeyboardButton{botonesCancelar()})
}

func (b *Bot) pedirNombre(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaNombre)
	b.EnviarMensajeConBotones(chatID,
		"✍️ *Datos fiscales (2 de 4)*\n\nEscribe tu *nombre o razón social* tal como aparece en tu constancia del SAT.\nSi eres empresa, sin el régimen capital (sin \"S.A. de C.V.\").",
		[][]tgbotapi.InlineKeyboardButton{botonesCancelar()})
}

func (b *Bot) pedirRegimen(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaRegimen)
	botones := [][]tgbotapi.InlineKeyboardButton{}
	for _, r := range regimenesComunes {
		botones = append(botones, []tgbotapi.InlineKeyboardButton{
			tgbotapi.NewInlineKeyboardButtonData(r.etiqueta, "btn_regimen_"+r.clave),
		})
	}
	botones = append(botones, botonesCancelar())
	b.EnviarMensajeConBotones(chatID,
		"✍️ *Datos fiscales (3 de 4)*\n\nElige tu *régimen fiscal*, o escribe su clave de 3 dígitos si no está en la lista.",
		botones)
}

func (b *Bot) pedirCP(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaCP)
	b.EnviarMensajeConBotones(chatID,
		"✍️ *Datos fiscales (4 de 4)*\n\nEscribe el *código postal de tu domicilio fiscal* (5 dígitos).\nEjemplo: `06600`",
		[][]tgbotapi.InlineKeyboardButton{botonesCancelar()})
}

// pareceTextoLibre distingue una pregunta o frase ("qué sigue?") de un dato mal escrito.
func pareceTextoLibre(texto string) bool {
	return strings.ContainsAny(texto, "?¿") || len(strings.Fields(texto)) > 2
}

// recordarPasoActual explica qué dato se espera cuando el usuario escribe otra cosa.
func (b *Bot) recordarPasoActual(chatID int64, dato string) {
	b.EnviarMensajeConBotones(chatID,
		fmt.Sprintf("Estoy esperando tu *%s* para seguir con la configuración. Escríbelo, o toca Cancelar para salir.", dato),
		[][]tgbotapi.InlineKeyboardButton{botonesCancelar()})
}

func (b *Bot) procesarRFC(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	rfc := strings.ToUpper(strings.TrimSpace(texto))
	if !validarRFCMexicano(rfc) {
		if pareceTextoLibre(texto) {
			b.recordarPasoActual(chatID, "RFC")
			return
		}
		b.EnviarMensajeConBotones(chatID,
			"❌ Ese RFC no es válido. Debe tener 12 caracteres (empresa) o 13 (persona física), con homoclave.\nEjemplo: `XAXX010101000`",
			[][]tgbotapi.InlineKeyboardButton{botonesCancelar()})
		return
	}
	b.setDatoUsuario(chatID, "rfc", rfc)
	b.pedirNombre(chatID, onboardingSvc, tenantID, userChatID)
}

func (b *Bot) procesarNombre(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	nombre := strings.TrimSpace(texto)
	if len(nombre) < 3 || strings.ContainsAny(nombre, "?¿") {
		b.recordarPasoActual(chatID, "nombre o razón social")
		return
	}
	b.setDatoUsuario(chatID, "nombre", strings.ToUpper(nombre))
	b.pedirRegimen(chatID, onboardingSvc, tenantID, userChatID)
}

func (b *Bot) procesarRegimen(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	clave := strings.TrimSpace(texto)
	if !clavesRegimenValidas[clave] {
		b.EnviarMensaje(chatID, "❌ No reconozco esa clave de régimen. Elige una opción de la lista o escribe una clave del SAT de 3 dígitos (por ejemplo `626`).")
		b.pedirRegimen(chatID, onboardingSvc, tenantID, userChatID)
		return
	}
	b.setDatoUsuario(chatID, "regimen", clave)
	b.pedirCP(chatID, onboardingSvc, tenantID, userChatID)
}

func (b *Bot) procesarCP(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	cp := strings.TrimSpace(texto)
	if !reCPSimple.MatchString(cp) {
		if pareceTextoLibre(texto) {
			b.recordarPasoActual(chatID, "código postal")
			return
		}
		b.EnviarMensajeConBotones(chatID, "❌ El código postal debe tener 5 dígitos. Ejemplo: `06600`",
			[][]tgbotapi.InlineKeyboardButton{botonesCancelar()})
		return
	}

	datos := b.datosUsuario[chatID]
	correo := ""
	if u, err := onboardingSvc.ObtenerUsuarioEmisor(); err == nil && u != nil {
		correo = u.Correo
	}
	if err := onboardingSvc.ConfigurarUsuarioEmisor(datos["rfc"], datos["nombre"], datos["regimen"], cp, correo, userChatID); err != nil {
		log.Printf("Error guardando datos fiscales capturados: %v", err)
		b.EnviarMensajeConBotones(chatID, fmt.Sprintf("❌ No pude guardar tus datos: %s", err.Error()),
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("✍️ Capturar de nuevo", "btn_cfg_manual")},
			})
		return
	}
	b.limpiarDatosUsuario(chatID)
	b.confirmarDatosFiscales(chatID, onboardingSvc)
}

// confirmarDatosFiscales muestra lo guardado y pide confirmación antes de seguir.
func (b *Bot) confirmarDatosFiscales(chatID int64, onboardingSvc *services.OnboardingService) {
	u, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil || u == nil {
		b.pedirDatosFiscales(chatID, false)
		return
	}
	texto := fmt.Sprintf("✅ *Guardé tus datos fiscales:*\n\nRFC: %s\nNombre: %s\nRégimen: %s\nCódigo postal: %s\n\n¿Están correctos?",
		u.RFC, u.Nombre, u.RegimenFiscal, u.CodigoPostal)
	b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("✅ Sí, continuar", "btn_cfg_continuar")},
		{tgbotapi.NewInlineKeyboardButtonData("✏️ Corregir a mano", "btn_cfg_manual")},
	})
}

// btnContinuarConfig avanza después de confirmar los datos fiscales.
func (b *Bot) btnContinuarConfig(chatID int64, onboardingSvc *services.OnboardingService) {
	if pasoPendiente(onboardingSvc) == pasoDatosFiscales {
		b.pedirDatosFiscales(chatID, false)
		return
	}
	if u, err := onboardingSvc.ObtenerUsuarioEmisor(); err == nil && u != nil && u.Correo == "" &&
		pasoPendiente(onboardingSvc) == pasoPrivacidad {
		b.pedirCorreo(chatID, onboardingSvc, 0, chatID)
		return
	}
	b.continuarConfiguracion(chatID, onboardingSvc, false)
}

// pedirCorreo es el paso 2 (opcional) del asistente, o el cambio de correo desde "Mis datos".
func (b *Bot) pedirCorreo(chatID int64, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	b.setEstadoUsuario(chatID, EstadoEsperaCorreo)
	texto := "*Paso 2 de 3 · Correo (opcional)*\n\nLos portales de los comercios mandan la factura a un correo. Escribe a cuál quieres que lleguen."
	if pasoPendiente(onboardingSvc) == pasoListo {
		texto = "📧 Escribe tu nuevo correo para recibir facturas."
	}
	b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("⏭️ Omitir", "btn_cfg_omitir_correo")},
	})
}

func (b *Bot) procesarCorreo(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	correo := strings.ToLower(strings.TrimSpace(texto))
	if !reCorreoSimple.MatchString(correo) {
		b.EnviarMensajeConBotones(chatID, "❌ Ese correo no parece válido. Ejemplo: `nombre@correo.com`",
			[][]tgbotapi.InlineKeyboardButton{
				{tgbotapi.NewInlineKeyboardButtonData("⏭️ Omitir", "btn_cfg_omitir_correo")},
			})
		return
	}
	if err := onboardingSvc.ActualizarCorreo(correo); err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ No pude guardar tu correo: %s", err.Error()))
		return
	}
	b.limpiarDatosUsuario(chatID)
	b.EnviarMensaje(chatID, "✅ Correo guardado: "+correo)
	b.continuarConfiguracion(chatID, onboardingSvc, false)
}

// mostrarPrivacidad es el paso 3 del asistente y también responde a /privacidad.
func (b *Bot) mostrarPrivacidad(chatID int64, comoPaso bool) {
	b.setEstadoUsuario(chatID, EstadoInicial)
	titulo := "🔒 *Aviso de privacidad*"
	if comoPaso {
		titulo = "*Paso 3 de 3 · Aviso de privacidad*"
	}
	texto := titulo + `

Para pedir tus facturas guardo:
• Tus datos fiscales (RFC, nombre, régimen, CP y correo)
• Las credenciales de los portales de comercios, cifradas
• Tus tickets y facturas

Los uso solo para solicitar y organizar tus facturas CFDI y avisarte por este chat.

Tus derechos (LFPDPPP 2025):
• Ver tus datos: /mis_datos
• Corregirlos: botón Mis datos fiscales del menú
• Borrar tu cuenta: /borrar_cuenta`

	b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("✅ Acepto", "btn_aceptar_privacidad")},
		{tgbotapi.NewInlineKeyboardButtonData("❌ No acepto", "btn_rechazar_privacidad")},
	})
}

// cmdPrivacidad responde al comando /privacidad.
func (b *Bot) cmdPrivacidad(chatID int64, onboardingSvc *services.OnboardingService) {
	b.mostrarPrivacidad(chatID, false)
}

// btnAceptarPrivacidad registra el consentimiento (HU-22) y sigue con la configuración.
func (b *Bot) btnAceptarPrivacidad(chatID int64, onboardingSvc *services.OnboardingService, userChatID int64) {
	if pasoPendiente(onboardingSvc) == pasoDatosFiscales {
		b.EnviarMensaje(chatID, "Primero necesito tus datos fiscales.")
		b.pedirDatosFiscales(chatID, false)
		return
	}
	if err := onboardingSvc.AceptarPrivacidad(userChatID); err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ No pude registrar tu aceptación: %s", err.Error()))
		return
	}
	b.configuracionLista(chatID)
}

func (b *Bot) btnRechazarPrivacidad(chatID int64) {
	b.EnviarMensajeConBotones(chatID,
		"Entendido. Sin tu aceptación no puedo pedir facturas a tu nombre. Cuando quieras continuar, toca Acepto.",
		[][]tgbotapi.InlineKeyboardButton{
			{tgbotapi.NewInlineKeyboardButtonData("✅ Acepto", "btn_aceptar_privacidad")},
		})
}

// configuracionLista cierra el asistente.
func (b *Bot) configuracionLista(chatID int64) {
	b.limpiarDatosUsuario(chatID)
	b.EnviarMensajeConBotones(chatID,
		"🎉 *¡Listo! Tu cuenta quedó configurada.* No tendrás que hacerlo de nuevo.\n\n📷 Mándame la *foto o el PDF de tu ticket* y yo pido la factura.\n\nGoogle Drive y Google Sheets los puedes conectar después desde el menú.",
		[][]tgbotapi.InlineKeyboardButton{
			{tgbotapi.NewInlineKeyboardButtonData("📋 Menú principal", "menu_principal")},
		})
}

// btnMisDatos: durante la configuración la retoma; después muestra los datos y qué corregir.
func (b *Bot) btnMisDatos(chatID int64, onboardingSvc *services.OnboardingService) {
	if pasoPendiente(onboardingSvc) != pasoListo {
		b.continuarConfiguracion(chatID, onboardingSvc, false)
		return
	}
	u, err := onboardingSvc.ObtenerUsuarioEmisor()
	if err != nil || u == nil {
		b.EnviarMensaje(chatID, "⚠️ No pude leer tus datos.")
		return
	}
	correo := u.Correo
	if correo == "" {
		correo = "(sin correo)"
	}
	texto := fmt.Sprintf("📋 *Mis datos fiscales*\n\nRFC: %s\nNombre: %s\nRégimen: %s\nCódigo postal: %s\nCorreo: %s\n\nPara corregir algo, elige una opción o mándame una constancia nueva en PDF.",
		u.RFC, u.Nombre, u.RegimenFiscal, u.CodigoPostal, correo)
	b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("✏️ Corregir datos fiscales", "btn_cfg_manual")},
		{tgbotapi.NewInlineKeyboardButtonData("📧 Cambiar correo", "btn_config_correo")},
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")},
	})
}

// procesarDrive guarda la carpeta de Google Drive elegida desde el menú.
func (b *Bot) procesarDrive(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	if err := onboardingSvc.ConfigurarDrive(tenantID, strings.TrimSpace(texto)); err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ No pude guardar la carpeta: %s", err.Error()))
		return
	}
	b.limpiarDatosUsuario(chatID)
	b.EnviarMensajeConBotones(chatID, "✅ Carpeta de Google Drive guardada.",
		[][]tgbotapi.InlineKeyboardButton{{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")}})
}

// procesarSheets guarda la hoja de Google Sheets elegida desde el menú.
func (b *Bot) procesarSheets(chatID int64, texto string, onboardingSvc *services.OnboardingService, tenantID int64, userChatID int64) {
	if err := onboardingSvc.ConfigurarSheets(tenantID, strings.TrimSpace(texto)); err != nil {
		b.EnviarMensaje(chatID, fmt.Sprintf("❌ No pude guardar la hoja: %s", err.Error()))
		return
	}
	b.limpiarDatosUsuario(chatID)
	b.EnviarMensajeConBotones(chatID, "✅ Hoja de Google Sheets guardada.",
		[][]tgbotapi.InlineKeyboardButton{{tgbotapi.NewInlineKeyboardButtonData("🔙 Menú principal", "menu_principal")}})
}

// btnFacturar: si falta configurar algo, retoma el asistente en vez de mandar a un comando.
func (b *Bot) btnFacturar(chatID int64, onboardingSvc *services.OnboardingService) {
	if pasoPendiente(onboardingSvc) != pasoListo {
		b.EnviarMensaje(chatID, "Antes de facturar terminemos de configurar tu cuenta (solo es una vez).")
		b.continuarConfiguracion(chatID, onboardingSvc, false)
		return
	}
	b.EnviarMensaje(chatID, "📷 Mándame la foto o el PDF de tu ticket para pedir la factura.")
}
