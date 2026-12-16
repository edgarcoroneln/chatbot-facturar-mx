package services

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// captchaPendienteData almacena comercio y factura pendientes de resolver CAPTCHA (HU-26)
type captchaPendienteData struct {
	comercio *domain.Comercio
	factura  *domain.Factura
}

// ErrUsuarioNotificado indica que el servicio ya le explicó el problema al usuario por Telegram;
// el bot no debe mandar además el error técnico.
var ErrUsuarioNotificado = errors.New("usuario notificado")

// FacturacionService implementa el caso de uso de facturación CFDI (multiusuario)
type FacturacionService struct {
	facturaRepo       ports.FacturaRepository
	comercioRepo      ports.ComercioRepository
	usuarioRepo       ports.UsuarioEmisorRepository
	rfcEmisorRepo     ports.RFCEmisorRepository // HU-38: multi-RFC
	telegram          ports.TelegramService
	drive             ports.DriveService
	sheets            ports.SheetsService
	correo            ports.CorreoService
	playwright        ports.PlaywrightService
	llm               ports.LLMService
	encryptionSvc     *EncryptionService // HU-23: cifrado de credenciales
	tenantID          int64
	usuarioEmisor     *domain.UsuarioEmisor
	comercioDetectado *domain.Comercio // comercio detectado como nuevo, pendiente de configurar
	// instruccionesDetectadas: pasos para facturar impresos en el ticket del comercio nuevo
	instruccionesDetectadas string
	ocr                     ports.OCRService           // lee el texto de la foto del ticket
	pdfTexto                ports.ExtractorTextoPDF    // lee el texto de un ticket en PDF
	registrarTextoTicket    bool                       // escribe en el log el texto leído (diagnóstico local)
	directorio              ports.DirectorioEstaciones // portal de cada gasolinera por permiso CRE
	// motor de recetas: facturar en portales con pasos aprendidos (ver facturacion_recetas.go)
	recetaRepo       ports.RecetaRepository
	cuentasRepo      ports.CuentaPortalRepository // HU-51: portales que exigen cuenta y cuentas por RFC
	ejecutor         ports.EjecutorRecetas
	grabador         ports.GrabadorRecetas
	agente           ports.AgenteNavegador
	rec              *estadoRecetas
	captchaMu        sync.Mutex                      // protege captchaPendiente
	captchaPendiente map[int64]*captchaPendienteData // HU-26: CAPTCHA pendiente por chat_id
}

// NewFacturacionService crea una instancia del servicio de facturación para un tenant
func NewFacturacionService(
	tenantID int64,
	facturaRepo ports.FacturaRepository,
	comercioRepo ports.ComercioRepository,
	usuarioRepo ports.UsuarioEmisorRepository,
	rfcEmisorRepo ports.RFCEmisorRepository, // HU-38
	tg ports.TelegramService,
	drive ports.DriveService,
	sheets ports.SheetsService,
	correo ports.CorreoService,
	playwright ports.PlaywrightService,
	llm ports.LLMService,
	encryptionSvc *EncryptionService,
) *FacturacionService {
	return &FacturacionService{
		facturaRepo:      facturaRepo,
		comercioRepo:     comercioRepo,
		usuarioRepo:      usuarioRepo,
		rfcEmisorRepo:    rfcEmisorRepo, // HU-38
		telegram:         tg,
		drive:            drive,
		sheets:           sheets,
		correo:           correo,
		playwright:       playwright,
		llm:              llm,
		encryptionSvc:    encryptionSvc,
		tenantID:         tenantID,
		captchaPendiente: make(map[int64]*captchaPendienteData),
	}
}

// SetLectorTicket conecta el OCR (fotos) y el extractor de texto (PDF). Sin ellos se usa el
// modelo de visión, que es mucho menos fiable.
func (s *FacturacionService) SetLectorTicket(ocr ports.OCRService, pdf ports.ExtractorTextoPDF) {
	s.ocr = ocr
	s.pdfTexto = pdf
}

// SetDirectorioEstaciones conecta el directorio de gasolineras (portal por permiso CRE).
func (s *FacturacionService) SetDirectorioEstaciones(d ports.DirectorioEstaciones) { s.directorio = d }

// SetRegistroTextoTicket activa que el texto leído de cada ticket quede en el log (para
// diagnosticar lecturas; no activarlo en producción).
func (s *FacturacionService) SetRegistroTextoTicket(activo bool) { s.registrarTextoTicket = activo }

// leerDatosTicket saca los datos del ticket: texto del PDF u OCR de la foto + reglas. El modelo de
// visión queda solo como respaldo si no hay OCR o este no regresa texto.
func (s *FacturacionService) leerDatosTicket(contenido []byte) (DatosTicket, error) {
	var texto string
	if bytes.HasPrefix(contenido, []byte("%PDF")) {
		if s.pdfTexto == nil {
			return DatosTicket{}, errors.New("no hay lector de PDF configurado")
		}
		t, err := s.pdfTexto.ExtraerTexto(contenido)
		if err != nil {
			return DatosTicket{}, fmt.Errorf("no pude leer el texto del PDF: %w", err)
		}
		texto = t
	} else if s.ocr != nil {
		t, err := s.ocr.ExtraerTexto(contenido)
		if err != nil {
			log.Printf("OCR falló, uso el modelo de visión como respaldo: %v", err)
		}
		texto = t
	}
	if strings.TrimSpace(texto) != "" {
		log.Printf("Texto del ticket (%d renglones)", strings.Count(texto, "\n")+1)
		if s.registrarTextoTicket {
			log.Printf("Texto leído del ticket:\n%s\n--- fin del texto ---", texto)
		}
		return ParsearTextoTicket(texto), nil
	}
	if bytes.HasPrefix(contenido, []byte("%PDF")) {
		return DatosTicket{}, errors.New("el PDF no tiene texto (¿es un escaneo?)")
	}
	datosLLM, err := s.llm.ExtraerDatosTicket(contenido)
	if err != nil {
		return DatosTicket{}, err
	}
	return NormalizarDatosTicket(datosLLM), nil
}

// ProcesarTicket lee el ticket y, sin pedir confirmación, pide la factura. El bot usa
// LeerTicket + ConfirmarTicket para que el usuario revise los datos antes de ir al portal.
func (s *FacturacionService) ProcesarTicket(chatID int64, imagen []byte) error {
	ticket, err := s.LeerTicket(chatID, imagen)
	if err != nil {
		return err
	}
	return s.ConfirmarTicket(chatID, *ticket)
}

// verificarCuenta revisa que el usuario pueda facturar (configuración, RFC, privacidad, cuota).
func (s *FacturacionService) verificarCuenta(chatID int64) (*domain.UsuarioEmisor, error) {
	// 1. Verificar que el usuario emisor esté configurado para este tenant
	usuario, err := s.usuarioRepo.ObtenerUsuarioEmisor(s.tenantID)
	if err != nil || !usuario.Configurado {
		s.telegram.EnviarMensaje(chatID, "⚠️ Primero termina de configurar tu cuenta con /start (datos fiscales y aviso de privacidad).")
		return nil, fmt.Errorf("%w: usuario emisor no configurado", ErrUsuarioNotificado)
	}
	s.usuarioEmisor = usuario

	// HU-38: Verificar RFC principal. Si no hay, intentar asignar uno automáticamente o pedir selección.
	if s.rfcEmisorRepo != nil && usuario.RFCPrincipalID == 0 {
		rfcs, err := s.rfcEmisorRepo.ListarRFCsPorTenant(s.tenantID)
		if err != nil {
			return nil, fmt.Errorf("error obteniendo RFCs: %v", err)
		}
		if len(rfcs) == 0 {
			s.telegram.EnviarMensaje(chatID, "⚠️ No tienes RFCs registrados. Usa /agregar_rfc para registrar tu RFC fiscal antes de facturar.")
			return nil, fmt.Errorf("%w: sin RFCs registrados", ErrUsuarioNotificado)
		}
		if len(rfcs) == 1 {
			// Asignar automáticamente el único RFC como principal
			if err := s.rfcEmisorRepo.EstablecerRFCPrincipal(s.tenantID, rfcs[0].ID); err != nil {
				return nil, fmt.Errorf("error estableciendo RFC principal: %v", err)
			}
			usuario.RFCPrincipalID = rfcs[0].ID
			s.usuarioEmisor = usuario
			s.telegram.EnviarMensaje(chatID, fmt.Sprintf("✅ RFC principal configurado automáticamente: %s (%s)", rfcs[0].RFC, rfcs[0].Nombre))
		} else {
			// Múltiple RFCs sin principal: pedir selección
			return nil, ErrRFCSeleccionRequerida
		}
	}

	// Verificar consentimiento de privacidad (HU-22)
	if !usuario.ConsentimientoPrivacidad {
		s.telegram.EnviarMensaje(chatID, "⚠️ Antes de facturar debes aceptar el aviso de privacidad: envía /start para terminar tu configuración.")
		return nil, fmt.Errorf("%w: consentimiento de privacidad no aceptado", ErrUsuarioNotificado)
	}

	// Verificar cuota del plan (HU-24)
	if usuario.Plan == "gratis" && usuario.CuotaRestante <= 0 {
		s.telegram.EnviarMensaje(chatID, "⚠️ Has agotado tu cuota gratuita (3 facturas/mes). Contrata un plan para continuar.")
		return nil, fmt.Errorf("%w: cuota gratuita agotada", ErrUsuarioNotificado)
	}

	return usuario, nil
}

// LeerTicket lee los datos impresos en el ticket (foto o PDF) para que el usuario los revise.
// Solo falla si la cuenta no puede facturar o si no se pudo leer nada útil.
func (s *FacturacionService) LeerTicket(chatID int64, contenido []byte) (*DatosTicket, error) {
	if _, err := s.verificarCuenta(chatID); err != nil {
		return nil, err
	}
	ticket, err := s.leerDatosTicket(contenido)
	if err != nil {
		if errors.Is(err, ports.ErrLectorNoDisponible) {
			s.telegram.EnviarMensaje(chatID, "⚠️ El lector de tickets falló al procesar la imagen; no es problema de tu foto. Mándala de nuevo en un momento.")
		} else {
			s.telegram.EnviarMensaje(chatID, "❌ No pude leer el ticket. Envía una foto más clara.")
		}
		return nil, fmt.Errorf("%w: %v", ErrUsuarioNotificado, err)
	}
	// Gasolineras: el portal real de la estación sale del directorio por su permiso CRE (la
	// dirección impresa en el ticket suele ser publicidad, p. ej. la app de lealtad).
	if ticket.PermisoCRE != "" && s.directorio != nil {
		if portal, err := s.directorio.PortalPorPermisoCRE(ticket.PermisoCRE); err != nil {
			log.Printf("No encontré el portal de la estación %s: %v", ticket.PermisoCRE, err)
		} else if portal != "" {
			ticket.PortalFacturacion = portal
		}
	}
	log.Printf("Ticket leído: comercio=%q total=%.2f fecha=%s folio=%q codigo=%q portal=%q", ticket.Comercio, ticket.Total,
		ticket.Fecha.Format("2006-01-02"), ticket.Folio, ticket.CodigoFacturacion, ticket.PortalFacturacion)
	if len(ticket.Faltantes()) == 3 {
		s.telegram.EnviarMensaje(chatID, "⚠️ No pude leer el comercio, el total ni la fecha. Mándame una foto más clara: el ticket completo, derecho y con buena luz.")
		return nil, fmt.Errorf("%w: ticket ilegible", ErrUsuarioNotificado)
	}
	return &ticket, nil
}

// ConfirmarTicket pide la factura con los datos del ticket que el usuario revisó.
func (s *FacturacionService) ConfirmarTicket(chatID int64, ticket DatosTicket) error {
	s.comercioDetectado = nil
	s.instruccionesDetectadas = ""
	usuario, err := s.verificarCuenta(chatID)
	if err != nil {
		return err
	}

	// Validar datos indispensables del ticket
	if faltantes := ticket.Faltantes(); len(faltantes) > 0 {
		s.telegram.EnviarMensaje(chatID, "⚠️ Falta del ticket: "+strings.Join(faltantes, ", ")+".")
		return fmt.Errorf("%w: datos incompletos", ErrUsuarioNotificado)
	}

	// 4. El receptor de la factura es el usuario: sus datos salen de su cuenta, no del ticket.
	receptor := s.datosReceptor(usuario)
	if err := s.prevalidarReceptor(receptor); err != nil {
		s.telegram.EnviarMensaje(chatID, "⚠️ Hay un problema con tus datos fiscales: "+err.Error()+
			". Corrígelos en Mis datos fiscales.")
		return fmt.Errorf("%w: %v", ErrUsuarioNotificado, err)
	}

	// 5. Detectar duplicados (HU-31)
	if duplicado, err := s.detectarDuplicado(map[string]interface{}{
		"comercio": ticket.Comercio, "monto": ticket.Total, "fecha": ticket.Fecha.Format("2006-01-02"),
	}); err != nil {
		log.Printf("Error detectando duplicados: %v", err)
	} else if duplicado {
		s.telegram.EnviarMensaje(chatID, "⚠️ Este ticket ya fue facturado previamente (duplicado detectado).")
		return fmt.Errorf("%w: ticket duplicado", ErrUsuarioNotificado)
	}

	// 6. Crear factura en estado PENDIENTE (usar RFC principal por defecto, HU-38)
	factura := &domain.Factura{
		TenantID:          s.tenantID,
		RFCEmisorID:       usuario.RFCPrincipalID, // RFC favorito/principal por defecto
		Comercio:          ticket.Comercio,
		RFCReceptor:       receptor["rfc_receptor"].(string),
		NombreReceptor:    receptor["nombre_receptor"].(string),
		Monto:             ticket.Total,
		Fecha:             ticket.Fecha,
		Estado:            domain.EstadoPendiente,
		RequiereCorreo:    ticket.PortalFacturacion == "" && ticket.CorreoComercio != "",
		CorreoComercio:    ticket.CorreoComercio,
		FormaPago:         ticket.FormaPago,
		UsoCFDI:           receptor["uso_cfdi"].(string),
		FolioTicket:       ticket.Folio,
		CodigoFacturacion: ticket.CodigoFacturacion,
		Sucursal:          ticket.Sucursal,
		RFCComercio:       ticket.RFCComercio,
		FechaCreacion:     time.Now(),
		FechaActualiza:    time.Now(),
	}

	if err := s.facturaRepo.GuardarFactura(factura); err != nil {
		log.Printf("Error guardando factura: %v", err)
		return err
	}

	// 7. Consultar catálogo de comercios (filtrado por tenant)
	comercio, err := s.comercioRepo.ObtenerComercioPorNombre(factura.Comercio, s.tenantID)
	if err == nil && comercio != nil && ticket.PortalFacturacion != "" && comercio.PortalURL != ticket.PortalFacturacion {
		// El usuario confirmó otro portal para este comercio: se usa y se guarda en el catálogo
		log.Printf("Portal de %s actualizado: %s -> %s", comercio.Nombre, comercio.PortalURL, ticket.PortalFacturacion)
		comercio.PortalURL = ticket.PortalFacturacion
		if errAct := s.comercioRepo.ActualizarPortalComercio(comercio.ID, s.tenantID, comercio.PortalURL); errAct != nil {
			log.Printf("No pude actualizar el portal en el catálogo: %v", errAct)
		}
	}
	if err != nil {
		// Comercio nuevo: marcar factura como esperando datos del usuario
		factura.Estado = domain.EstadoEsperando
		factura.Notas = "Comercio nuevo: pendiente de proporcionar portal de facturación"
		if err2 := s.facturaRepo.GuardarFactura(factura); err2 != nil {
			return err2
		}

		// Guardar comercio detectado para que el usuario confirme o indique el portal. Si el
		// ticket trae impresa la dirección del portal, se propone esa.
		s.comercioDetectado = &domain.Comercio{
			Nombre:    factura.Comercio,
			PortalURL: ticket.PortalFacturacion,
		}
		s.instruccionesDetectadas = ticket.Instrucciones
		return nil // queda esperando respuesta del usuario (HU-06); el bot muestra el mensaje
	}

	// 8. Navegar portal del comercio
	return s.procesarNavegacion(chatID, factura, comercio)
}

// prevalidarReceptor valida que los datos del receptor cumplan con la matriz SAT (HU-25)
func (s *FacturacionService) prevalidarReceptor(datos map[string]interface{}) error {
	rfcReceptor, _ := datos["rfc_receptor"].(string)
	regimenReceptor, _ := datos["regimen_receptor"].(string)
	usoCFDI, _ := datos["uso_cfdi"].(string)

	// Validar formato RFC (12 o 13 caracteres)
	if len(rfcReceptor) != 12 && len(rfcReceptor) != 13 {
		return fmt.Errorf("RFC del receptor inválido: %s (debe tener 12 o 13 caracteres)", rfcReceptor)
	}

	// CFDI 4.0 exige el CP del domicilio fiscal del receptor (si se conoce, debe ser de 5 dígitos)
	if cp, ok := datos["cp_receptor"].(string); ok && cp != "" && !validarCP(cp) {
		return fmt.Errorf("código postal del receptor inválido: %s", cp)
	}

	// Matriz régimen ↔ uso de CFDI: G03 (gastos en general) solo para regímenes con actividad
	if usoCFDI == "G03" && (regimenReceptor == "asalariado" ||
		(len(regimenReceptor) == 3 && !regimenesConG03[regimenReceptor])) {
		return fmt.Errorf("el uso CFDI G03 (gastos en general) no es válido para el régimen %s", regimenReceptor)
	}

	return nil
}

// detectarDuplicado verifica si ya existe una factura con los mismos datos (HU-31)
func (s *FacturacionService) detectarDuplicado(datos map[string]interface{}) (bool, error) {
	comercio := texto(datos["comercio"])
	monto := importe(datos["monto"])
	fecha := texto(datos["fecha"])

	facturas, err := s.facturaRepo.ListarFacturasPorEstado(domain.EstadoCompletada, s.tenantID)
	if err != nil {
		return false, err
	}

	for _, f := range facturas {
		if f.Comercio == comercio && f.Monto == monto && f.Fecha.Format("2006-01-02") == fecha {
			return true, nil
		}
	}
	return false, nil
}

// RegistrarComercioNuevo guarda un comercio aprendido en el catálogo (HU-05, multiusuario, HU-23 cifrado)
func (s *FacturacionService) RegistrarComercioNuevo(nombre, portalURL, dominioOficial string, plazoDias int, requiereCredencial bool, usuario, contrasena, camposFormulario string) error {
	// Cifrar contraseña si hay (HU-23)
	var contrasenaCifrada string
	if contrasena != "" && s.encryptionSvc != nil {
		cifrado, err := s.encryptionSvc.Cifrar(contrasena)
		if err != nil {
			return fmt.Errorf("error cifrando contraseña: %v", err)
		}
		contrasenaCifrada = cifrado
	}

	comercio := &domain.Comercio{
		TenantID:             s.tenantID,
		Nombre:               nombre,
		PortalURL:            portalURL,
		DominioOficial:       dominioOficial,
		PlazoFacturacionDias: plazoDias,
		RequiereCredencial:   requiereCredencial,
		Usuario:              usuario,
		Contrasena:           contrasenaCifrada,
		CamposFormulario:     camposFormulario,
		AprendidoEn:          time.Now().Format("2006-01-02"),
	}
	return s.comercioRepo.GuardarComercio(comercio)
}

// validarDatos verifica que el ticket traiga los datos indispensables (comercio, total y fecha).
// Los datos del receptor no se validan aquí: no vienen en el ticket, son los del usuario.
func (s *FacturacionService) validarDatos(datos map[string]interface{}) (bool, []string) {
	faltantes := NormalizarDatosTicket(datos).Faltantes()
	return len(faltantes) == 0, faltantes
}

// procesarNavegacion ejecuta la navegación del portal con Playwright y reintentos (HU-07, HU-08, HU-26)
func (s *FacturacionService) procesarNavegacion(chatID int64, factura *domain.Factura, comercio *domain.Comercio) error {
	// Lista blanca de dominios (HU-32)
	if comercio.DominioOficial != "" {
		if !esDominioValido(comercio.PortalURL, comercio.DominioOficial) {
			s.telegram.EnviarMensaje(chatID, "⚠️ El dominio del portal no coincide con el dominio oficial registrado. Verifica antes de continuar.")
			return errors.New("dominio no verificado en lista blanca")
		}
	}

	// Con el motor de recetas: seguir la receta aprendida del portal o aprenderla con el usuario.
	if s.recetasActivas() {
		return s.navegarConReceta(chatID, factura, comercio)
	}

	campos := s.camposPortal(factura)

	// Agregar credenciales descifradas si el comercio las requiere (HU-23)
	if comercio.RequiereCredencial && comercio.Contrasena != "" && s.encryptionSvc != nil {
		contrasena, err := s.encryptionSvc.Descifrar(comercio.Contrasena)
		if err != nil {
			log.Printf("Advertencia: no se pudo descifrar contraseña de comercio %s: %v", comercio.Nombre, err)
		} else {
			campos["usuario_portal"] = comercio.Usuario
			campos["contrasena_portal"] = contrasena
		}
	}

	for intento := 1; intento <= 2; intento++ {
		xml, pdf, err := s.playwright.NavegarPortal(comercio.PortalURL, campos)
		if err == nil && xml != nil && pdf != nil {
			// Éxito: descargar, guardar en Drive y Sheets
			return s.finalizarFactura(chatID, factura, comercio, xml, pdf, nil)
		}
		log.Printf("Intento %d falló para comercio %s: %v", intento, comercio.Nombre, err)
		factura.Reintentos = intento
		s.facturaRepo.ActualizarReintentos(factura.ID, factura.Reintentos, s.tenantID)

		// Detectar si es un CAPTCHA (HU-26)
		if err != nil && esErrorCaptcha(err) {
			// Capturar imagen del CAPTCHA para enviarla al usuario
			imagenCaptcha, errCap := s.playwright.CapturarCaptcha(comercio.PortalURL)
			if errCap == nil && imagenCaptcha != nil {
				// Enviar imagen del CAPTCHA por Telegram para resolución humana
				nombreArchivo := fmt.Sprintf("captcha_%s_%d.png", comercio.Nombre, time.Now().Unix())
				if errEnv := s.telegram.EnviarDocumento(chatID, imagenCaptcha, nombreArchivo); errEnv != nil {
					log.Printf("Error enviando CAPTCHA por Telegram: %v", errEnv)
				}
				s.telegram.EnviarMensaje(chatID, "🤖 Se detectó un CAPTCHA en el portal del comercio. Por favor, resuelve el CAPTCHA y envía el texto o la solución como respuesta a este mensaje. No uses servicios automáticos para resolver CAPTCHAs.")
			} else {
				s.telegram.EnviarMensaje(chatID, "🤖 Se detectó un CAPTCHA en el portal del comercio. Por favor, resuélvelo manualmente y envía la solución por este chat.")
			}

			// Guardar estado pendiente de CAPTCHA (HU-26)
			s.captchaMu.Lock()
			s.captchaPendiente[chatID] = &captchaPendienteData{
				comercio: comercio,
				factura:  factura,
			}
			s.captchaMu.Unlock()

			// Marcar factura como esperando usuario
			s.facturaRepo.ActualizarEstadoFactura(factura.ID, domain.EstadoEsperando, s.tenantID)

			return ErrCaptchaPendiente
		}
	}

	// Falló tras 2 reintentos: notificar al usuario (HU-13)
	s.telegram.EnviarMensaje(chatID, mensajeFacturaManual(factura, comercio))
	s.facturaRepo.ActualizarEstadoFactura(factura.ID, domain.EstadoFallida, s.tenantID)
	return errors.New("fallo tras 2 reintentos")
}

// esDominioValido verifica que el dominio del portal coincida con el dominio oficial (HU-32)
func esDominioValido(portalURL, dominioOficial string) bool {
	return strings.Contains(portalURL, dominioOficial)
}

// ErrCaptchaPendiente se retorna cuando se detecta un CAPTCHA y se requiere intervención humana (HU-26)
var ErrCaptchaPendiente = errors.New("captcha_detectado_requiere_intervencion_humana")

// ErrRFCSeleccionRequerida se retorna cuando hay múltiples RFCs y no hay uno principal configurado (HU-38)
var ErrRFCSeleccionRequerida = errors.New("rfc_seleccion_requerida")

// esErrorCaptcha verifica si un error indica la presencia de un CAPTCHA (HU-26)
func esErrorCaptcha(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "captcha") || strings.Contains(msg, "verificación") || strings.Contains(msg, "verificacion")
}

// ContinuarFacturacionConCaptcha reintenta la navegación tras resolver el CAPTCHA (HU-26)
func (s *FacturacionService) ContinuarFacturacionConCaptcha(chatID int64, textoCaptcha string) error {
	s.captchaMu.Lock()
	pendiente, ok := s.captchaPendiente[chatID]
	if !ok {
		s.captchaMu.Unlock()
		return fmt.Errorf("no hay CAPTCHA pendiente para este chat")
	}
	comercio := pendiente.comercio
	factura := pendiente.factura
	delete(s.captchaPendiente, chatID)
	s.captchaMu.Unlock()

	// Agregar el texto del CAPTCHA a los campos de navegación
	campos := s.camposPortal(factura)
	campos["texto_captcha"] = textoCaptcha

	// Agregar credenciales descifradas si el comercio las requiere (HU-23)
	if comercio.RequiereCredencial && comercio.Contrasena != "" && s.encryptionSvc != nil {
		contrasena, err := s.encryptionSvc.Descifrar(comercio.Contrasena)
		if err != nil {
			log.Printf("Advertencia: no se pudo descifrar contraseña de comercio %s: %v", comercio.Nombre, err)
		} else {
			campos["usuario_portal"] = comercio.Usuario
			campos["contrasena_portal"] = contrasena
		}
	}

	// Reintentar navegación (máximo 2 intentos adicionales tras CAPTCHA)
	for intento := 1; intento <= 2; intento++ {
		xml, pdf, err := s.playwright.NavegarPortal(comercio.PortalURL, campos)
		if err == nil && xml != nil && pdf != nil {
			// Éxito tras resolver CAPTCHA
			return s.finalizarFactura(chatID, factura, comercio, xml, pdf, nil)
		}
		log.Printf("Intento %d tras CAPTCHA falló para comercio %s: %v", intento, comercio.Nombre, err)
		factura.Reintentos++
		s.facturaRepo.ActualizarReintentos(factura.ID, factura.Reintentos, s.tenantID)

		// Si vuelve a haber CAPTCHA, enviar nueva imagen
		if err != nil && esErrorCaptcha(err) {
			imagenCaptcha, errCap := s.playwright.CapturarCaptcha(comercio.PortalURL)
			if errCap == nil && imagenCaptcha != nil {
				nombreArchivo := fmt.Sprintf("captcha_%s_%d.png", comercio.Nombre, time.Now().Unix())
				if errEnv := s.telegram.EnviarDocumento(chatID, imagenCaptcha, nombreArchivo); errEnv != nil {
					log.Printf("Error enviando CAPTCHA por Telegram: %v", errEnv)
				}
				s.telegram.EnviarMensaje(chatID, "🤖 Se detectó otro CAPTCHA. Por favor, resuélvelo y envía el texto como respuesta.")
			}
			// Guardar nuevamente como pendiente
			s.captchaMu.Lock()
			s.captchaPendiente[chatID] = &captchaPendienteData{
				comercio: comercio,
				factura:  factura,
			}
			s.captchaMu.Unlock()
			return ErrCaptchaPendiente
		}
	}

	// Falló tras resolver CAPTCHA: notificar al usuario
	s.telegram.EnviarMensaje(chatID, "❌ No se pudo facturar incluso tras resolver el CAPTCHA. Revisa manualmente el portal del comercio.")
	s.facturaRepo.ActualizarEstadoFactura(factura.ID, domain.EstadoFallida, s.tenantID)
	return errors.New("fallo tras resolver CAPTCHA")
}

// finalizarFactura guarda XML/PDF en Drive, registra en Sheets y notifica al usuario (HU-10, HU-11, HU-12, HU-35, HU-36)
func (s *FacturacionService) finalizarFactura(chatID int64, factura *domain.Factura, comercio *domain.Comercio, xml []byte, pdf []byte, fotoTicket []byte) error {
	// Subir a Google Drive con estructura año/mes/RFC (HU-35)
	fechaStr := factura.Fecha.Format("2006-01-02")
	nombreArchivoXML := factura.Comercio + "_" + fechaStr + "_" + factura.RFCReceptor + ".xml"
	nombreArchivoPDF := factura.Comercio + "_" + fechaStr + "_" + factura.RFCReceptor + ".pdf"

	linkXML, err := s.drive.SubirArchivo(nombreArchivoXML, xml, factura.RFCReceptor)
	if err != nil {
		log.Printf("Error subiendo XML a Drive: %v", err)
		return err
	}
	linkPDF, err := s.drive.SubirArchivo(nombreArchivoPDF, pdf, factura.RFCReceptor)
	if err != nil {
		log.Printf("Error subiendo PDF a Drive: %v", err)
		return err
	}

	// Guardar foto del ticket como evidencia de materialidad (HU-36)
	var linkFoto string
	if fotoTicket != nil {
		nombreArchivoFoto := factura.Comercio + "_" + fechaStr + "_" + factura.RFCReceptor + "_ticket.jpg"
		linkFoto, err = s.drive.SubirArchivo(nombreArchivoFoto, fotoTicket, factura.RFCReceptor)
		if err != nil {
			log.Printf("Error subiendo foto del ticket a Drive: %v", err)
		}
	}

	// Validar XML contra el servicio público del SAT (HU-29)
	estatusSAT, err := s.consultarEstatusSAT(factura.RFCReceptor)
	if err != nil {
		log.Printf("No se pudo consultar estatus SAT: %v", err)
	}
	factura.EstatusSAT = estatusSAT

	// Registrar en Google Sheets con columnas enriquecidas (HU-35)
	fila := []interface{}{
		factura.UUID,                       // UUID (HU-35)
		factura.Fecha.Format("2006-01-02"), // fecha
		factura.Comercio,                   // comercio
		factura.RFCReceptor,                // RFC receptor
		factura.Monto,                      // monto
		"COMPLETADA",                       // estatus
		estatusSAT,                         // estatus SAT (HU-29)
		factura.FormaPago,                  // forma de pago (HU-30)
		factura.MetodoPago,                 // método de pago (HU-30)
		factura.UsoCFDI,                    // uso CFDI (HU-30)
		linkXML,                            // link Drive XML
		linkPDF,                            // link Drive PDF
		linkFoto,                           // link foto ticket (HU-36)
	}
	if err := s.sheets.RegistrarFila(fila); err != nil {
		log.Printf("Error registrando en Sheets: %v", err)
		return err
	}

	// Actualizar estado en SQLite
	factura.LinkDriveXML = linkXML
	factura.LinkDrivePDF = linkPDF
	factura.LinkDriveFoto = linkFoto
	factura.Estado = domain.EstadoCompletada
	factura.FechaActualiza = time.Now()
	if err := s.facturaRepo.GuardarFactura(factura); err != nil {
		return err
	}

	// Descontar cuota del plan (HU-24)
	if s.usuarioEmisor.Plan == "gratis" {
		s.usuarioEmisor.CuotaRestante--
		s.usuarioRepo.GuardarUsuarioEmisor(s.usuarioEmisor)
	}

	// Notificar al usuario por Telegram
	s.telegram.EnviarMensaje(chatID, "✅ Factura CFDI generada correctamente: "+factura.Comercio+" - $"+formatMonto(factura.Monto))
	return nil
}

// consultarEstatusSAT consulta el estatus del CFDI en el servicio público del SAT (HU-29)
func (s *FacturacionService) consultarEstatusSAT(rfcReceptor string) (string, error) {
	// En MVP comercial, se consulta sin credenciales usando el servicio público del SAT
	// Esta implementación es un esqueleto que debe conectarse al servicio real
	return "Vigente", nil
}

// --- HU-38: Multi-RFC por cuenta ---

// ListarRFCsEmisor lista todos los RFCs activos del usuario (HU-38)
func (s *FacturacionService) ListarRFCsEmisor() ([]*domain.RFCEmisor, error) {
	return s.rfcEmisorRepo.ListarRFCsPorTenant(s.tenantID)
}

// ObtenerRFCPrincipal obtiene el RFC principal/favorito del usuario (HU-38)
func (s *FacturacionService) ObtenerRFCPrincipal() (*domain.RFCEmisor, error) {
	return s.rfcEmisorRepo.ObtenerRFCPrincipal(s.tenantID)
}

// EstablecerRFCPrincipal marca un RFC como principal/favorito para el usuario (HU-38)
func (s *FacturacionService) EstablecerRFCPrincipal(rfcID int64) error {
	return s.rfcEmisorRepo.EstablecerRFCPrincipal(s.tenantID, rfcID)
}

// EstablecerRFCEmisorParaFactura establece el RFC emisor de una factura específica (HU-38)
func (s *FacturacionService) EstablecerRFCEmisorParaFactura(facturaID int64, rfcID int64) error {
	factura, err := s.facturaRepo.ObtenerFacturaPorID(facturaID, s.tenantID)
	if err != nil {
		return fmt.Errorf("factura no encontrada: %v", err)
	}
	// Verificar que el RFC exista y pertenezca al tenant
	_, err = s.rfcEmisorRepo.ObtenerRFCEmisorPorID(rfcID, s.tenantID)
	if err != nil {
		return fmt.Errorf("RFC no encontrado: %v", err)
	}
	factura.RFCEmisorID = rfcID
	return s.facturaRepo.GuardarFactura(factura)
}

// ObtenerRFCEmisorPorID obtiene un RFC por su ID (HU-38)
func (s *FacturacionService) ObtenerRFCEmisorPorID(rfcID int64) (*domain.RFCEmisor, error) {
	return s.rfcEmisorRepo.ObtenerRFCEmisorPorID(rfcID, s.tenantID)
}

// ObtenerComercioDetectado retorna el comercio detectado como nuevo, si existe
func (s *FacturacionService) ObtenerComercioDetectado() *domain.Comercio {
	return s.comercioDetectado
}

// ObtenerInstruccionesDetectadas regresa los pasos para facturar impresos en el ticket del
// comercio nuevo ("" si no venían).
func (s *FacturacionService) ObtenerInstruccionesDetectadas() string {
	return s.instruccionesDetectadas
}

// datosReceptor arma los datos del receptor de la factura, que es el usuario: su RFC principal
// (HU-38) o, si no hay, los datos de su cuenta. El uso de CFDI se decide por su régimen.
func (s *FacturacionService) datosReceptor(usuario *domain.UsuarioEmisor) map[string]interface{} {
	rfc, nombre, regimen, cp, correo := usuario.RFC, usuario.Nombre, usuario.RegimenFiscal, usuario.CodigoPostal, usuario.Correo
	if s.rfcEmisorRepo != nil && usuario.RFCPrincipalID != 0 {
		if r, err := s.rfcEmisorRepo.ObtenerRFCEmisorPorID(usuario.RFCPrincipalID, s.tenantID); err == nil && r != nil && r.RFC != "" {
			rfc, nombre, regimen, cp = r.RFC, r.Nombre, r.RegimenFiscal, r.CodigoPostal
			if r.Correo != "" {
				correo = r.Correo
			}
		}
	}
	return map[string]interface{}{
		"rfc_receptor":     strings.ToUpper(strings.TrimSpace(rfc)),
		"nombre_receptor":  strings.TrimSpace(nombre),
		"regimen_receptor": strings.TrimSpace(regimen),
		"cp_receptor":      strings.TrimSpace(cp),
		"correo_receptor":  strings.TrimSpace(correo),
		"uso_cfdi":         UsoCFDIParaRegimen(regimen),
	}
}

// ContinuarFacturacionComercioNuevo registra el comercio en el catálogo y continúa la facturación
// implementa HU-05 (catálogo de comercios) y HU-06 (credenciales de comercio nuevo)
func (s *FacturacionService) ContinuarFacturacionComercioNuevo(chatID int64, nombreComercio string, portalURL string, dominioOficial string, plazoDias int, requiereCredencial bool, usuario string, contrasena string, camposFormulario string) error {
	// Cifrar contraseña si hay (HU-23)
	var contrasenaCifrada string
	if contrasena != "" && s.encryptionSvc != nil {
		cifrado, err := s.encryptionSvc.Cifrar(contrasena)
		if err != nil {
			return fmt.Errorf("error cifrando contraseña: %v", err)
		}
		contrasenaCifrada = cifrado
	}

	// 1. Registrar el comercio en el catálogo (HU-05, multiusuario)
	comercio := &domain.Comercio{
		TenantID:             s.tenantID,
		Nombre:               nombreComercio,
		PortalURL:            portalURL,
		DominioOficial:       dominioOficial,
		PlazoFacturacionDias: plazoDias,
		RequiereCredencial:   requiereCredencial,
		Usuario:              usuario,
		Contrasena:           contrasenaCifrada,
		CamposFormulario:     camposFormulario,
		AprendidoEn:          time.Now().Format("2006-01-02"),
	}

	if err := s.comercioRepo.GuardarComercio(comercio); err != nil {
		return fmt.Errorf("error guardando comercio en catálogo: %v", err)
	}

	// 2. Buscar la factura pendiente para este tenant y comercio
	facturas, err := s.facturaRepo.ListarFacturasPorEstado(domain.EstadoEsperando, s.tenantID)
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

// GenerarReporteDiario implementa HU-14: genera reporte ejecutivo de facturas del día (multiusuario)
func (s *FacturacionService) GenerarReporteDiario(chatID int64, fecha time.Time) (string, error) {
	facturas, err := s.facturaRepo.ListarNuevasDelDia(fecha, s.tenantID)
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

// ListarFacturasPorEstado delega al repositorio (multiusuario)
func (s *FacturacionService) ListarFacturasPorEstado(estado domain.EstadoFactura) ([]*domain.Factura, error) {
	return s.facturaRepo.ListarFacturasPorEstado(estado, s.tenantID)
}

// ListarComercios delega al repositorio (multiusuario)
func (s *FacturacionService) ListarComercios() ([]*domain.Comercio, error) {
	return s.comercioRepo.ListarComercios(s.tenantID)
}

// ObtenerTenantID retorna el tenant ID del servicio
func (s *FacturacionService) ObtenerTenantID() int64 {
	return s.tenantID
}

// stringOrVacio convierte un interface{} a string de forma segura, retornando "" si es nil o no es string
func stringOrVacio(val interface{}) string {
	if s, ok := val.(string); ok {
		return s
	}
	return ""
}

// formatMonto formatea un monto para mostrar al usuario
func formatMonto(m float64) string {
	return fmt.Sprintf("%.2f", m)
}

// --- HU-33: Cola de casos manuales y consola del operador ---

// CrearCasoManual crea un caso manual para una factura que requiere intervención humana (HU-33)
func (s *FacturacionService) CrearCasoManual(chatID int64, facturaID int64, comercio string, rfcEmisor string, monto float64, tipoCaso string, descripcion string) error {
	if _, err := s.facturaRepo.ObtenerFacturaPorID(facturaID, s.tenantID); err != nil {
		return fmt.Errorf("factura no encontrada: %v", err)
	}

	fechaVencimiento := time.Now().Add(24 * time.Hour) // SLA de 24 horas

	caso := &domain.CasoManual{
		TenantID:         s.tenantID,
		FacturaID:        facturaID,
		Comercio:         comercio,
		RFCEmisor:        rfcEmisor,
		Monto:            monto,
		FechaCreacion:    time.Now(),
		FechaVencimiento: fechaVencimiento,
		Estado:           domain.EstadoCasoAbierto,
		TipoCaso:         tipoCaso,
		Descripcion:      descripcion,
		SLAHoras:         24,
	}

	return s.facturaRepo.GuardarCasoManual(caso)
}

// ListarCasosManuales lista todos los casos manuales del tenant (HU-33)
func (s *FacturacionService) ListarCasosManuales(estado domain.EstadoCasoManual) ([]*domain.CasoManual, error) {
	return s.facturaRepo.ListarCasosManuales(s.tenantID, estado)
}

// ListarCasosVencidos lista los casos manuales vencidos (SLA expirado) (HU-33)
func (s *FacturacionService) ListarCasosVencidos() ([]*domain.CasoManual, error) {
	return s.facturaRepo.ListarCasosVencidos(s.tenantID)
}

// ResolverCasoManual permite al operador resolver un caso manual (HU-33)
func (s *FacturacionService) ResolverCasoManual(casoID int64, resueltoPor string, notas string) error {
	return s.facturaRepo.ActualizarEstadoCasoManual(casoID, domain.EstadoCasoResuelto, resueltoPor, notas, s.tenantID)
}

// CerrarCasoManual cierra un caso manual resuelto (HU-33)
func (s *FacturacionService) CerrarCasoManual(casoID int64, resueltoPor string, notas string) error {
	return s.facturaRepo.ActualizarEstadoCasoManual(casoID, domain.EstadoCasoCerrado, resueltoPor, notas, s.tenantID)
}

// ContarCasosAbiertos cuenta los casos manuales abiertos/en proceso (HU-33)
func (s *FacturacionService) ContarCasosAbiertos() (int, error) {
	return s.facturaRepo.ContarCasosAbiertos(s.tenantID)
}

// --- HU-34: Canarios diarios y métricas de éxito ---

// GuardarMetricaExito guarda o actualiza una métrica de éxito para un comercio (HU-34)
func (s *FacturacionService) GuardarMetricaExito(comercio string, portalURL string, fecha time.Time, totalIntentos int, exitosos int, fallidos int, tiempoPromedioSegundos float64) error {
	tasaExito := 0.0
	if totalIntentos > 0 {
		tasaExito = float64(exitosos) / float64(totalIntentos) * 100.0
	}

	metrica := &domain.MetricaExito{
		TenantID:               s.tenantID,
		Comercio:               comercio,
		PortalURL:              portalURL,
		Fecha:                  fecha,
		TotalIntentos:          totalIntentos,
		Exitosos:               exitosos,
		Fallidos:               fallidos,
		TasaExito:              tasaExito,
		TiempoPromedioSegundos: tiempoPromedioSegundos,
		UltimaActualizacion:    time.Now(),
	}

	return s.facturaRepo.GuardarMetricaExito(metrica)
}

// ListarMetricasExito lista las métricas de éxito para un comercio en un rango de fechas (HU-34)
func (s *FacturacionService) ListarMetricasExito(comercio string, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.MetricaExito, error) {
	return s.facturaRepo.ListarMetricasExito(s.tenantID, comercio, fechaDesde, fechaHasta)
}

// EjecutarCanarioDiario ejecuta una prueba de navegación contra un portal para medir su disponibilidad (HU-34)
func (s *FacturacionService) EjecutarCanarioDiario(comercio string, portalURL string) (*domain.CanarioDiario, error) {
	fecha := time.Now()
	creadoEn := time.Now()

	// Intentar navegar el portal con datos de prueba (canario)
	campos := map[string]string{
		"rfc_receptor":    "XEXX010101000",
		"nombre_receptor": "Canario Prueba",
		"monto":           "100.00",
	}
	if s.usuarioEmisor != nil {
		campos["rfc_emisor"] = s.usuarioEmisor.RFC
		campos["nombre_emisor"] = s.usuarioEmisor.Nombre
	} else {
		campos["rfc_emisor"] = "XEXX010101000"
		campos["nombre_emisor"] = "Canario Prueba"
	}

	inicio := time.Now()
	_, _, err := s.playwright.NavegarPortal(portalURL, campos)
	tiempoEjecucion := time.Since(inicio).Seconds()

	canario := &domain.CanarioDiario{
		TenantID:                s.tenantID,
		Comercio:                comercio,
		PortalURL:               portalURL,
		Fecha:                   fecha,
		Exitoso:                 err == nil,
		ErrorMensaje:            "",
		TiempoEjecucionSegundos: tiempoEjecucion,
		DetectoCAPTCHA:          false,
		CreadoEn:                creadoEn,
	}

	if err != nil {
		canario.ErrorMensaje = err.Error()
		// Detectar si el error es un CAPTCHA
		if esErrorCaptcha(err) {
			canario.DetectoCAPTCHA = true
		}
	}

	if err := s.facturaRepo.GuardarCanarioDiario(canario); err != nil {
		return nil, err
	}

	// Actualizar métrica de éxito acumulada para este comercio
	metricaExistente, err := s.facturaRepo.ObtenerMetricaExito(comercio, s.tenantID, fecha)
	if err != nil {
		// No existe, crear nueva
		totalIntentos := 1
		exitosos := 0
		fallidos := 0
		if canario.Exitoso {
			exitosos = 1
		} else {
			fallidos = 1
		}
		s.GuardarMetricaExito(comercio, portalURL, fecha, totalIntentos, exitosos, fallidos, tiempoEjecucion)
	} else {
		// Actualizar existente
		metricaExistente.TotalIntentos++
		if canario.Exitoso {
			metricaExistente.Exitosos++
		} else {
			metricaExistente.Fallidos++
		}
		// Promedio ponderado del tiempo
		metricaExistente.TiempoPromedioSegundos = (metricaExistente.TiempoPromedioSegundos*float64(metricaExistente.TotalIntentos-1) + tiempoEjecucion) / float64(metricaExistente.TotalIntentos)
		metricaExistente.UltimaActualizacion = time.Now()
		s.GuardarMetricaExito(metricaExistente.Comercio, metricaExistente.PortalURL, metricaExistente.Fecha,
			metricaExistente.TotalIntentos, metricaExistente.Exitosos, metricaExistente.Fallidos,
			metricaExistente.TiempoPromedioSegundos)
	}

	return canario, nil
}

// ListarCanariosDiarios lista los canarios diarios en un rango de fechas (HU-34)
func (s *FacturacionService) ListarCanariosDiarios(fechaDesde time.Time, fechaHasta time.Time) ([]*domain.CanarioDiario, error) {
	return s.facturaRepo.ObtenerCanariosDiarios(s.tenantID, fechaDesde, fechaHasta)
}

// ListarCanariosPorComercio lista los canarios de un comercio específico (HU-34)
func (s *FacturacionService) ListarCanariosPorComercio(comercio string, limite int) ([]*domain.CanarioDiario, error) {
	return s.facturaRepo.ObtenerCanariosPorComercio(comercio, s.tenantID, limite)
}

// ContarCanariosFallidosUltimaSemana cuenta canarios fallidos en la última semana (HU-34)
func (s *FacturacionService) ContarCanariosFallidosUltimaSemana() (int, error) {
	return s.facturaRepo.ContarCanariosFallidosUltimaSemana(s.tenantID)
}

// ObtenerMetricaExitoComercio obtiene la métrica de éxito más reciente para un comercio (HU-34)
func (s *FacturacionService) ObtenerMetricaExitoComercio(comercio string, fecha time.Time) (*domain.MetricaExito, error) {
	return s.facturaRepo.ObtenerMetricaExito(comercio, s.tenantID, fecha)
}

// camposPortal arma los datos que se capturan en el portal del comercio: los del receptor (el
// usuario, desde su cuenta) y los que el portal pide para localizar la compra (del ticket).
func (s *FacturacionService) camposPortal(factura *domain.Factura) map[string]string {
	campos := map[string]string{
		"rfc_receptor":       factura.RFCReceptor,
		"nombre_receptor":    factura.NombreReceptor,
		"uso_cfdi":           factura.UsoCFDI,
		"forma_pago":         factura.FormaPago,
		"metodo_pago":        factura.MetodoPago,
		"monto":              fmt.Sprintf("%.2f", factura.Monto),
		"total":              fmt.Sprintf("%.2f", factura.Monto),
		"folio":              factura.FolioTicket,
		"codigo_facturacion": factura.CodigoFacturacion,
		"sucursal":           factura.Sucursal,
		"rfc_comercio":       factura.RFCComercio,
	}
	if !factura.Fecha.IsZero() {
		campos["fecha"] = factura.Fecha.Format("02/01/2006")
	}
	if s.usuarioEmisor != nil {
		r := s.datosReceptor(s.usuarioEmisor)
		campos["regimen_receptor"], _ = r["regimen_receptor"].(string)
		campos["cp_receptor"], _ = r["cp_receptor"].(string)
		campos["correo_receptor"], _ = r["correo_receptor"].(string)
	}
	return campos
}

// mensajeFacturaManual explica que no se pudo facturar en automático y da los datos para hacerlo
// a mano en el portal del comercio.
func mensajeFacturaManual(f *domain.Factura, c *domain.Comercio) string {
	return "❌ No pude completar la factura en automático en el portal de " + f.Comercio + ".\n\n" + mensajeDatosFactura(f, c)
}

// mensajeDatosFactura lista los datos que pide el portal para facturar el ticket.
func mensajeDatosFactura(f *domain.Factura, c *domain.Comercio) string {
	var sb strings.Builder
	sb.WriteString("Datos para facturar:\n")
	if c != nil && c.PortalURL != "" {
		sb.WriteString("• Portal: " + c.PortalURL + "\n")
	}
	if f.CodigoFacturacion != "" {
		sb.WriteString("• Código / WebID: " + f.CodigoFacturacion + "\n")
	}
	if f.FolioTicket != "" {
		sb.WriteString("• Folio: " + f.FolioTicket + "\n")
	}
	sb.WriteString(fmt.Sprintf("• Total: $%.2f\n", f.Monto))
	if !f.Fecha.IsZero() {
		sb.WriteString("• Fecha: " + f.Fecha.Format("02/01/2006") + "\n")
	}
	sb.WriteString("• Tu RFC: " + f.RFCReceptor + "\n")
	if f.UsoCFDI != "" {
		sb.WriteString("• Uso de CFDI: " + f.UsoCFDI + "\n")
	}
	return sb.String()
}
