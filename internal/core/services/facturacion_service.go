package services

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// FacturacionService implementa el caso de uso de facturación CFDI
type FacturacionService struct {
	facturaRepo   ports.FacturaRepository
	comercioRepo  ports.ComercioRepository
	usuarioRepo   ports.UsuarioEmisorRepository
	telegram      ports.TelegramService
	drive         ports.DriveService
	sheets        ports.SheetsService
	correo        ports.CorreoService
	playwright    ports.PlaywrightService
	llm           ports.LLMService
	usuarioEmisor     *domain.UsuarioEmisor
	comercioDetectado *domain.Comercio // comercio detectado como nuevo, pendiente de configurar
}

// NewFacturacionService crea una instancia del servicio de facturación
func NewFacturacionService(
	facturaRepo ports.FacturaRepository,
	comercioRepo ports.ComercioRepository,
	usuarioRepo ports.UsuarioEmisorRepository,
	tg ports.TelegramService,
	drive ports.DriveService,
	sheets ports.SheetsService,
	correo ports.CorreoService,
	playwright ports.PlaywrightService,
	llm ports.LLMService,
) *FacturacionService {
	return &FacturacionService{
		facturaRepo:  facturaRepo,
		comercioRepo: comercioRepo,
		usuarioRepo:  usuarioRepo,
		telegram:     tg,
		drive:        drive,
		sheets:       sheets,
		correo:       correo,
		playwright:   playwright,
		llm:          llm,
	}
}

// ProcesarTicket ejecuta el flujo completo desde la recepción de un ticket
func (s *FacturacionService) ProcesarTicket(chatID int64, imagen []byte) error {
	// 1. Verificar que el usuario emisor esté configurado
	usuario, err := s.usuarioRepo.ObtenerUsuarioEmisor()
	if err != nil || !usuario.Configurado {
		s.telegram.EnviarMensaje(chatID, "⚠️ Primero completa la configuración inicial: datos fiscales, Google Drive y Google Sheets.")
		return errors.New("usuario emisor no configurado")
	}
	s.usuarioEmisor = usuario

	// 2. Extraer datos del ticket con LLM
	datos, err := s.llm.ExtraerDatosTicket(imagen)
	if err != nil {
		s.telegram.EnviarMensaje(chatID, "❌ No pude leer el ticket. Envía una foto más clara.")
		return err
	}

	// 3. Validar datos críticos
	validos, faltantes := s.validarDatos(datos)
	if !validos {
		msg := "⚠️ Faltan datos del ticket: " + strings.Join(faltantes, ", ") + ". Por favor envía uno legible."
		s.telegram.EnviarMensaje(chatID, msg)
		return errors.New("datos incompletos")
	}

	// 4. Crear factura en estado PENDIENTE
	factura := &domain.Factura{
		Comercio:       datos["comercio"].(string),
		RFCReceptor:    datos["rfc_receptor"].(string),
		NombreReceptor: datos["nombre_receptor"].(string),
		Monto:          datos["monto"].(float64),
		Fecha:          time.Now(),
		Estado:         domain.EstadoPendiente,
		RequiereCorreo: datos["requiere_correo"].(bool),
		CorreoComercio: datos["correo_comercio"].(string),
		FechaCreacion:  time.Now(),
		FechaActualiza: time.Now(),
	}

	if err := s.facturaRepo.GuardarFactura(factura); err != nil {
		log.Printf("Error guardando factura: %v", err)
		return err
	}

		// 5. Consultar catálogo de comercios
	comercio, err := s.comercioRepo.ObtenerComercioPorNombre(factura.Comercio)
	if err != nil {
		// Comercio nuevo: marcar factura como esperando datos del usuario
		factura.Estado = domain.EstadoEsperando
		factura.Notas = "Comercio nuevo: pendiente de proporcionar portal de facturación"
		if err2 := s.facturaRepo.GuardarFactura(factura); err2 != nil {
			return err2
		}

		// Guardar comercio detectado para que el usuario configure el portal
		s.comercioDetectado = &domain.Comercio{
			Nombre: factura.Comercio,
		}

		s.telegram.EnviarMensaje(chatID, "🏪 Comercio nuevo detectado. Por favor, proporciona la URL del portal de facturación de este comercio.")
		return nil // queda esperando respuesta del usuario (HU-06)
	}

	// 6. Navegar portal del comercio
	return s.procesarNavegacion(chatID, factura, comercio)
}

// RegistrarComercioNuevo guarda un comercio aprendido en el catálogo
func (s *FacturacionService) RegistrarComercioNuevo(nombre, portalURL string, requiereCredencial bool, usuario, contrasena, camposFormulario string) error {
	comercio := &domain.Comercio{
		Nombre:             nombre,
		PortalURL:          portalURL,
		RequiereCredencial: requiereCredencial,
		Usuario:            usuario,
		Contrasena:         contrasena,
		CamposFormulario:   camposFormulario,
		AprendidoEn:        time.Now().Format("2006-01-02"),
	}
	return s.comercioRepo.GuardarComercio(comercio)
}

// validarDatos verifica que los datos extraídos del ticket sean mínimamente válidos
// Retorna true si hay datos válidos, junto con la lista de campos faltantes
func (s *FacturacionService) validarDatos(datos map[string]interface{}) (bool, []string) {
	var faltantes []string
	if _, ok := datos["rfc_receptor"]; !ok || datos["rfc_receptor"] == "" {
		faltantes = append(faltantes, "RFC del receptor")
	}
	if _, ok := datos["nombre_receptor"]; !ok || datos["nombre_receptor"] == "" {
		faltantes = append(faltantes, "Nombre del receptor")
	}
	if _, ok := datos["monto"]; !ok {
		faltantes = append(faltantes, "Monto")
	}
	if _, ok := datos["fecha"]; !ok {
		faltantes = append(faltantes, "Fecha")
	}
	if _, ok := datos["comercio"]; !ok || datos["comercio"] == "" {
		faltantes = append(faltantes, "Nombre del comercio")
	}
	return len(faltantes) == 0, faltantes
}

// procesarNavegacion ejecuta la navegación del portal con Playwright y reintentos
func (s *FacturacionService) procesarNavegacion(chatID int64, factura *domain.Factura, comercio *domain.Comercio) error {
	campos := map[string]string{
		"rfc_receptor":    factura.RFCReceptor,
		"nombre_receptor": factura.NombreReceptor,
		"monto":           "",
		"rfc_emisor":      s.usuarioEmisor.RFC,
		"nombre_emisor":   s.usuarioEmisor.Nombre,
	}

	for intento := 1; intento <= 2; intento++ {
		xml, pdf, err := s.playwright.NavegarPortal(comercio.PortalURL, campos)
		if err == nil && xml != nil && pdf != nil {
			// Éxito: descargar, guardar en Drive y Sheets
			return s.finalizarFactura(chatID, factura, comercio, xml, pdf)
		}
		log.Printf("Intento %d falló para comercio %s: %v", intento, comercio.Nombre, err)
		factura.Reintentos = intento
	}

	// Falló tras 2 reintentos: notificar al usuario
	s.telegram.EnviarMensaje(chatID, "❌ No se pudo facturar tras 2 intentos. Revisa manualmente el portal del comercio.")
	s.facturaRepo.ActualizarEstadoFactura(factura.ID, domain.EstadoFallida)
	return errors.New("fallo tras 2 reintentos")
}

// finalizarFactura guarda XML/PDF en Drive, registra en Sheets y notifica al usuario
func (s *FacturacionService) finalizarFactura(chatID int64, factura *domain.Factura, comercio *domain.Comercio, xml []byte, pdf []byte) error {
	// Subir a Google Drive
	linkXML, err := s.drive.SubirArchivo(factura.Comercio+"_"+factura.Fecha.Format("2006-01-02")+"_"+factura.RFCReceptor+".xml", xml, "")
	if err != nil {
		log.Printf("Error subiendo XML a Drive: %v", err)
		return err
	}
	linkPDF, err := s.drive.SubirArchivo(factura.Comercio+"_"+factura.Fecha.Format("2006-01-02")+"_"+factura.RFCReceptor+".pdf", pdf, "")
	if err != nil {
		log.Printf("Error subiendo PDF a Drive: %v", err)
		return err
	}

	// Registrar en Google Sheets
	fila := []interface{}{
		factura.Fecha.Format("2006-01-02"),
		factura.Comercio,
		factura.RFCReceptor,
		factura.Monto,
		"COMPLETADA",
		linkXML,
		linkPDF,
	}
	if err := s.sheets.RegistrarFila(fila); err != nil {
		log.Printf("Error registrando en Sheets: %v", err)
		return err
	}

	// Actualizar estado en SQLite
	s.facturaRepo.ActualizarEstadoFactura(factura.ID, domain.EstadoCompletada)

	// Notificar al usuario por Telegram
	s.telegram.EnviarMensaje(chatID, "✅ Factura CFDI generada correctamente: "+factura.Comercio+" - $"+formatMonto(factura.Monto))
	return nil
}

// ObtenerComercioDetectado retorna el comercio detectado como nuevo, si existe
func (s *FacturacionService) ObtenerComercioDetectado() *domain.Comercio {
	return s.comercioDetectado
}

// ContinuarFacturacionComercioNuevo registra el comercio en el catálogo y continúa la facturación
// implementa HU-05 (catálogo de comercios) y HU-06 (credenciales de comercio nuevo)
func (s *FacturacionService) ContinuarFacturacionComercioNuevo(chatID int64, nombreComercio string, portalURL string, requiereCredencial bool, usuario string, contrasena string, camposFormulario string) error {
	// 1. Registrar el comercio en el catálogo (HU-05)
	comercio := &domain.Comercio{
		Nombre:             nombreComercio,
		PortalURL:          portalURL,
		RequiereCredencial: requiereCredencial,
		Usuario:            usuario,
		Contrasena:         contrasena,
		CamposFormulario:   camposFormulario,
		AprendidoEn:        time.Now().Format("2006-01-02"),
	}

	if err := s.comercioRepo.GuardarComercio(comercio); err != nil {
		return fmt.Errorf("error guardando comercio en catálogo: %v", err)
	}

	// 2. Buscar la factura pendiente para este chat y comercio
	facturas, err := s.facturaRepo.ListarFacturasPorEstado(domain.EstadoEsperando)
	if err != nil {
		return fmt.Errorf("error obteniendo facturas pendientes: %v", err)
	}

	var facturaPendiente *domain.Factura
	for _, f := range facturas {
		if f.Comercio == nombreComercio {
			facturaPendiente = f
			break
		}
	}

	if facturaPendiente == nil {
		return fmt.Errorf("no se encontró factura pendiente para el comercio %s", nombreComercio)
	}

	// 3. Limpiar comercio detectado
	s.comercioDetectado = nil

	// 4. Continuar con la navegación del portal (HU-07)
	return s.procesarNavegacion(chatID, facturaPendiente, comercio)
}

// EnviarSolicitudCorreo implementa HU-09: envía correo solicitando factura a comercio sin portal
func (s *FacturacionService) EnviarSolicitudCorreo(chatID int64, comercio string, correoComercio string, rfcEmisor string, nombreEmisor string, monto float64, fecha string) error {
	if correoComercio == "" {
		return fmt.Errorf("comercio %s no tiene correo configurado para solicitud de factura", comercio)
	}

	err := s.correo.EnviarSolicitudFactura(correoComercio, comercio, rfcEmisor, nombreEmisor, monto, fecha)
	if err != nil {
		s.telegram.EnviarMensaje(chatID, fmt.Sprintf("❌ Error enviando solicitud de factura por correo a %s: %v", comercio, err))
		return err
	}

	s.telegram.EnviarMensaje(chatID, fmt.Sprintf("📧 Solicitud de factura enviada por correo a %s (%s). Quedamos a la espera de la respuesta con XML y PDF.", comercio, correoComercio))
	return nil
}

// GenerarReporteDiario implementa HU-14: genera reporte ejecutivo de facturas del día
func (s *FacturacionService) GenerarReporteDiario(chatID int64, fecha time.Time) (string, error) {
	facturas, err := s.facturaRepo.ListarNuevasDelDia(fecha)
	if err != nil {
		return "", fmt.Errorf("error obteniendo facturas del día: %v", err)
	}

	if len(facturas) == 0 {
		return "No hay facturas nuevas para reportar hoy.", nil
	}

	var reporte strings.Builder
	reporte.WriteString(fmt.Sprintf("📊 *Reporte Ejecutivo Diario - %s*\n\n", fecha.Format("02/01/2006")))

	completadas := 0
	pendientes := 0
	fallidas := 0
	var totalMonto float64

	for _, f := range facturas {
		reporte.WriteString(fmt.Sprintf("• %s - %s - $%.2f - %s\n", f.Comercio, f.RFCReceptor, f.Monto, f.Estado))
		totalMonto += f.Monto
		switch f.Estado {
		case domain.EstadoCompletada:
			completadas++
		case domain.EstadoPendiente:
			pendientes++
		case domain.EstadoFallida:
			fallidas++
		}
	}

	reporte.WriteString(fmt.Sprintf("\nResumen:\n✅ Completadas: %d\n⏳ Pendientes: %d\n❌ Fallidas: %d\n💰 Total: $%.2f\n", completadas, pendientes, fallidas, totalMonto))

	// Enviar por Telegram
	if err := s.telegram.EnviarMensaje(chatID, reporte.String()); err != nil {
		return reporte.String(), fmt.Errorf("reporte generado pero error enviando por Telegram: %v", err)
	}

	return reporte.String(), nil
}

// ListarFacturasPorEstado delega al repositorio
func (s *FacturacionService) ListarFacturasPorEstado(estado domain.EstadoFactura) ([]*domain.Factura, error) {
	return s.facturaRepo.ListarFacturasPorEstado(estado)
}

// ListarComercios delega al repositorio
func (s *FacturacionService) ListarComercios() ([]*domain.Comercio, error) {
	return s.comercioRepo.ListarComercios()
}

// formatMonto formatea un monto para mostrar al usuario
func formatMonto(m float64) string {
	return fmt.Sprintf("%.2f", m)
}
