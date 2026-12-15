package services

import (
	"errors"
	"testing"

	"asistente-facturacion/internal/core/domain"
)

// Respuesta "sucia" típica de llava: textos marcadores, total con signo y comas, fecha en formato
// mexicano, folio como número y datos del receptor inventados (que deben ignorarse).
var respuestaLlavaSucia = map[string]interface{}{
	"comercio":                  "OXXO",
	"rfc_receptor":              "VACIO",
	"nombre_receptor":           "N/A",
	"rfc_comercio":              "cco8605231n4",
	"instrucciones_facturacion": "Factura en www.oxxo.com/facturacion con tu folio dentro del mes.",
	"folio":                     float64(4581237),
	"codigo_facturacion":        "VACIO",
	"sucursal":                  "Metepec Centro",
	"fecha":                     "15/12/2026",
	"total":                     "$1,234.50",
	"forma_pago":                "Tarjeta de débito",
}

func TestNormalizarDatosTicket_RespuestaSucia(t *testing.T) {
	d := NormalizarDatosTicket(respuestaLlavaSucia)

	if d.Comercio != "OXXO" || d.Total != 1234.50 || d.Fecha.Format("2006-01-02") != "2026-12-15" {
		t.Errorf("comercio/total/fecha inesperados: %+v", d)
	}
	if d.Folio != "4581237" {
		t.Errorf("Folio = %q (un número debe pasar a texto sin decimales)", d.Folio)
	}
	if d.CodigoFacturacion != "" {
		t.Errorf("'VACIO' debe quedar vacío, quedó %q", d.CodigoFacturacion)
	}
	if d.RFCComercio != "CCO8605231N4" {
		t.Errorf("RFCComercio = %q", d.RFCComercio)
	}
	if d.PortalFacturacion != "https://www.oxxo.com/facturacion" {
		t.Errorf("el portal debe salir de las instrucciones del ticket: %q", d.PortalFacturacion)
	}
	if f := d.Faltantes(); len(f) != 0 {
		t.Errorf("no deberían faltar datos: %v", f)
	}
}

// Ningún tipo inesperado debe detener el proceso (antes un .(float64) o .(bool) tumbaba el bot).
func TestNormalizarDatosTicket_TiposRarosNoTruenan(t *testing.T) {
	casos := []map[string]interface{}{
		nil,
		{},
		{"comercio": 123.0, "total": true, "fecha": 20261215.0, "folio": []interface{}{"A", 1.0}},
		{"comercio": map[string]interface{}{"x": 1}, "monto": "sin dato", "fecha": "ayer"},
	}
	for _, c := range casos {
		d := NormalizarDatosTicket(c)
		if len(d.Faltantes()) == 0 && c != nil && c["total"] == true {
			t.Errorf("un total no numérico no debería ser válido: %+v", d)
		}
	}
}

func TestUsoCFDIParaRegimen(t *testing.T) {
	casos := map[string]string{"626": "G03", "612": "G03", "601": "G03", "605": "S01", "616": "S01", "": "S01"}
	for regimen, esperado := range casos {
		if got := UsoCFDIParaRegimen(regimen); got != esperado {
			t.Errorf("UsoCFDIParaRegimen(%q) = %q, esperado %q", regimen, got, esperado)
		}
	}
}

func TestPrevalidarReceptor_MatrizPorClave(t *testing.T) {
	s := &FacturacionService{}
	if err := s.prevalidarReceptor(map[string]interface{}{"rfc_receptor": "XEXX010101000", "regimen_receptor": "605", "uso_cfdi": "G03"}); err == nil {
		t.Error("G03 no es válido para 605 (sueldos y salarios)")
	}
	if err := s.prevalidarReceptor(map[string]interface{}{"rfc_receptor": "LIR2405255F9", "regimen_receptor": "626", "uso_cfdi": "G03", "cp_receptor": "52167"}); err != nil {
		t.Errorf("626 + G03 es válido: %v", err)
	}
}

func TestExtraerIDGoogle(t *testing.T) {
	casos := map[string]string{
		"https://drive.google.com/drive/folders/1uM4WJuf_xnDY6iBp-S0dda7iKZwGqnqs": "1uM4WJuf_xnDY6iBp-S0dda7iKZwGqnqs",
		"https://drive.google.com/drive/u/0/folders/1abcDEFghiJKL?usp=sharing":     "1abcDEFghiJKL",
		"https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOp/edit#gid=0":      "1AbCdEfGhIjKlMnOp",
		"1uM4WJuf_xnDY6iBp": "1uM4WJuf_xnDY6iBp",
	}
	for entrada, esperado := range casos {
		if got := ExtraerIDGoogle(entrada); got != esperado {
			t.Errorf("ExtraerIDGoogle(%q) = %q, esperado %q", entrada, got, esperado)
		}
	}
}

func nuevoServicioTicket(t *testing.T, datosLLM map[string]interface{}) (*FacturacionService, *MockFacturaRepository, *MockTelegramService) {
	t.Helper()
	tg := NewMockTelegramService()
	llm := NewMockLLMService()
	llm.SetDatosTicket(datosLLM)
	repo := NewMockFacturaRepository()
	comercios := NewMockComercioRepository()
	comercios.obtenerNotFound = true
	usuarios := NewMockUsuarioEmisorRepository()
	usuarios.GuardarUsuarioEmisor(&domain.UsuarioEmisor{
		TenantID: 1, RFC: "LIR2405255F9", Nombre: "LONAS E IMPRESOS RC", RegimenFiscal: "626",
		CodigoPostal: "52167", Correo: "usuario@correo.mx", Configurado: true, ConsentimientoPrivacidad: true,
		Plan: "gratis", CuotaRestante: 3,
	})
	svc := NewFacturacionService(1, repo, comercios, usuarios, nil, tg, NewMockDriveService(false),
		NewMockSheetsService(false), NewMockCorreoService(), NewMockPlaywrightService(), llm, nil)
	return svc, repo, tg
}

// Reproduce el error reportado: llava escribió "VACIO" como RFC del receptor y el ticket se
// rechazaba. El receptor es el usuario: sus datos salen de su cuenta.
func TestProcesarTicket_ReceptorDesdeLaCuenta(t *testing.T) {
	svc, repo, _ := nuevoServicioTicket(t, respuestaLlavaSucia)

	if err := svc.ProcesarTicket(12345, []byte("foto")); err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	facturas, _ := repo.ListarFacturasPorEstado(domain.EstadoEsperando, 1)
	if len(facturas) != 1 {
		t.Fatalf("esperaba 1 factura esperando el portal, obtuve %d", len(facturas))
	}
	f := facturas[0]
	if f.RFCReceptor != "LIR2405255F9" || f.NombreReceptor != "LONAS E IMPRESOS RC" || f.UsoCFDI != "G03" {
		t.Errorf("receptor/uso CFDI inesperados: %+v", f)
	}
	if f.Monto != 1234.50 || f.FolioTicket != "4581237" || f.Sucursal != "Metepec Centro" || f.Fecha.Format("2006-01-02") != "2026-12-15" {
		t.Errorf("datos del ticket inesperados: %+v", f)
	}
	if c := svc.ObtenerComercioDetectado(); c == nil || c.PortalURL != "https://www.oxxo.com/facturacion" {
		t.Errorf("debe proponerse el portal impreso en el ticket: %+v", c)
	}

	campos := svc.camposPortal(f)
	if campos["rfc_receptor"] != "LIR2405255F9" || campos["total"] != "1234.50" || campos["folio"] != "4581237" ||
		campos["cp_receptor"] != "52167" || campos["regimen_receptor"] != "626" {
		t.Errorf("campos para el portal inesperados: %v", campos)
	}
}

func TestProcesarTicket_IlegibleAvisaSinError(t *testing.T) {
	svc, _, tg := nuevoServicioTicket(t, map[string]interface{}{"comercio": "VACIO", "total": "N/A", "fecha": true})

	err := svc.ProcesarTicket(12345, []byte("foto"))
	if !errors.Is(err, ErrUsuarioNotificado) {
		t.Fatalf("esperaba ErrUsuarioNotificado, obtuve %v", err)
	}
	if tg.ContarMensajes() == 0 {
		t.Fatal("el usuario debe recibir qué datos no se pudieron leer")
	}
}

func TestNormalizarDatosTicket_ClavesConAcento(t *testing.T) {
	d := NormalizarDatosTicket(map[string]interface{}{"comercio": "X", "total": 1.0, "fecha": "2026-12-15",
		"codigo_facturación": "A7K3", "instrucciones_facturación": "Factura en facturacion.x.mx"})
	if d.CodigoFacturacion != "A7K3" || d.PortalFacturacion != "https://facturacion.x.mx" {
		t.Errorf("claves acentuadas no reconocidas: %+v", d)
	}
}
