package telegram

import (
	"strings"
	"testing"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/services"
)

type ocrDePrueba struct{ texto string }

func (o ocrDePrueba) ExtraerTexto([]byte) (string, error) { return o.texto, nil }

const ticketOCR = `TIENDAS EJEMPLO S.A. DE C.V.
RFC: TEJ010101AB1
FECHA: 15/12/2026 HORA: 09:41
TICKET: 4581237  CAJA: 03
TOTAL  89.00
FACTURA EN: facturacion.tiendas_ejemplo.mx
CODIGO DE FACTURACION: A7K3_92QX`

func escenarioTicket(t *testing.T, textoOCR string) (*Bot, *telegramFalso, *services.FacturacionService, *services.MockFacturaRepository) {
	t.Helper()
	b, tf, onb := nuevoEscenario(t)
	usuarios := services.NewMockUsuarioEmisorRepository()
	usuarios.GuardarUsuarioEmisor(&domain.UsuarioEmisor{TenantID: 1, RFC: "LIR2405255F9", Nombre: "LONAS E IMPRESOS RC",
		RegimenFiscal: "626", CodigoPostal: "52167", Configurado: true, ConsentimientoPrivacidad: true, Plan: "gratis", CuotaRestante: 3})
	repo := services.NewMockFacturaRepository()
	fac := services.NewFacturacionService(1, repo, services.NewMockComercioRepository(), usuarios, nil,
		services.NewMockTelegramService(), services.NewMockDriveService(false), services.NewMockSheetsService(false),
		services.NewMockCorreoService(), services.NewMockPlaywrightService(), services.NewMockLLMService(), nil)
	fac.SetLectorTicket(ocrDePrueba{texto: textoOCR}, nil)
	b.factory = fabricaFalsa{onb: onb, fac: fac}
	return b, tf, fac, repo
}

func TestTicket_ResumenCorreccionYConfirmacion(t *testing.T) {
	b, tf, fac, repo := escenarioTicket(t, ticketOCR)

	b.leerYMostrarTicket(chatPrueba, []byte("foto"), fac)
	resumen := tf.ultimo(t)
	for _, esperado := range []string{"TIENDAS EJEMPLO", "15/12/2026", "$89.00", "4581237", "A7K3"} {
		contiene(t, resumen.Text, esperado)
	}
	if !strings.Contains(strings.Join(botonesDe(resumen), ","), "btn_ticket_confirmar") {
		t.Fatal("falta el botón para confirmar")
	}
	if facturas, _ := repo.ListarFacturasPorEstado(domain.EstadoEsperando, 1); len(facturas) != 0 {
		t.Fatal("no se debe pedir la factura antes de confirmar")
	}

	// Corregir el total
	b.pruebaBoton("btn_ticket_corregir")
	b.pruebaBoton("btn_ticket_campo_total")
	contiene(t, tf.ultimo(t).Text, "Total")
	b.pruebaTexto(nil, "abc")
	contiene(t, tf.ultimo(t).Text, "no entendí el total")
	b.pruebaTexto(nil, "$90.50")
	contiene(t, tf.ultimo(t).Text, "$90.50")

	// Confirmar: comercio nuevo, propone el portal del ticket
	b.pruebaBoton("btn_ticket_confirmar")
	contiene(t, tf.ultimo(t).Text, "facturacion.tiendas")
	facturas, _ := repo.ListarFacturasPorEstado(domain.EstadoEsperando, 1)
	if len(facturas) != 1 || facturas[0].Monto != 90.50 || facturas[0].FolioTicket != "4581237" || facturas[0].RFCReceptor != "LIR2405255F9" {
		t.Fatalf("factura inesperada: %+v", facturas)
	}
	if len(tf.errores) > 0 {
		t.Errorf("Telegram habría rechazado mensajes:\n%s", strings.Join(tf.errores, "\n"))
	}
}

// Si falta un dato indispensable no se ofrece confirmar: primero hay que corregirlo.
func TestTicket_SinTotalPideCorregir(t *testing.T) {
	b, tf, fac, _ := escenarioTicket(t, "TIENDA DE PRUEBA\nFECHA: 15/12/2026\nGRACIAS")
	b.leerYMostrarTicket(chatPrueba, []byte("foto"), fac)
	resumen := tf.ultimo(t)
	contiene(t, resumen.Text, "❓")
	if strings.Contains(strings.Join(botonesDe(resumen), ","), "btn_ticket_confirmar") {
		t.Fatal("no debe ofrecer confirmar sin total")
	}
	b.pruebaBoton("btn_ticket_campo_total")
	b.pruebaTexto(nil, "120")
	if !strings.Contains(strings.Join(botonesDe(tf.ultimo(t)), ","), "btn_ticket_confirmar") {
		t.Fatal("con el total corregido debe ofrecer confirmar")
	}
}

func TestTicket_Descartar(t *testing.T) {
	b, tf, fac, _ := escenarioTicket(t, ticketOCR)
	b.leerYMostrarTicket(chatPrueba, []byte("foto"), fac)
	b.pruebaBoton("btn_ticket_cancelar")
	contiene(t, tf.ultimo(t).Text, "descarté")
	b.pruebaBoton("btn_ticket_confirmar")
	contiene(t, tf.ultimo(t).Text, "No tengo ningún ticket pendiente")
}
