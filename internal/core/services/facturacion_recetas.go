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
	"net/url"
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
	rfc      string // RFC al que se factura: la cuenta del portal es de ese RFC (HU-51)
	sucursal string // p. ej. el permiso CRE de la estación
	cuenta   *domain.CuentaPortal
	conIA    bool // el usuario eligió que la IA lo intente: al dar la cuenta se retoma con la IA
	// receta que falló y en qué paso (1 = el primero; 0 = no ha fallado): «enséñame» puede
	// hacer solo el inicio de sesión aprendido y grabar desde ahí.
	receta      *domain.RecetaPortal
	fallaEnPaso int
	// pasos que el bot hizo solo en la ventana de «enséñame»; se anteponen a lo grabado
	prefijo []domain.PasoReceta
}

type estadoRecetas struct {
	mu          sync.Mutex
	captcha     map[int64]chan string
	pendientes  map[int64]*portalPendiente
	grabaciones map[int64]ports.SesionGrabacion
	porAprobar  map[int64]*domain.RecetaPortal
	ocupado     map[int64]bool                   // hay una ejecución/exploración en curso
	capturas    map[int64]*capturaCuenta         // usuario/contraseña que se están pidiendo por chat (HU-51)
	listadas    map[int64][]*domain.CuentaPortal // cuentas mostradas en /mis_portales, para sus botones
}

// SetRecetas conecta el motor de recetas. Sin él se usa la navegación genérica anterior.
func (s *FacturacionService) SetRecetas(repo ports.RecetaRepository, cuentas ports.CuentaPortalRepository, ejecutor ports.EjecutorRecetas, grabador ports.GrabadorRecetas, agente ports.AgenteNavegador) {
	s.recetaRepo, s.cuentasRepo, s.ejecutor, s.grabador, s.agente = repo, cuentas, ejecutor, grabador, agente
	s.rec = &estadoRecetas{
		captcha: map[int64]chan string{}, pendientes: map[int64]*portalPendiente{},
		grabaciones: map[int64]ports.SesionGrabacion{}, porAprobar: map[int64]*domain.RecetaPortal{}, ocupado: map[int64]bool{},
		capturas: map[int64]*capturaCuenta{}, listadas: map[int64][]*domain.CuentaPortal{},
	}
}

func (s *FacturacionService) recetasActivas() bool {
	return s.recetaRepo != nil && s.cuentasRepo != nil && s.ejecutor != nil && s.rec != nil
}

// navegarConReceta decide cómo facturar en el portal: con su receta o preguntando al usuario.
func (s *FacturacionService) navegarConReceta(chatID int64, factura *domain.Factura, comercio *domain.Comercio) error {
	dominio := DominioDe(comercio.PortalURL)
	if dominio == "" {
		s.telegram.EnviarMensaje(chatID, mensajeFacturaManual(factura, comercio))
		return fmt.Errorf("%w: portal sin dirección válida", ErrUsuarioNotificado)
	}
	p := &portalPendiente{factura: factura, comercio: comercio, dominio: dominio,
		rfc: s.rfcDeFactura(factura), sucursal: permisoDeURL(comercio.PortalURL)}
	s.rec.mu.Lock()
	s.rec.pendientes[chatID] = p
	s.rec.mu.Unlock()

	receta, err := s.recetaRepo.ObtenerRecetaPorDominio(dominio)
	if err != nil {
		log.Printf("No pude leer la receta de %s: %v", dominio, err)
	}
	// HU-51: si el portal exige cuenta y este RFC no la tiene, no tiene caso intentar
	if c := s.cuentaDe(p); s.requiereCuenta(dominio, receta) && (c == nil || c.Estado == domain.CuentaRechazada) {
		factura.Estado = domain.EstadoEsperando
		factura.Notas = "El portal " + dominio + " pide cuenta y no hay una guardada para " + p.rfc
		s.facturaRepo.GuardarFactura(factura)
		s.cuentasRepo.SumarBloqueoSinCuenta(dominio)
		s.pedirCuenta(chatID, p, c != nil)
		return nil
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
	if c := s.cuentaDe(p); c != nil && s.encryptionSvc != nil {
		if claro, err := s.encryptionSvc.Descifrar(c.ContrasenaCifrada); err == nil {
			usuario, contrasena = c.Usuario, claro
			p.cuenta = c
		}
	}
	if contrasena == "" && p.comercio.Contrasena != "" && s.encryptionSvc != nil {
		if c, err := s.encryptionSvc.Descifrar(p.comercio.Contrasena); err == nil {
			usuario, contrasena = p.comercio.Usuario, c
		}
	}
	return VariablesDeReceta(p.factura, receptor, p.comercio.PortalURL, p.sucursal, usuario, contrasena)
}

// permisoDeURL toma el permiso CRE de la dirección del portal (las gasolineras lo traen como
// ?PermisoCRE=PL/1751/EXP/ES/2015).
func permisoDeURL(u string) string {
	if parsed, err := url.Parse(u); err == nil {
		for k, v := range parsed.Query() {
			if strings.EqualFold(k, "permisocre") && len(v) > 0 {
				return strings.TrimSpace(v[0])
			}
		}
	}
	return ""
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
		s.marcarCuenta(p, domain.CuentaVerificada)
		if len(res.PasosReparados) > 0 {
			s.telegram.EnviarMensaje(chatID, fmt.Sprintf("🔧 El portal cambió; ajusté sola %d paso(s) de la receta.", len(res.PasosReparados)))
		}
		s.terminarConArchivos(chatID, p, res.XML, res.PDF)
		return
	}

	log.Printf("Receta de %s falló: %v", receta.Dominio, err)
	receta.Fallas++
	if errors.Is(err, ports.ErrRequiereCuenta) || strings.Contains(err.Error(), "falta el dato \"usuario_portal\"") || strings.Contains(err.Error(), "falta el dato \"contrasena_portal\"") {
		receta.Fallas-- // no es falla de la receta: falta la cuenta
		s.recetaRepo.GuardarReceta(receta)
		s.registrarQueRequiereCuenta(p.dominio)
		s.pedirCuenta(chatID, p, false)
		return
	}
	if p.cuenta != nil && res != nil && AccesoRechazado(res.Mensaje) {
		receta.Fallas-- // la receta está bien: el portal no aceptó el usuario o la contraseña
		s.recetaRepo.GuardarReceta(receta)
		s.marcarCuenta(p, domain.CuentaRechazada)
		s.pedirCuenta(chatID, p, true)
		return
	}
	var fallo *ports.ErrPasoFallido
	if errors.As(err, &fallo) {
		p.receta, p.fallaEnPaso = receta, fallo.Indice+1
		if !strings.Contains(fallo.Detalle, "CAPTCHA") {
			receta.Estado = domain.RecetaRota
		}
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
	// Primero los archivos al usuario: que la factura le llegue aunque Drive/Sheets fallen.
	base := strings.ReplaceAll(p.factura.Comercio+"_"+p.factura.Fecha.Format("2006-01-02"), " ", "_")
	if xml != nil {
		s.telegram.EnviarDocumento(chatID, xml, base+".xml")
	}
	if pdf != nil {
		s.telegram.EnviarDocumento(chatID, pdf, base+".pdf")
	}
	if xml == nil || pdf == nil {
		s.telegram.EnviarMensaje(chatID, "⚠️ Solo obtuve uno de los dos archivos (XML o PDF) del portal.")
	}
	if err := s.finalizarFactura(chatID, p.factura, p.comercio, xml, pdf, nil); err != nil {
		log.Printf("Error guardando factura %d en Drive/Sheets: %v", p.factura.ID, err)
		p.factura.Estado = domain.EstadoCompletada
		p.factura.Notas = "Archivos enviados por Telegram; no se guardaron en Drive/Sheets: " + err.Error()
		p.factura.FechaActualiza = time.Now()
		s.facturaRepo.GuardarFactura(p.factura)
		s.telegram.EnviarMensaje(chatID, "✅ Factura lista: te mandé el XML y el PDF aquí. (No pude guardarlos en Google Drive/Sheets: "+err.Error()+")")
	}
}

// PortalEnCurso indica que la factura de este chat sigue en el portal (receta, IA o enséñame),
// y que el usuario ya recibió el aviso de lo que sigue.
func (s *FacturacionService) PortalEnCurso(chatID int64) bool {
	return s.rec != nil && s.pendiente(chatID) != nil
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

	if !s.ocupar(chatID) {
		s.telegram.EnviarMensaje(chatID, "Ya estoy trabajando en ese portal, espera un momento.")
		return
	}
	// Si la receta falló después de iniciar sesión, el bot entra solo y el usuario enseña desde ahí.
	var previos *ports.PasosPrevios
	if login := pasosDeLogin(p.receta); login > 0 && p.fallaEnPaso > login {
		pasos := append([]domain.PasoReceta(nil), p.receta.Pasos[:login]...)
		previos = &ports.PasosPrevios{
			Receta:    &domain.RecetaPortal{Dominio: p.receta.Dominio, Pasos: pasos},
			Vars:      s.variablesPortal(p),
			Manejador: s.manejador(chatID),
		}
		s.telegram.EnviarMensaje(chatID, "🎓 Abro el portal en una ventana de tu Mac e inicio sesión con tu cuenta; si pide CAPTCHA te lo mando por aquí.\n\n"+
			"⏳ No toques la ventana hasta que te avise que ya entré.")
	}
	sesion, err := s.grabador.IniciarGrabacion(p.comercio.PortalURL, previos)
	s.liberar(chatID)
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
	p.prefijo = nil
	if previos != nil && sesion.PreviosHechos() {
		p.prefijo = previos.Receta.Pasos
		s.telegram.EnviarMensaje(chatID, "🎓 Ya inicié sesión en la ventana. Enséñame a partir de aquí: haz la factura como siempre, "+
			"incluyendo descargar el XML y el PDF. El inicio de sesión ya lo sé; solo grabo lo que sigue.\n\n"+
			"Cuando termines, cierra la ventana o escríbeme «terminé».\n\n"+mensajeDatosFactura(p.factura, p.comercio))
		go func() {
			<-sesion.Terminada()
			s.cerrarEnsenanza(chatID)
		}()
		return
	}
	if previos != nil {
		s.telegram.EnviarMensaje(chatID, "No pude iniciar sesión yo solo. La ventana se queda como está: si hace falta, inicia sesión tú y sigue desde ahí.")
	}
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
	if len(p.prefijo) > 0 {
		// El bot hizo el inicio de sesión: la receta es ese inicio + lo que grabó el usuario
		// (sin el «abrir el portal» de la grabación, que ya está en el prefijo).
		grabados := receta.Pasos
		if len(grabados) > 0 && grabados[0].Accion == domain.PasoIr {
			grabados = grabados[1:]
		}
		receta.Pasos = append(append([]domain.PasoReceta(nil), p.prefijo...), grabados...)
		p.prefijo = nil
		if xml != nil || pdf != nil {
			s.marcarCuenta(p, domain.CuentaVerificada)
		}
	}
	faltaUsuario := false
	if contrasena != "" {
		s.registrarQueRequiereCuenta(p.dominio)
		estado := domain.CuentaPorVerificar
		if xml != nil || pdf != nil {
			estado = domain.CuentaVerificada // entró y facturó con ella
		}
		if usuario == "" {
			if c := s.cuentaDe(p); c != nil {
				usuario = c.Usuario
			}
		}
		s.guardarCuenta(p.rfc, p.dominio, "", usuario, contrasena, estado)
		faltaUsuario = usuario == ""
	}
	if xml != nil || pdf != nil {
		s.terminarConArchivos(chatID, p, xml, pdf)
	}
	if !RecetaCompleta(receta) {
		s.telegram.EnviarMensaje(chatID, "No vi que descargaras el XML o el PDF en la ventana, así que no aprendí el proceso completo. Puedes intentarlo otra vez con 🎓 Enséñame.")
	} else {
		s.proponerReceta(chatID, receta)
	}
	if faltaUsuario {
		// se grabó la contraseña pero no el usuario: sin los dos no sirve la cuenta
		s.empezarCaptura(chatID, &capturaCuenta{rfc: p.rfc, dominio: p.dominio, soloUsuario: true})
	}
}

// pasosDeLogin cuenta los pasos del inicio de sesión de la receta: hasta el primer clic después
// de escribir la contraseña. 0 si la receta no inicia sesión.
func pasosDeLogin(r *domain.RecetaPortal) int {
	if r == nil {
		return 0
	}
	contrasena := false
	for i, p := range r.Pasos {
		if p.Accion == domain.PasoLlenar && strings.Contains(p.Valor, "contrasena_portal") {
			contrasena = true
		}
		if contrasena && p.Accion == domain.PasoClic {
			return i + 1
		}
	}
	return 0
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
	p.conIA = true
	go func() {
		defer s.liberar(chatID)
		res, err := s.ejecutor.Explorar(p.comercio.PortalURL, "Generar la factura CFDI del ticket y descargar el XML y el PDF",
			s.variablesPortal(p), s.agente, s.manejador(chatID))
		if errors.Is(err, ports.ErrRequiereCuenta) {
			s.registrarQueRequiereCuenta(p.dominio)
			s.cuentasRepo.SumarBloqueoSinCuenta(p.dominio)
			s.pedirCuenta(chatID, p, false)
			return
		}
		if err != nil && p.cuenta != nil && res != nil && AccesoRechazado(res.Mensaje) {
			s.marcarCuenta(p, domain.CuentaRechazada)
			s.pedirCuenta(chatID, p, true)
			return
		}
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
		if s.requiereCuenta(p.dominio, receta) {
			s.registrarQueRequiereCuenta(p.dominio)
			s.marcarCuenta(p, domain.CuentaVerificada) // la IA entró y facturó con ella
		}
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
