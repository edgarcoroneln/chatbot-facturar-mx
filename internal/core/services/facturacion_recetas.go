package services

// Facturación en portales con recetas aprendidas:
//
//   - Si el portal ya tiene una receta aprobada, se sigue sola (en segundo plano, porque puede
//     pedir el CAPTCHA al usuario por Telegram y esperar su respuesta).
//   - Si no la tiene (o se rompió), se ofrece:
//     🎓 «Enséñame»: se abre el portal en una ventana; el usuario factura una vez y se graba.
//     🤖 «Que la IA lo intente»: el agente (Ollama local) explora el portal.
//     ✍️ «Lo hago yo»: se le dan los datos para facturar a mano.
//   - Lo aprendido queda como receta en borrador hasta que el usuario la aprueba.

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

const esperaCaptcha = 5 * time.Minute

// portalPendiente es la factura que espera a que se facture en el portal.
type portalPendiente struct {
	factura  *domain.Factura
	comercio *domain.Comercio
	dominio  string
}

type estadoRecetas struct {
	mu          sync.Mutex
	captcha     map[int64]chan string
	pendientes  map[int64]*portalPendiente
	grabaciones map[int64]ports.SesionGrabacion
	porAprobar  map[int64]*domain.RecetaPortal
	ocupado     map[int64]bool // hay una ejecución/exploración en curso
}

// SetRecetas conecta el motor de recetas. Sin él se usa la navegación genérica anterior.
func (s *FacturacionService) SetRecetas(repo ports.RecetaRepository, ejecutor ports.EjecutorRecetas, grabador ports.GrabadorRecetas, agente ports.AgenteNavegador) {
	s.recetaRepo, s.ejecutor, s.grabador, s.agente = repo, ejecutor, grabador, agente
	s.rec = &estadoRecetas{
		captcha: map[int64]chan string{}, pendientes: map[int64]*portalPendiente{},
		grabaciones: map[int64]ports.SesionGrabacion{}, porAprobar: map[int64]*domain.RecetaPortal{}, ocupado: map[int64]bool{},
	}
}

func (s *FacturacionService) recetasActivas() bool {
	return s.recetaRepo != nil && s.ejecutor != nil && s.rec != nil
}

// navegarConReceta decide cómo facturar en el portal: con su receta o preguntando al usuario.
func (s *FacturacionService) navegarConReceta(chatID int64, factura *domain.Factura, comercio *domain.Comercio) error {
	dominio := DominioDe(comercio.PortalURL)
	if dominio == "" {
		s.telegram.EnviarMensaje(chatID, mensajeFacturaManual(factura, comercio))
		return fmt.Errorf("%w: portal sin dirección válida", ErrUsuarioNotificado)
	}
	s.rec.mu.Lock()
	s.rec.pendientes[chatID] = &portalPendiente{factura: factura, comercio: comercio, dominio: dominio}
	s.rec.mu.Unlock()

	receta, err := s.recetaRepo.ObtenerRecetaPorDominio(dominio)
	if err != nil {
		log.Printf("No pude leer la receta de %s: %v", dominio, err)
	}
	if receta != nil && receta.Estado == domain.RecetaAprobada {
		s.telegram.EnviarMensaje(chatID, "🤖 Ya sé facturar en el portal de "+comercio.Nombre+". Lo hago ahora; si pide CAPTCHA te lo mando.")
		go s.ejecutarReceta(chatID, receta)
		return nil
	}

	factura.Estado = domain.EstadoEsperando
	factura.Notas = "Sin receta para el portal " + dominio
	s.facturaRepo.GuardarFactura(factura)
	texto := "🏪 Todavía no sé facturar en el portal de " + comercio.Nombre + " (" + dominio + ")."
	if receta != nil && receta.Estado == domain.RecetaRota {
		texto = "⚠️ El portal de " + comercio.Nombre + " cambió y mi receta ya no funciona."
	}
	s.ofrecerAprendizaje(chatID, texto+"\n\n¿Cómo le hacemos?")
	return nil
}

func (s *FacturacionService) ofrecerAprendizaje(chatID int64, texto string) {
	var opciones []ports.Opcion
	if s.grabador != nil {
		opciones = append(opciones, ports.Opcion{Texto: "🎓 Enséñame (abre el portal en tu Mac)", Dato: "btn_receta_ensenar"})
	}
	if s.agente != nil {
		opciones = append(opciones, ports.Opcion{Texto: "🤖 Que la IA lo intente", Dato: "btn_receta_ia"})
	}
	opciones = append(opciones, ports.Opcion{Texto: "✍️ Lo hago yo", Dato: "btn_receta_manual"})
	s.enviarOpciones(chatID, texto, opciones)
}

func (s *FacturacionService) pendiente(chatID int64) *portalPendiente {
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	return s.rec.pendientes[chatID]
}

// ocupar evita dos ejecuciones a la vez para el mismo chat.
func (s *FacturacionService) ocupar(chatID int64) bool {
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	if s.rec.ocupado[chatID] {
		return false
	}
	s.rec.ocupado[chatID] = true
	return true
}

func (s *FacturacionService) liberar(chatID int64) {
	s.rec.mu.Lock()
	delete(s.rec.ocupado, chatID)
	s.rec.mu.Unlock()
}

// variablesPortal arma los datos de la factura, del usuario y su cuenta del portal.
func (s *FacturacionService) variablesPortal(p *portalPendiente) map[string]string {
	var receptor map[string]interface{}
	if s.usuarioEmisor != nil {
		receptor = s.datosReceptor(s.usuarioEmisor)
	}
	usuario, contrasena := "", ""
	if u, cifrada, err := s.recetaRepo.ObtenerCredencialPortal(s.tenantID, p.dominio); err == nil && cifrada != "" && s.encryptionSvc != nil {
		if c, err := s.encryptionSvc.Descifrar(cifrada); err == nil {
			usuario, contrasena = u, c
		}
	}
	if contrasena == "" && p.comercio.Contrasena != "" && s.encryptionSvc != nil {
		if c, err := s.encryptionSvc.Descifrar(p.comercio.Contrasena); err == nil {
			usuario, contrasena = p.comercio.Usuario, c
		}
	}
	return VariablesDeReceta(p.factura, receptor, p.comercio.PortalURL, "", usuario, contrasena)
}

// manejador conecta la ejecución con el usuario (CAPTCHA) y con la IA (reparar pasos).
func (s *FacturacionService) manejador(chatID int64) ports.ManejadorEjecucion {
	h := ports.ManejadorEjecucion{
		PedirCaptcha: func(imagen []byte) (string, error) {
			canal := make(chan string, 1)
			s.rec.mu.Lock()
			s.rec.captcha[chatID] = canal
			s.rec.mu.Unlock()
			defer func() {
				s.rec.mu.Lock()
				delete(s.rec.captcha, chatID)
				s.rec.mu.Unlock()
			}()
			s.telegram.EnviarDocumento(chatID, imagen, "captcha.png")
			s.telegram.EnviarMensaje(chatID, "🔐 El portal pide un código de seguridad (CAPTCHA). Escríbeme exactamente lo que ves en la imagen.")
			select {
			case r := <-canal:
				return r, nil
			case <-time.After(esperaCaptcha):
				return "", errors.New("no recibí el CAPTCHA a tiempo")
			}
		},
	}
	if s.agente != nil {
		h.Reparar = func(paso domain.PasoReceta, elementos []ports.ElementoPagina) (string, error) {
			i, err := s.agente.ElegirElemento(paso.Descripcion, elementos)
			if err != nil || i < 0 || i >= len(elementos) {
				return "", fmt.Errorf("la IA no encontró el reemplazo de %q: %v", paso.Descripcion, err)
			}
			return elementos[i].Selector, nil
		}
	}
	return h
}

// EsperaCaptcha indica si hay una ejecución esperando el CAPTCHA de este chat.
func (s *FacturacionService) EsperaCaptcha(chatID int64) bool {
	if s.rec == nil {
		return false
	}
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	return s.rec.captcha[chatID] != nil
}

// ResponderCaptcha entrega al portal el CAPTCHA que escribió el usuario.
func (s *FacturacionService) ResponderCaptcha(chatID int64, texto string) bool {
	if s.rec == nil {
		return false
	}
	s.rec.mu.Lock()
	canal := s.rec.captcha[chatID]
	s.rec.mu.Unlock()
	if canal == nil {
		return false
	}
	select {
	case canal <- strings.TrimSpace(texto):
		return true
	default:
		return false
	}
}

// ejecutarReceta sigue la receta aprobada y termina (o explica) la factura.
func (s *FacturacionService) ejecutarReceta(chatID int64, receta *domain.RecetaPortal) {
	if !s.ocupar(chatID) {
		return
	}
	defer s.liberar(chatID)
	p := s.pendiente(chatID)
	if p == nil {
		return
	}
	res, err := s.ejecutor.EjecutarReceta(receta, s.variablesPortal(p), s.manejador(chatID))
	if err == nil {
		for i, sel := range res.PasosReparados {
			receta.Pasos[i].Selector = sel
		}
		receta.Exitos++
		s.recetaRepo.GuardarReceta(receta)
		if len(res.PasosReparados) > 0 {
			s.telegram.EnviarMensaje(chatID, fmt.Sprintf("🔧 El portal cambió; ajusté sola %d paso(s) de la receta.", len(res.PasosReparados)))
		}
		s.terminarConArchivos(chatID, p, res.XML, res.PDF)
		return
	}

	log.Printf("Receta de %s falló: %v", receta.Dominio, err)
	receta.Fallas++
	if strings.Contains(err.Error(), "falta el dato \"usuario_portal\"") || strings.Contains(err.Error(), "falta el dato \"contrasena_portal\"") {
		s.recetaRepo.GuardarReceta(receta)
		s.ofrecerAprendizaje(chatID, "🔑 Este portal pide tu cuenta y todavía no tengo tu usuario y contraseña. Enséñame una vez (factura tú en la ventana) y los guardo cifrados.")
		return
	}
	var fallo *ports.ErrPasoFallido
	if errors.As(err, &fallo) && !strings.Contains(fallo.Detalle, "CAPTCHA") {
		receta.Estado = domain.RecetaRota
	}
	s.recetaRepo.GuardarReceta(receta)
	texto := "❌ No pude terminar la factura en el portal: " + err.Error()
	if res != nil && res.Mensaje != "" {
		texto += "\n\nEl portal decía: «" + recortarTexto(res.Mensaje, 250) + "»"
	}
	s.telegram.EnviarMensaje(chatID, texto)
	s.ofrecerAprendizaje(chatID, "¿Cómo seguimos con esta factura?")
}

func recortarTexto(t string, n int) string {
	if len([]rune(t)) > n {
		return string([]rune(t)[:n]) + "…"
	}
	return t
}

// terminarConArchivos guarda la factura obtenida y la manda al usuario.
func (s *FacturacionService) terminarConArchivos(chatID int64, p *portalPendiente, xml, pdf []byte) {
	s.rec.mu.Lock()
	delete(s.rec.pendientes, chatID)
	s.rec.mu.Unlock()
	if err := s.finalizarFactura(chatID, p.factura, p.comercio, xml, pdf, nil); err != nil {
		log.Printf("Error finalizando factura %d: %v", p.factura.ID, err)
	}
}

// EnsenarPortal abre el portal en una ventana para que el usuario facture y el bot aprenda.
func (s *FacturacionService) EnsenarPortal(chatID int64) {
	if !s.recetasActivas() || s.grabador == nil {
		s.telegram.EnviarMensaje(chatID, "El modo «enséñame» no está disponible.")
		return
	}
	p := s.pendiente(chatID)
	if p == nil {
		s.telegram.EnviarMensaje(chatID, "No tengo ninguna factura pendiente de portal. Mándame primero el ticket.")
		return
	}
	s.rec.mu.Lock()
	if s.rec.grabaciones[chatID] != nil {
		s.rec.mu.Unlock()
		s.telegram.EnviarMensaje(chatID, "Ya hay una ventana abierta. Cuando termines, ciérrala o escríbeme «terminé».")
		return
	}
	s.rec.mu.Unlock()

	sesion, err := s.grabador.IniciarGrabacion(p.comercio.PortalURL)
	if err != nil {
		if errors.Is(err, ports.ErrSinNavegadorVisible) {
			s.telegram.EnviarMensaje(chatID, "El modo «enséñame» abre una ventana, así que solo funciona con el bot corriendo en tu Mac.")
		} else {
			s.telegram.EnviarMensaje(chatID, "❌ No pude abrir el portal: "+err.Error())
		}
		return
	}
	s.rec.mu.Lock()
	s.rec.grabaciones[chatID] = sesion
	s.rec.mu.Unlock()
	s.telegram.EnviarMensaje(chatID, "🎓 Abrí el portal en una ventana de Chrome en tu Mac. Factura como siempre, incluyendo descargar el XML y el PDF. "+
		"Yo voy grabando los pasos (no guardo tus datos en la receta; tu usuario y contraseña del portal se guardan cifrados).\n\n"+
		"Cuando termines, cierra la ventana o escríbeme «terminé».\n\n"+mensajeDatosFactura(p.factura, p.comercio))
	go func() {
		<-sesion.Terminada()
		s.cerrarEnsenanza(chatID)
	}()
}

// EnsenanzaActiva indica si hay una ventana de «enséñame» abierta para este chat.
func (s *FacturacionService) EnsenanzaActiva(chatID int64) bool {
	if s.rec == nil {
		return false
	}
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	return s.rec.grabaciones[chatID] != nil
}

// TerminarEnsenanza cierra la ventana cuando el usuario escribe «terminé».
func (s *FacturacionService) TerminarEnsenanza(chatID int64) {
	s.rec.mu.Lock()
	sesion := s.rec.grabaciones[chatID]
	s.rec.mu.Unlock()
	if sesion != nil {
		s.cerrarEnsenanza(chatID)
	}
}

// cerrarEnsenanza convierte lo grabado en receta (una sola vez por sesión).
func (s *FacturacionService) cerrarEnsenanza(chatID int64) {
	s.rec.mu.Lock()
	sesion := s.rec.grabaciones[chatID]
	delete(s.rec.grabaciones, chatID)
	s.rec.mu.Unlock()
	if sesion == nil {
		return
	}
	xml, pdf := sesion.Descargas()
	eventos, err := sesion.Terminar()
	p := s.pendiente(chatID)
	if err != nil || p == nil {
		s.telegram.EnviarMensaje(chatID, "Cerré la ventana, pero no pude recuperar lo grabado.")
		return
	}
	receta, usuario, contrasena := RecetaDesdeGrabacion(p.comercio.PortalURL, eventos, s.variablesPortal(p))
	receta.Nombre = p.comercio.Nombre
	if contrasena != "" && s.encryptionSvc != nil {
		if cifrada, err := s.encryptionSvc.Cifrar(contrasena); err == nil {
			s.recetaRepo.GuardarCredencialPortal(s.tenantID, p.dominio, usuario, cifrada)
		}
	}
	if xml != nil || pdf != nil {
		s.terminarConArchivos(chatID, p, xml, pdf)
	}
	if !RecetaCompleta(receta) {
		s.telegram.EnviarMensaje(chatID, "No vi que descargaras el XML o el PDF en la ventana, así que no aprendí el proceso completo. Puedes intentarlo otra vez con 🎓 Enséñame.")
		return
	}
	s.proponerReceta(chatID, receta)
}

// ExplorarConIA deja que el agente (modelo local) facture en el portal.
func (s *FacturacionService) ExplorarConIA(chatID int64) {
	if !s.recetasActivas() || s.agente == nil {
		s.telegram.EnviarMensaje(chatID, "El agente de IA no está disponible.")
		return
	}
	p := s.pendiente(chatID)
	if p == nil {
		s.telegram.EnviarMensaje(chatID, "No tengo ninguna factura pendiente de portal. Mándame primero el ticket.")
		return
	}
	if !s.ocupar(chatID) {
		s.telegram.EnviarMensaje(chatID, "Ya estoy trabajando en ese portal, espera un momento.")
		return
	}
	s.telegram.EnviarMensaje(chatID, "🤖 Estoy intentando facturar en el portal con la IA (modelo local). Puede tardar un par de minutos; si pide CAPTCHA te lo mando.")
	go func() {
		defer s.liberar(chatID)
		res, err := s.ejecutor.Explorar(p.comercio.PortalURL, "Generar la factura CFDI del ticket y descargar el XML y el PDF",
			s.variablesPortal(p), s.agente, s.manejador(chatID))
		if err != nil {
			texto := "❌ La IA no pudo completar el portal: " + err.Error()
			if res != nil && res.Mensaje != "" {
				texto += "\n\nEl portal decía: «" + recortarTexto(res.Mensaje, 250) + "»"
			}
			s.telegram.EnviarMensaje(chatID, texto)
			s.ofrecerAprendizaje(chatID, "¿Me enseñas tú o lo haces a mano?")
			return
		}
		receta := &domain.RecetaPortal{Dominio: p.dominio, Nombre: p.comercio.Nombre, Pasos: res.PasosExplorados,
			Origen: "ia", Estado: domain.RecetaBorrador}
		s.terminarConArchivos(chatID, p, res.XML, res.PDF)
		s.proponerReceta(chatID, receta)
	}()
}

// proponerReceta guarda la receta en borrador y pide al usuario aprobarla.
func (s *FacturacionService) proponerReceta(chatID int64, receta *domain.RecetaPortal) {
	if err := s.recetaRepo.GuardarReceta(receta); err != nil {
		log.Printf("No pude guardar la receta de %s: %v", receta.Dominio, err)
		return
	}
	s.rec.mu.Lock()
	s.rec.porAprobar[chatID] = receta
	s.rec.mu.Unlock()
	s.enviarOpciones(chatID, "📚 Aprendí a facturar en "+receta.Dominio+":\n\n"+DescribirReceta(receta)+
		"\n¿Guardo esta receta para hacerlo sola la próxima vez?", []ports.Opcion{
		{Texto: "✅ Guardar receta", Dato: "btn_receta_aprobar"},
		{Texto: "🗑️ Descartar", Dato: "btn_receta_descartar"},
	})
}

// AprobarReceta activa (o descarta) la receta que se acaba de aprender.
func (s *FacturacionService) AprobarReceta(chatID int64, aprobar bool) {
	if s.rec == nil {
		return
	}
	s.rec.mu.Lock()
	receta := s.rec.porAprobar[chatID]
	delete(s.rec.porAprobar, chatID)
	s.rec.mu.Unlock()
	if receta == nil {
		s.telegram.EnviarMensaje(chatID, "No tengo ninguna receta por aprobar.")
		return
	}
	if aprobar {
		receta.Estado = domain.RecetaAprobada
		s.recetaRepo.GuardarReceta(receta)
		s.telegram.EnviarMensaje(chatID, "✅ Guardé la receta de "+receta.Dominio+". La próxima vez facturo en este portal sola.")
		return
	}
	receta.Estado = domain.RecetaRota
	s.recetaRepo.GuardarReceta(receta)
	s.telegram.EnviarMensaje(chatID, "Descarté la receta de "+receta.Dominio+".")
}

// FacturaManual le da al usuario los datos para facturar él mismo.
func (s *FacturacionService) FacturaManual(chatID int64) {
	p := s.pendiente(chatID)
	if p == nil {
		s.telegram.EnviarMensaje(chatID, "No tengo ninguna factura pendiente de portal.")
		return
	}
	s.telegram.EnviarMensaje(chatID, mensajeDatosFactura(p.factura, p.comercio))
}

func (s *FacturacionService) enviarOpciones(chatID int64, texto string, opciones []ports.Opcion) {
	if t, ok := s.telegram.(ports.TelegramConOpciones); ok {
		if err := t.EnviarOpciones(chatID, texto, opciones); err == nil {
			return
		}
	}
	var sb strings.Builder
	sb.WriteString(texto + "\n")
	for _, o := range opciones {
		sb.WriteString("\n• " + o.Texto)
	}
	s.telegram.EnviarMensaje(chatID, sb.String())
}
