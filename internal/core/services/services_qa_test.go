package services

import (
	"errors"
	"testing"
	"time"

	"asistente-facturacion/internal/core/domain"
)

func TestFacturacionService_ProcesarTicket_UsuarioNoConfigurado(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockLlm := NewMockLLMService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository() // no configurado
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.ProcesarTicket(12345, []byte("ticket-foto"))
	if err == nil {
		t.Fatal("esperaba error: usuario no configurado")
	}
	if mockTelegram.ContarMensajes() == 0 {
		t.Fatal("esperaba mensaje de Telegram avisando que debe configurarse")
	}
}

func TestFacturacionService_ProcesarTicket_LLMFalla(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockLlm := NewMockLLMService()
	mockLlm.SetExtraerErr(errors.New("ollama caído"))
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockUsuarioRepo.GuardarUsuarioEmisor(&domain.UsuarioEmisor{RFC: "XEXX010101000", Nombre: "Juan", Configurado: true, ConsentimientoPrivacidad: true})
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.ProcesarTicket(12345, []byte("ticket-foto"))
	if err == nil {
		t.Fatal("esperaba error: LLM falló")
	}
}

func TestFacturacionService_ProcesarTicket_DatosIncompletos(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockLlm := NewMockLLMService()
	mockLlm.SetDatosTicket(map[string]interface{}{
		"comercio": "Tienda",
		// faltan rfc_receptor, nombre_receptor, monto, fecha
	})
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockUsuarioRepo.GuardarUsuarioEmisor(&domain.UsuarioEmisor{RFC: "XEXX010101000", Nombre: "Juan", Configurado: true, ConsentimientoPrivacidad: true})
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.ProcesarTicket(12345, []byte("ticket-foto"))
	if err == nil {
		t.Fatal("esperaba error: datos incompletos")
	}
	if mockTelegram.ContarMensajes() == 0 {
		t.Fatal("esperaba mensaje pidiendo datos faltantes")
	}
}

func TestFacturacionService_ProcesarTicket_ComercioNuevo(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockLlm := NewMockLLMService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockComercioRepo.obtenerNotFound = true // simula comercio no encontrado
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockUsuarioRepo.GuardarUsuarioEmisor(&domain.UsuarioEmisor{RFC: "XEXX010101000", Nombre: "Juan", Configurado: true, ConsentimientoPrivacidad: true})
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.ProcesarTicket(12345, []byte("ticket-foto"))
	if err != nil {
		t.Fatalf("no esperaba error para comercio nuevo: %v", err)
	}
	facturas, _ := mockRepo.ListarFacturasPorEstado(domain.EstadoEsperando, 0)
	if len(facturas) != 1 {
		t.Fatalf("esperaba 1 factura en ESPERANDO_USUARIO, obtuve %d", len(facturas))
	}
	// El bot pide (o propone) el portal; el servicio deja el comercio detectado para eso
	if c := svc.ObtenerComercioDetectado(); c == nil || c.Nombre != "Tienda Prueba" {
		t.Fatalf("esperaba el comercio nuevo detectado, obtuve %+v", c)
	}
}

func TestFacturacionService_ProcesarTicket_FlujoExitoso(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockLlm := NewMockLLMService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockComercioRepo.GuardarComercio(&domain.Comercio{
		Nombre:             "Tienda Prueba",
		PortalURL:          "https://tiendaprueba.com.mx/facturacion",
		RequiereCredencial: false,
	})
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockUsuarioRepo.GuardarUsuarioEmisor(&domain.UsuarioEmisor{RFC: "XEXX010101000", Nombre: "Juan", Configurado: true, ConsentimientoPrivacidad: true})
	mockDrive := NewMockDriveService(true)
	mockSheets := NewMockSheetsService(true)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()
	mockPlaywright.SetResultado([]byte("<xml>factura</xml>"), []byte("%PDF-1.4 factura"), nil)

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.ProcesarTicket(12345, []byte("ticket-foto"))
	if err != nil {
		t.Fatalf("no esperaba error en flujo exitoso: %v", err)
	}
	facturas, _ := mockRepo.ListarFacturasPorEstado(domain.EstadoCompletada, 0)
	if len(facturas) != 1 {
		t.Fatalf("esperaba 1 factura COMPLETADA, obtuve %d", len(facturas))
	}
	if len(mockDrive.archivosSubidos) != 2 {
		t.Fatalf("esperaba 2 archivos subidos a Drive (XML+PDF), obtuve %d", len(mockDrive.archivosSubidos))
	}
	if len(mockSheets.filasRegistradas) != 1 {
		t.Fatalf("esperaba 1 fila en Sheets, obtuve %d", len(mockSheets.filasRegistradas))
	}
	if mockTelegram.ContarMensajes() == 0 {
		t.Fatal("esperaba mensaje de confirmación por Telegram")
	}
}

func TestFacturacionService_ProcesarTicket_PlaywrightFallaTras2Reintentos(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockLlm := NewMockLLMService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockComercioRepo.GuardarComercio(&domain.Comercio{
		Nombre:             "Tienda Prueba",
		PortalURL:          "https://tiendaprueba.com.mx/facturacion",
		RequiereCredencial: false,
	})
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockUsuarioRepo.GuardarUsuarioEmisor(&domain.UsuarioEmisor{RFC: "XEXX010101000", Nombre: "Juan", Configurado: true, ConsentimientoPrivacidad: true})
	mockDrive := NewMockDriveService(true)
	mockSheets := NewMockSheetsService(true)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()
	mockPlaywright.SetResultado(nil, nil, errors.New("portal no responde"))

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.ProcesarTicket(12345, []byte("ticket-foto"))
	if err == nil {
		t.Fatal("esperaba error tras 2 reintentos fallidos")
	}
	facturas, _ := mockRepo.ListarFacturasPorEstado(domain.EstadoFallida, 0)
	if len(facturas) != 1 {
		t.Fatalf("esperaba 1 factura FALLIDA, obtuve %d", len(facturas))
	}
}

func TestFacturacionService_EnviarSolicitudCorreo_SinCorreo(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockUsuarioRepo.GuardarUsuarioEmisor(&domain.UsuarioEmisor{RFC: "XEXX010101000", Nombre: "Juan", Configurado: true, ConsentimientoPrivacidad: true})
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()
	mockLlm := NewMockLLMService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.EnviarSolicitudCorreo(12345, "Tienda X", "", "XEXX010101000", "Juan", 100.0, "2026-12-10")
	if err == nil {
		t.Fatal("esperaba error: comercio sin correo")
	}
}

func TestFacturacionService_EnviarSolicitudCorreo_Exitoso(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockUsuarioRepo.GuardarUsuarioEmisor(&domain.UsuarioEmisor{RFC: "XEXX010101000", Nombre: "Juan", Configurado: true, ConsentimientoPrivacidad: true})
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()
	mockLlm := NewMockLLMService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	err := svc.EnviarSolicitudCorreo(12345, "Tienda X", "tienda@email.com", "XEXX010101000", "Juan Emisor", 100.0, "2026-12-10")
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if len(mockSmtp.solicitudesEnviadas) != 1 {
		t.Fatalf("esperaba 1 solicitud de correo, obtuve %d", len(mockSmtp.solicitudesEnviadas))
	}
	if mockSmtp.solicitudesEnviadas[0].destinatario != "tienda@email.com" {
		t.Fatalf("destinatario incorrecto: %s", mockSmtp.solicitudesEnviadas[0].destinatario)
	}
}

func TestFacturacionService_GenerarReporteDiario_SinFacturas(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()
	mockLlm := NewMockLLMService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	fecha := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	reporte, err := svc.GenerarReporteDiario(12345, fecha)
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if reporte != "No hay facturas nuevas para reportar hoy." {
		t.Fatalf("reporte inesperado: %s", reporte)
	}
}

func TestFacturacionService_GenerarReporteDiario_ConFacturas(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockRepo := NewMockFacturaRepository()
	mockComercioRepo := NewMockComercioRepository()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockSmtp := NewMockCorreoService()
	mockPlaywright := NewMockPlaywrightService()
	mockLlm := NewMockLLMService()

	svc := NewFacturacionService(0, mockRepo, mockComercioRepo, mockUsuarioRepo, nil,
		mockTelegram, mockDrive, mockSheets, mockSmtp, mockPlaywright, mockLlm, nil)

	fecha := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

	f1 := &domain.Factura{Comercio: "Walmart", RFCReceptor: "XEXX010101000", Monto: 100.0, Estado: domain.EstadoCompletada, FechaCreacion: fecha}
	f2 := &domain.Factura{Comercio: "Soriana", RFCReceptor: "XEXX010101000", Monto: 200.0, Estado: domain.EstadoPendiente, FechaCreacion: fecha}
	f3 := &domain.Factura{Comercio: "Chedraui", RFCReceptor: "XEXX010101000", Monto: 50.0, Estado: domain.EstadoFallida, FechaCreacion: fecha}

	mockRepo.GuardarFactura(f1)
	mockRepo.GuardarFactura(f2)
	mockRepo.GuardarFactura(f3)

	_, err := svc.GenerarReporteDiario(12345, fecha)
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if mockTelegram.ContarMensajes() == 0 {
		t.Fatal("esperaba reporte enviado por Telegram")
	}
	if len(mockTelegram.ObtenerMensajesEnviados()) == 0 {
		t.Fatal("esperaba al menos un mensaje de Telegram con el reporte")
	}
	ultimo := mockTelegram.ObtenerMensajesEnviados()[len(mockTelegram.ObtenerMensajesEnviados())-1].texto
	if !contains(ultimo, "Reporte Ejecutivo Diario") {
		t.Fatalf("reporte no contiene encabezado: %s", ultimo)
	}
	if !contains(ultimo, "Walmart") || !contains(ultimo, "Soriana") || !contains(ultimo, "Chedraui") {
		t.Fatalf("reporte no contiene comercios: %s", ultimo)
	}
}

func TestOnboardingService_ConfigurarUsuarioEmisor_Valido(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockLlm := NewMockLLMService()

	svc := NewOnboardingService(0, mockUsuarioRepo, nil, mockTelegram, mockDrive, mockSheets, mockLlm)

	err := svc.ConfigurarUsuarioEmisor("XEXX010101000", "Juan Perez", "601", "06500", "juan@email.com", 12345)
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if !mockUsuarioRepo.ExisteUsuarioEmisor(0) {
		t.Fatal("esperaba que el usuario exista después de guardar")
	}
	u, _ := mockUsuarioRepo.ObtenerUsuarioEmisor(0)
	if !u.Configurado {
		t.Fatal("esperaba usuario configurado")
	}
	if u.RFC != "XEXX010101000" {
		t.Fatalf("RFC incorrecto: %s", u.RFC)
	}
}

func TestOnboardingService_ConfigurarUsuarioEmisor_RFCInvalido(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockLlm := NewMockLLMService()

	svc := NewOnboardingService(0, mockUsuarioRepo, nil, mockTelegram, mockDrive, mockSheets, mockLlm)

	rfcsInvalidos := []string{"", "ABC", "1234567890123", "lowercase123XYZ", "ABCD123456XY!"}
	for _, rfc := range rfcsInvalidos {
		err := svc.ConfigurarUsuarioEmisor(rfc, "Nombre", "601", "06500", "correo@email.com", 12345)
		if err == nil {
			t.Fatalf("esperaba error para RFC inválido: %s", rfc)
		}
	}
}

func TestOnboardingService_ConfigurarUsuarioEmisor_CPInvalido(t *testing.T) {
	mockTelegram := NewMockTelegramService()
	mockUsuarioRepo := NewMockUsuarioEmisorRepository()
	mockDrive := NewMockDriveService(false)
	mockSheets := NewMockSheetsService(false)
	mockLlm := NewMockLLMService()

	svc := NewOnboardingService(0, mockUsuarioRepo, nil, mockTelegram, mockDrive, mockSheets, mockLlm)

	cpsInvalidos := []string{"", "1234", "123456", "abcde", "12a45"}
	for _, cp := range cpsInvalidos {
		err := svc.ConfigurarUsuarioEmisor("XEXX010101000", "Nombre", "601", cp, "correo@email.com", 12345)
		if err == nil {
			t.Fatalf("esperaba error para CP inválido: %s", cp)
		}
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
