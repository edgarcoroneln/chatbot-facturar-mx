package telegram

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/services"
)

const chatPrueba int64 = 777

// validarMarkdownLegacy imita al parser "Markdown" (legacy) de Telegram: *negrita*, _cursiva_,
// `código`, ```bloque``` y [texto](url) deben cerrarse; "\" escapa el siguiente carácter.
// Si esto falla, Telegram responde "can't parse entities" y el mensaje no llega.
func validarMarkdownLegacy(s string) error {
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		switch r[i] {
		case '\\':
			i++
		case '`':
			if strings.HasPrefix(string(r[i:]), "```") {
				fin := strings.Index(string(r[i+3:]), "```")
				if fin < 0 {
					return fmt.Errorf("bloque ``` sin cerrar")
				}
				i += 3 + len([]rune(string(r[i+3:])[:fin])) + 2
				continue
			}
			j := i + 1
			for j < len(r) && r[j] != '`' {
				j++
			}
			if j >= len(r) {
				return fmt.Errorf("` sin cerrar en posición %d", i)
			}
			i = j
		case '*', '_':
			j := i + 1
			for j < len(r) && r[j] != r[i] {
				j++
			}
			if j >= len(r) {
				return fmt.Errorf("%q sin cerrar en posición %d: %q", r[i], i, string(r[max(0, i-15):min(len(r), i+15)]))
			}
			i = j
		case '[':
			j := i + 1
			for j < len(r) && r[j] != ']' {
				j++
			}
			if j >= len(r) {
				return fmt.Errorf("[ sin cerrar en posición %d", i)
			}
			i = j
		}
	}
	return nil
}

// Telegram falso: valida cada mensaje como lo haría el API y guarda los que "llegan".
type telegramFalso struct {
	enviados []tgbotapi.MessageConfig
	errores  []string
}

func (tf *telegramFalso) send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	msg, ok := c.(tgbotapi.MessageConfig)
	if !ok {
		return tgbotapi.Message{}, nil
	}
	if msg.ParseMode == "Markdown" {
		if err := validarMarkdownLegacy(msg.Text); err != nil {
			tf.errores = append(tf.errores, err.Error()+" en: "+msg.Text)
			return tgbotapi.Message{}, errors.New("Bad Request: can't parse entities: " + err.Error())
		}
	}
	tf.enviados = append(tf.enviados, msg)
	return tgbotapi.Message{}, nil
}

func (tf *telegramFalso) ultimo(t *testing.T) tgbotapi.MessageConfig {
	t.Helper()
	if len(tf.enviados) == 0 {
		t.Fatal("el bot no envió ningún mensaje")
	}
	return tf.enviados[len(tf.enviados)-1]
}

// textoDesde junta los mensajes enviados a partir del índice n.
func (tf *telegramFalso) textoDesde(n int) string {
	var sb strings.Builder
	for _, m := range tf.enviados[n:] {
		sb.WriteString(m.Text)
		sb.WriteString("\n---\n")
	}
	return sb.String()
}

func botonesDe(m tgbotapi.MessageConfig) []string {
	teclado, ok := m.ReplyMarkup.(tgbotapi.InlineKeyboardMarkup)
	if !ok {
		return nil
	}
	var datos []string
	for _, fila := range teclado.InlineKeyboard {
		for _, b := range fila {
			if b.CallbackData != nil {
				datos = append(datos, *b.CallbackData)
			}
		}
	}
	return datos
}

type fabricaFalsa struct {
	onb *services.OnboardingService
	fac *services.FacturacionService
}

func (f fabricaFalsa) GetOrCreateTenantServicesByChatID(int64) (*services.FacturacionService, *services.OnboardingService, int64, error) {
	return f.fac, f.onb, 1, nil
}

type extractorFalso struct{ texto string }

func (e extractorFalso) ExtraerTexto([]byte) (string, error) { return e.texto, nil }

const constanciaFalsa = `CÉDULA DE IDENTIFICACIÓN FISCAL
EIM2405255A1Registro Federal de ContribuyentesEJEMPLO LONAS E IMPRESOS RCNombre, denominación o razón social
CONSTANCIA DE SITUACIÓN FISCAL
RFC:EIM2405255A1Denominación/RazónSocial:EJEMPLOLONASEIMPRESOSRCRégimenCapital:SAS
CódigoPostal:52140TipodeVialidad:CALLE
Regímenes:
Fecha FinRégimen Simplificado de Confianza25/05/2024
Obligaciones:`

func nuevoEscenario(t *testing.T) (*Bot, *telegramFalso, *services.OnboardingService) {
	t.Helper()
	tf := &telegramFalso{}
	onb := services.NewOnboardingService(1, services.NewMockUsuarioEmisorRepository(), services.NewMockRFCEmisorRepository(),
		services.NewMockTelegramService(), services.NewMockDriveService(true), services.NewMockSheetsService(true),
		services.NewMockLLMService())
	onb.SetExtractorPDF(extractorFalso{texto: constanciaFalsa})
	b := &Bot{
		estadosUsuarios:       make(map[int64]EstadoUsuario),
		datosUsuario:          make(map[int64]map[string]string),
		comercioPendiente:     make(map[int64]string),
		chatIDsAutorizados:    map[int64]bool{chatPrueba: true},
		rateLimiter:           NewRateLimiter(1000, time.Minute),
		captchaPendiente:      make(map[int64]*captchaPendienteData),
		rfcSeleccionPendiente: make(map[int64]*rfcSeleccionPendienteData),
		sendFn:                tf.send,
		factory:               fabricaFalsa{onb: onb},
	}
	return b, tf, onb
}

func (b *Bot) pruebaTexto(onb *services.OnboardingService, texto string) {
	b.manejarTexto(&tgbotapi.Message{Chat: &tgbotapi.Chat{ID: chatPrueba}, Text: texto}, nil, onb, 1)
}

func (b *Bot) pruebaBoton(data string) {
	b.manejarCallback(&tgbotapi.CallbackQuery{ID: "1", Data: data,
		Message: &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: chatPrueba}}})
}

func contiene(t *testing.T, texto, esperado string) {
	t.Helper()
	if !strings.Contains(texto, esperado) {
		t.Errorf("se esperaba %q en:\n%s", esperado, texto)
	}
}

// Reproduce lo reportado: tocar "Configurar", mandar la constancia y escribir "qué sigue?"
// daba "RFC inválido"; luego "Facturar" mandaba a /privacidad, que no llegaba.
func TestFlujo_ConstanciaYPrivacidad(t *testing.T) {
	b, tf, onb := nuevoEscenario(t)

	b.cmdStart(chatPrueba, onb)
	contiene(t, tf.ultimo(t).Text, "Paso 1 de 3")

	b.pruebaBoton("btn_cfg_manual") // el usuario empieza a capturar...
	contiene(t, tf.ultimo(t).Text, "RFC")

	b.procesarConstancia(chatPrueba, []byte("%PDF"), onb) // ...pero manda la constancia
	ultimo := tf.ultimo(t)
	contiene(t, ultimo.Text, "EIM2405255A1")
	contiene(t, ultimo.Text, "EJEMPLO LONAS E IMPRESOS RC")
	if b.getEstadoUsuario(chatPrueba) == EstadoEsperaRFC {
		t.Fatal("tras guardar la constancia el bot sigue esperando un RFC escrito")
	}

	n := len(tf.enviados)
	b.pruebaTexto(onb, "qué sigue?")
	if txt := tf.textoDesde(n); strings.Contains(txt, "RFC no es válido") || strings.Contains(txt, "RFC inválido") {
		t.Fatalf("'qué sigue?' se tomó como RFC:\n%s", txt)
	}

	b.pruebaBoton("btn_cfg_continuar")
	contiene(t, tf.ultimo(t).Text, "Paso 2 de 3")
	b.pruebaBoton("btn_cfg_omitir_correo")
	privacidad := tf.ultimo(t)
	contiene(t, privacidad.Text, "Paso 3 de 3")
	if !strings.Contains(strings.Join(botonesDe(privacidad), ","), "btn_aceptar_privacidad") {
		t.Fatal("el aviso de privacidad no trae botón para aceptar")
	}

	n = len(tf.enviados)
	b.pruebaBoton("btn_facturar") // intentar facturar antes de aceptar retoma el asistente
	contiene(t, tf.textoDesde(n), "Aviso de privacidad")

	b.pruebaBoton("btn_aceptar_privacidad")
	contiene(t, tf.ultimo(t).Text, "Listo")
	if pasoPendiente(onb) != pasoListo {
		t.Fatal("la configuración no quedó completa")
	}

	// Una sola vez: /start ya muestra el menú, no el asistente
	b.cmdStart(chatPrueba, onb)
	contiene(t, tf.ultimo(t).Text, "Selecciona una opción")

	if len(tf.errores) > 0 {
		t.Errorf("Telegram habría rechazado mensajes:\n%s", strings.Join(tf.errores, "\n"))
	}
}

func TestFlujo_CapturaManualCompleta(t *testing.T) {
	b, tf, onb := nuevoEscenario(t)

	b.pruebaBoton("btn_cfg_manual")
	b.pruebaTexto(onb, "qué pongo aquí?") // pregunta, no RFC: recuerda el paso sin error
	contiene(t, tf.ultimo(t).Text, "Estoy esperando tu *RFC*")
	b.pruebaTexto(onb, "pegj800101ab2") // minúsculas aceptadas
	contiene(t, tf.ultimo(t).Text, "2 de 4")
	b.pruebaTexto(onb, "Juan Pérez García")
	contiene(t, tf.ultimo(t).Text, "3 de 4")
	b.pruebaBoton("btn_regimen_612")
	contiene(t, tf.ultimo(t).Text, "4 de 4")
	b.pruebaTexto(onb, "123")
	contiene(t, tf.ultimo(t).Text, "5 dígitos")
	b.pruebaTexto(onb, "44100")
	contiene(t, tf.ultimo(t).Text, "PEGJ800101AB2")
	b.pruebaBoton("btn_cfg_continuar")
	b.pruebaTexto(onb, "juan@correo.mx")
	contiene(t, tf.ultimo(t).Text, "Paso 3 de 3")
	b.pruebaBoton("btn_aceptar_privacidad")

	u, _ := onb.ObtenerUsuarioEmisor()
	if u.RFC != "PEGJ800101AB2" || u.RegimenFiscal != "612" || u.CodigoPostal != "44100" || u.Correo != "juan@correo.mx" || !u.ConsentimientoPrivacidad {
		t.Errorf("datos guardados inesperados: %+v", u)
	}
	if len(tf.errores) > 0 {
		t.Errorf("Telegram habría rechazado mensajes:\n%s", strings.Join(tf.errores, "\n"))
	}
}

// Retoma donde se quedó aunque el bot se reinicie (el paso sale de la base, no de memoria).
func TestFlujo_RetomaTrasReinicio(t *testing.T) {
	b, tf, onb := nuevoEscenario(t)
	b.procesarConstancia(chatPrueba, []byte("%PDF"), onb)

	b.estadosUsuarios = make(map[int64]EstadoUsuario) // simula reinicio
	b.cmdStart(chatPrueba, onb)
	contiene(t, tf.ultimo(t).Text, "Aviso de privacidad")
}

// Todos los mensajes fijos del bot deben ser Markdown válido para Telegram.
func TestMensajes_MarkdownValido(t *testing.T) {
	b, tf, onb := nuevoEscenario(t)
	b.enviarMenuPrincipal(chatPrueba)
	b.cmdAyuda(chatPrueba)
	b.cmdPrivacidad(chatPrueba, onb)
	b.pedirDatosFiscales(chatPrueba, true)
	b.pedirRFC(chatPrueba, onb, 1, chatPrueba)
	b.pedirNombre(chatPrueba, onb, 1, chatPrueba)
	b.pedirRegimen(chatPrueba, onb, 1, chatPrueba)
	b.pedirCP(chatPrueba, onb, 1, chatPrueba)
	b.pedirCorreo(chatPrueba, onb, 1, chatPrueba)
	b.configuracionLista(chatPrueba)
	if len(tf.errores) > 0 {
		t.Errorf("Telegram habría rechazado mensajes:\n%s", strings.Join(tf.errores, "\n"))
	}
}

func TestProtegerMarkdown(t *testing.T) {
	got := protegerMarkdown("Usa /mis_datos o /borrar_cuenta. *Negrita* y /start.")
	if got != `Usa /mis\_datos o /borrar\_cuenta. *Negrita* y /start.` {
		t.Errorf("protegerMarkdown = %q", got)
	}
	if err := validarMarkdownLegacy("Usa /mis_datos o /borrar_cuenta y /aceptar_privacidad"); err == nil {
		t.Error("el validador debería detectar el caso que rompía /privacidad")
	}
}

// Si un dato del usuario rompe el Markdown, el mensaje se reenvía como texto plano.
func TestEnviarTexto_ReintentaSinFormato(t *testing.T) {
	b, tf, _ := nuevoEscenario(t)
	if err := b.EnviarMensaje(chatPrueba, "Nombre: MI_EMPRESA"); err != nil {
		t.Fatal(err)
	}
	m := tf.ultimo(t)
	if m.ParseMode != "" || m.Text != "Nombre: MI_EMPRESA" {
		t.Errorf("no se reenvió como texto plano: %+v", m)
	}
}

// Comercio nuevo: el bot propone el portal impreso en el ticket y el botón avanza al paso de
// credenciales del portal.
func TestComercioNuevo_ProponePortalDelTicket(t *testing.T) {
	b, tf, onb := nuevoEscenario(t)
	usuarios := services.NewMockUsuarioEmisorRepository()
	usuarios.GuardarUsuarioEmisor(&domain.UsuarioEmisor{TenantID: 1, RFC: "LIR2405255F9", Nombre: "LONAS E IMPRESOS RC",
		RegimenFiscal: "626", CodigoPostal: "52167", Configurado: true, ConsentimientoPrivacidad: true, Plan: "gratis", CuotaRestante: 3})
	llm := services.NewMockLLMService()
	llm.SetDatosTicket(map[string]interface{}{
		"comercio": "OXXO", "total": "$89.00", "fecha": "15/12/2026", "folio": "123",
		"instrucciones_facturacion": "Factura en www.oxxo.com/facturacion",
	})
	fac := services.NewFacturacionService(1, services.NewMockFacturaRepository(), services.NewMockComercioRepository(), usuarios, nil,
		services.NewMockTelegramService(), services.NewMockDriveService(false), services.NewMockSheetsService(false),
		services.NewMockCorreoService(), services.NewMockPlaywrightService(), llm, nil)
	b.factory = fabricaFalsa{onb: onb, fac: fac}

	if err := fac.ProcesarTicket(chatPrueba, []byte("foto")); err != nil {
		t.Fatal(err)
	}
	b.despuesDeProcesarTicket(chatPrueba, fac)
	msg := tf.ultimo(t)
	contiene(t, msg.Text, "https://www.oxxo.com/facturacion")
	if !strings.Contains(strings.Join(botonesDe(msg), ","), "btn_portal_ticket") {
		t.Fatal("falta el botón para usar el portal del ticket")
	}

	b.pruebaBoton("btn_portal_ticket")
	contiene(t, tf.ultimo(t).Text, "Portal registrado: https://www.oxxo.com/facturacion")
	if len(tf.errores) > 0 {
		t.Errorf("Telegram habría rechazado mensajes:\n%s", strings.Join(tf.errores, "\n"))
	}
}
