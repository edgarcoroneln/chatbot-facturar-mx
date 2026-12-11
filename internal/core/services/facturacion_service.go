package services

import (
	"errors"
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
	usuarioEmisor *domain.UsuarioEmisor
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
		s.telegram.EnviarMensaje(chatID, "🏪 Comercio nuevo detectado. Proporciona el portal de facturación y las credenciales si las requiere.")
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

// formatMonto formatea un monto para mostrar al usuario
func formatMonto(m float64) string {
	return "0.00" // placeholder simple
}

// ListarFacturasPorEstado delega al repositorio
func (s *FacturacionService) ListarFacturasPorEstado(estado domain.EstadoFactura) ([]*domain.Factura, error) {
	return s.facturaRepo.ListarFacturasPorEstado(estado)
}

// ListarComercios delega al repositorio
func (s *FacturacionService) ListarComercios() ([]*domain.Comercio, error) {
	return s.comercioRepo.ListarComercios()
}
