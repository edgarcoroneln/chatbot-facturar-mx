package telegram

// Confirmación del ticket antes de pedir la factura: el bot muestra lo que leyó (comercio,
// fecha, total, folio, código y portal), el usuario lo confirma o corrige un dato, y solo
// entonces se va al portal del comercio.

import (
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"asistente-facturacion/internal/core/services"
)

var escapeMarkdown = strings.NewReplacer("_", `\_`, "*", `\*`, "`", "\\`", "[", `\[`)

// md escapa texto leído del ticket para que no rompa el formato Markdown del mensaje.
func md(s string) string { return escapeMarkdown.Replace(s) }

func (b *Bot) guardarTicketPendiente(chatID int64, t *services.DatosTicket) {
	if b.ticketPendiente == nil {
		b.ticketPendiente = make(map[int64]*services.DatosTicket)
	}
	b.ticketPendiente[chatID] = t
}

// leerYMostrarTicket lee el ticket (OCR o PDF) y muestra los datos para confirmarlos.
func (b *Bot) leerYMostrarTicket(chatID int64, contenido []byte, facturacionSvc *services.FacturacionService) {
	ticket, err := facturacionSvc.LeerTicket(chatID, contenido)
	if err != nil {
		b.manejarErrorTicket(chatID, err, facturacionSvc)
		return
	}
	b.limpiarDatosUsuario(chatID)
	b.guardarTicketPendiente(chatID, ticket)
	b.mostrarTicketLeido(chatID)
}

func valorOFalta(v string) string {
	if v == "" {
		return "❓ no lo pude leer"
	}
	return md(v)
}

func valorOpcional(v string) string {
	if v == "" {
		return "—"
	}
	return md(v)
}

// mostrarTicketLeido muestra el resumen del ticket con los botones para confirmar o corregir.
func (b *Bot) mostrarTicketLeido(chatID int64) {
	t := b.ticketPendiente[chatID]
	if t == nil {
		b.EnviarMensaje(chatID, "No tengo ningún ticket pendiente. Mándame la foto o el PDF del ticket.")
		return
	}
	fecha, total := "", ""
	if !t.Fecha.IsZero() {
		fecha = t.Fecha.Format("02/01/2006")
	}
	if t.Total > 0 {
		total = fmt.Sprintf("$%.2f", t.Total)
	}
	texto := fmt.Sprintf("🧾 *Esto leí del ticket:*\n\nComercio: %s\nFecha: %s\nTotal: %s\nFolio / No. de ticket: %s\nCódigo de facturación: %s\nSucursal: %s\nPortal de facturación: %s",
		valorOFalta(t.Comercio), valorOFalta(fecha), valorOFalta(total), valorOpcional(t.Folio),
		valorOpcional(t.CodigoFacturacion), valorOpcional(t.Sucursal), valorOpcional(t.PortalFacturacion))

	botones := [][]tgbotapi.InlineKeyboardButton{}
	if len(t.Faltantes()) > 0 {
		texto += "\n\nCorrige los datos marcados con ❓ para poder facturar."
	} else {
		texto += "\n\n¿Está todo correcto? La factura se pedirá a tu nombre (tus datos fiscales)."
		botones = append(botones, []tgbotapi.InlineKeyboardButton{
			tgbotapi.NewInlineKeyboardButtonData("✅ Sí, facturar", "btn_ticket_confirmar"),
		})
	}
	botones = append(botones,
		[]tgbotapi.InlineKeyboardButton{tgbotapi.NewInlineKeyboardButtonData("✏️ Corregir un dato", "btn_ticket_corregir")},
		[]tgbotapi.InlineKeyboardButton{tgbotapi.NewInlineKeyboardButtonData("❌ Descartar ticket", "btn_ticket_cancelar")},
	)
	b.EnviarMensajeConBotones(chatID, texto, botones)
}

// elegirCampoTicket muestra un botón por cada dato que se puede corregir.
func (b *Bot) elegirCampoTicket(chatID int64) {
	if b.ticketPendiente[chatID] == nil {
		b.mostrarTicketLeido(chatID)
		return
	}
	var botones [][]tgbotapi.InlineKeyboardButton
	var fila []tgbotapi.InlineKeyboardButton
	for _, c := range services.CamposCorregibles {
		fila = append(fila, tgbotapi.NewInlineKeyboardButtonData(c.Nombre, "btn_ticket_campo_"+c.Clave))
		if len(fila) == 2 {
			botones = append(botones, fila)
			fila = nil
		}
	}
	if len(fila) > 0 {
		botones = append(botones, fila)
	}
	botones = append(botones, []tgbotapi.InlineKeyboardButton{tgbotapi.NewInlineKeyboardButtonData("🔙 Volver al resumen", "btn_ticket_ver")})
	b.EnviarMensajeConBotones(chatID, "¿Qué dato quieres corregir?", botones)
}

func nombreCampo(clave string) string {
	for _, c := range services.CamposCorregibles {
		if c.Clave == clave {
			return c.Nombre
		}
	}
	return ""
}

// pedirCorreccionTicket pide el valor correcto de un dato del ticket.
func (b *Bot) pedirCorreccionTicket(chatID int64, campo string) {
	nombre := nombreCampo(campo)
	if nombre == "" || b.ticketPendiente[chatID] == nil {
		b.mostrarTicketLeido(chatID)
		return
	}
	b.setEstadoUsuario(chatID, EstadoCorrigeTicket)
	b.setDatoUsuario(chatID, "campo_ticket", campo)
	ejemplos := map[string]string{
		"fecha": " Ejemplo: 15/12/2026", "total": " Ejemplo: 89.00",
		"portal": " Ejemplo: facturacion.tienda.com",
	}
	texto := fmt.Sprintf("Escribe el dato correcto de *%s*.%s", nombre, ejemplos[campo])
	if campo == "folio" || campo == "codigo" || campo == "sucursal" || campo == "portal" {
		texto += "\nSi el ticket no lo trae, escribe: ninguno"
	}
	b.EnviarMensajeConBotones(chatID, texto, [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("🔙 Volver al resumen", "btn_ticket_ver")},
	})
}

// procesarCorreccionTicket aplica la corrección y vuelve a mostrar el resumen.
func (b *Bot) procesarCorreccionTicket(chatID int64, texto string) {
	t := b.ticketPendiente[chatID]
	campo := b.getDatoUsuario(chatID, "campo_ticket")
	if t == nil || campo == "" {
		b.limpiarDatosUsuario(chatID)
		b.mostrarTicketLeido(chatID)
		return
	}
	if err := services.CorregirCampoTicket(t, campo, texto); err != nil {
		b.EnviarMensaje(chatID, "❌ "+err.Error())
		return
	}
	b.limpiarDatosUsuario(chatID)
	b.mostrarTicketLeido(chatID)
}

// confirmarTicket pide la factura con los datos confirmados por el usuario.
func (b *Bot) confirmarTicket(chatID int64, facturacionSvc *services.FacturacionService) {
	t := b.ticketPendiente[chatID]
	if t == nil {
		b.mostrarTicketLeido(chatID)
		return
	}
	if len(t.Faltantes()) > 0 {
		b.mostrarTicketLeido(chatID)
		return
	}
	delete(b.ticketPendiente, chatID)
	b.limpiarDatosUsuario(chatID)
	if err := facturacionSvc.ConfirmarTicket(chatID, *t); err != nil {
		b.manejarErrorTicket(chatID, err, facturacionSvc)
		return
	}
	b.despuesDeProcesarTicket(chatID, facturacionSvc)
}
