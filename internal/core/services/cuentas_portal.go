package services

// HU-51: cuentas (usuario y contraseña) de cada RFC en los portales que exigen iniciar sesión.
// El bot nunca crea cuentas ni acepta términos: el usuario la crea y aquí solo se guarda cifrada.

import (
	"log"
	"strconv"
	"strings"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// capturaCuenta es la cuenta que se está pidiendo por chat.
type capturaCuenta struct {
	rfc, dominio, sucursal string
	usuario                string
	pideContrasena         bool // ya dio el usuario; falta la contraseña
	soloUsuario            bool // la contraseña ya está guardada (se grabó con «enséñame»)
	reanudar               bool // al terminar, seguir con la factura pendiente
}

// rfcDeFactura: la cuenta del portal es del RFC al que se factura (multi-RFC, HU-38).
func (s *FacturacionService) rfcDeFactura(f *domain.Factura) string {
	if f != nil && f.RFCReceptor != "" {
		return strings.ToUpper(strings.TrimSpace(f.RFCReceptor))
	}
	if s.usuarioEmisor != nil {
		return strings.ToUpper(strings.TrimSpace(s.usuarioEmisor.RFC))
	}
	return ""
}

// requiereCuenta: el portal está registrado como «pide cuenta» o su receta inicia sesión.
func (s *FacturacionService) requiereCuenta(dominio string, receta *domain.RecetaPortal) bool {
	if sitio, err := s.cuentasRepo.ObtenerSitio(dominio); err == nil && sitio != nil && sitio.RequiereCuenta == domain.CuentaRequerida {
		return true
	}
	if receta != nil {
		for _, p := range receta.Pasos {
			if strings.Contains(p.Valor, "contrasena_portal") {
				return true
			}
		}
	}
	return false
}

func (s *FacturacionService) cuentaDe(p *portalPendiente) *domain.CuentaPortal {
	c, err := s.cuentasRepo.ObtenerCuentaPortal(s.tenantID, p.rfc, p.dominio, p.sucursal)
	if err != nil {
		log.Printf("No pude leer la cuenta de %s: %v", p.dominio, err)
	}
	return c
}

func (s *FacturacionService) marcarCuenta(p *portalPendiente, estado domain.EstadoCuenta) {
	if p == nil || p.cuenta == nil {
		return
	}
	if err := s.cuentasRepo.MarcarCuentaPortal(s.tenantID, p.cuenta.RFC, p.cuenta.Dominio, p.cuenta.Sucursal, estado); err != nil {
		log.Printf("No pude marcar la cuenta de %s: %v", p.dominio, err)
	}
}

func (s *FacturacionService) registrarQueRequiereCuenta(dominio string) {
	if err := s.cuentasRepo.GuardarSitio(&domain.SitioFacturacion{Dominio: dominio, RequiereCuenta: domain.CuentaRequerida}); err != nil {
		log.Printf("No pude registrar el portal %s: %v", dominio, err)
	}
}

// guardarCuenta cifra la contraseña y guarda la cuenta del RFC en el portal.
func (s *FacturacionService) guardarCuenta(rfc, dominio, sucursal, usuario, contrasena string, estado domain.EstadoCuenta) error {
	if s.encryptionSvc == nil {
		return errSinCifrado
	}
	cifrada, err := s.encryptionSvc.Cifrar(contrasena)
	if err != nil {
		return err
	}
	return s.cuentasRepo.GuardarCuentaPortal(&domain.CuentaPortal{TenantID: s.tenantID, RFC: rfc, Dominio: dominio,
		Sucursal: sucursal, Usuario: strings.TrimSpace(usuario), ContrasenaCifrada: cifrada, Estado: estado})
}

var errSinCifrado = errorString("no está configurado el cifrado de credenciales (HU-23)")

type errorString string

func (e errorString) Error() string { return string(e) }

// pedirCuenta explica que el portal exige iniciar sesión y ofrece dar la cuenta.
func (s *FacturacionService) pedirCuenta(chatID int64, p *portalPendiente, rechazada bool) {
	nombre := p.comercio.Nombre
	var texto string
	if rechazada {
		texto = "❌ El portal de " + nombre + " no aceptó tu usuario o contraseña (RFC " + p.rfc + "). Actualízalos y sigo con tu factura."
	} else {
		texto = "🔑 El portal de " + nombre + " no permite facturar sin cuenta: pide iniciar sesión, y no tengo tu cuenta de ese portal para el RFC " + p.rfc + ". Sin ella no puedo facturar ahí."
	}
	alta := p.comercio.PortalURL
	if sitio, err := s.cuentasRepo.ObtenerSitio(p.dominio); err == nil && sitio != nil && sitio.URLAlta != "" {
		alta = sitio.URLAlta
	}
	if !rechazada {
		texto += "\n\nSi todavía no tienes cuenta, créala tú (es una sola vez) en:\n" + alta + "\nYo no creo cuentas por ti."
	}
	texto += "\n\nTu usuario y contraseña se guardan cifrados y solo se usan para facturar en ese portal."
	opciones := []ports.Opcion{{Texto: "🔑 Te doy mi usuario y contraseña", Dato: "btn_cuenta_capturar"}}
	if s.grabador != nil {
		opciones = append(opciones, ports.Opcion{Texto: "🎓 Enséñame (entro yo en la ventana)", Dato: "btn_receta_ensenar"})
	}
	opciones = append(opciones, ports.Opcion{Texto: "✍️ Lo hago yo", Dato: "btn_receta_manual"})
	s.enviarOpciones(chatID, texto, opciones)
}

// IniciarCapturaCuenta pide por chat la cuenta del portal de la factura pendiente.
func (s *FacturacionService) IniciarCapturaCuenta(chatID int64) {
	p := s.pendiente(chatID)
	if s.rec == nil || p == nil {
		s.telegram.EnviarMensaje(chatID, "No tengo ninguna factura pendiente de portal. Para guardar o cambiar una cuenta usa /mis_portales.")
		return
	}
	s.empezarCaptura(chatID, &capturaCuenta{rfc: p.rfc, dominio: p.dominio, reanudar: true})
}

func (s *FacturacionService) empezarCaptura(chatID int64, c *capturaCuenta) {
	s.rec.mu.Lock()
	s.rec.capturas[chatID] = c
	s.rec.mu.Unlock()
	texto := "Escríbeme el usuario (o correo) con el que entras a " + c.dominio + " para el RFC " + c.rfc + "."
	if c.soloUsuario {
		texto = "Guardé tu contraseña de " + c.dominio + ", pero no alcancé a ver tu usuario. " + texto
	}
	s.telegram.EnviarMensaje(chatID, texto+"\n\n(Escribe «cancelar» para dejarlo.)")
}

// CapturaCuentaActiva indica que el siguiente mensaje del chat es el usuario o la contraseña de un
// portal (el bot no debe escribirlo en el log).
func (s *FacturacionService) CapturaCuentaActiva(chatID int64) bool {
	if s.rec == nil {
		return false
	}
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	return s.rec.capturas[chatID] != nil
}

// RecibirDatoCuenta recibe el usuario o la contraseña. Regresa true cuando el mensaje traía la
// contraseña: el bot debe borrarlo del chat.
func (s *FacturacionService) RecibirDatoCuenta(chatID int64, texto string) bool {
	s.rec.mu.Lock()
	c := s.rec.capturas[chatID]
	s.rec.mu.Unlock()
	if c == nil {
		return false
	}
	terminar := func() {
		s.rec.mu.Lock()
		delete(s.rec.capturas, chatID)
		s.rec.mu.Unlock()
	}
	if !c.pideContrasena && strings.EqualFold(strings.TrimSpace(texto), "cancelar") {
		terminar()
		s.telegram.EnviarMensaje(chatID, "Listo, no guardé nada.")
		return false
	}

	if !c.pideContrasena {
		c.usuario = strings.TrimSpace(texto)
		if c.usuario == "" {
			s.telegram.EnviarMensaje(chatID, "No vi el usuario. Escríbemelo, por favor.")
			return false
		}
		if c.soloUsuario {
			terminar()
			cuenta, err := s.cuentasRepo.ObtenerCuentaPortal(s.tenantID, c.rfc, c.dominio, c.sucursal)
			if err != nil || cuenta == nil {
				s.telegram.EnviarMensaje(chatID, "No encontré tu contraseña guardada; usa /mis_portales para guardar la cuenta completa.")
				return false
			}
			cuenta.Usuario = c.usuario
			s.cuentasRepo.GuardarCuentaPortal(cuenta)
			s.telegram.EnviarMensaje(chatID, "✅ Guardé tu usuario de "+c.dominio+".")
			return false
		}
		c.pideContrasena = true
		s.telegram.EnviarMensaje(chatID, "Ahora escríbeme tu contraseña de "+c.dominio+". En cuanto la lea borro tu mensaje del chat.")
		return false
	}

	terminar()
	contrasena := strings.TrimRight(texto, "\r\n")
	if err := s.guardarCuenta(c.rfc, c.dominio, c.sucursal, c.usuario, contrasena, domain.CuentaPorVerificar); err != nil {
		log.Printf("No pude guardar la cuenta de %s: %v", c.dominio, err)
		s.telegram.EnviarMensaje(chatID, "❌ No pude guardar tu cuenta: "+err.Error())
		return true
	}
	s.registrarQueRequiereCuenta(c.dominio)
	s.telegram.EnviarMensaje(chatID, "🔐 Guardé cifrada tu cuenta de "+c.dominio+" (RFC "+c.rfc+") y borré tu mensaje con la contraseña. Se verifica la primera vez que facture con ella.")
	if c.reanudar {
		s.reanudarPortal(chatID)
	}
	return true
}

// reanudarPortal sigue con la factura pendiente después de guardar la cuenta.
func (s *FacturacionService) reanudarPortal(chatID int64) {
	p := s.pendiente(chatID)
	if p == nil {
		return
	}
	receta, _ := s.recetaRepo.ObtenerRecetaPorDominio(p.dominio)
	if receta != nil && receta.Estado == domain.RecetaAprobada {
		s.telegram.EnviarMensaje(chatID, "🤖 Sigo con tu factura de "+p.comercio.Nombre+"; si el portal pide CAPTCHA te lo mando.")
		go s.ejecutarReceta(chatID, receta)
		return
	}
	if p.conIA && s.agente != nil {
		s.ExplorarConIA(chatID) // retomar con la IA, ahora con la cuenta
		return
	}
	s.ofrecerAprendizaje(chatID, "Ya tengo tu cuenta. ¿Cómo facturamos en el portal de "+p.comercio.Nombre+"?")
}

// MisPortales muestra las cuentas guardadas con botones para actualizarlas o borrarlas.
func (s *FacturacionService) MisPortales(chatID int64) {
	if s.cuentasRepo == nil || s.rec == nil {
		s.telegram.EnviarMensaje(chatID, "Las cuentas de portales no están disponibles.")
		return
	}
	cuentas, err := s.cuentasRepo.ListarCuentasPortal(s.tenantID)
	if err != nil {
		s.telegram.EnviarMensaje(chatID, "❌ No pude leer tus cuentas: "+err.Error())
		return
	}
	s.rec.mu.Lock()
	s.rec.listadas[chatID] = cuentas
	s.rec.mu.Unlock()
	if len(cuentas) == 0 {
		s.telegram.EnviarMensaje(chatID, TextoMisPortales(nil))
		return
	}
	var opciones []ports.Opcion
	for i := range cuentas {
		n := strconv.Itoa(i + 1)
		opciones = append(opciones,
			ports.Opcion{Texto: "🔄 Actualizar la " + n, Dato: "btn_cuenta_act_" + n},
			ports.Opcion{Texto: "🗑️ Borrar la " + n, Dato: "btn_cuenta_del_" + n})
	}
	s.enviarOpciones(chatID, TextoMisPortales(cuentas), opciones)
}

func (s *FacturacionService) cuentaListada(chatID int64, n int) *domain.CuentaPortal {
	if s.rec == nil {
		return nil
	}
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	l := s.rec.listadas[chatID]
	if n < 1 || n > len(l) {
		return nil
	}
	return l[n-1]
}

// ActualizarCuentaListada pide de nuevo el usuario y la contraseña de la cuenta n de /mis_portales.
func (s *FacturacionService) ActualizarCuentaListada(chatID int64, n int) {
	c := s.cuentaListada(chatID, n)
	if c == nil {
		s.MisPortales(chatID)
		return
	}
	p := s.pendiente(chatID)
	s.empezarCaptura(chatID, &capturaCuenta{rfc: c.RFC, dominio: c.Dominio, sucursal: c.Sucursal,
		reanudar: p != nil && p.dominio == c.Dominio && p.rfc == c.RFC})
}

// BorrarCuentaListada borra la cuenta n de /mis_portales.
func (s *FacturacionService) BorrarCuentaListada(chatID int64, n int) {
	c := s.cuentaListada(chatID, n)
	if c == nil {
		s.MisPortales(chatID)
		return
	}
	if err := s.cuentasRepo.BorrarCuentaPortal(s.tenantID, c.RFC, c.Dominio, c.Sucursal); err != nil {
		s.telegram.EnviarMensaje(chatID, "❌ No pude borrarla: "+err.Error())
		return
	}
	s.telegram.EnviarMensaje(chatID, "🗑️ Borré tu cuenta de "+c.Dominio+" (RFC "+c.RFC+").")
}

// BorrarCuentasPortal borra todas las cuentas del usuario (/borrar_cuenta, HU-22).
func (s *FacturacionService) BorrarCuentasPortal() error {
	if s.cuentasRepo == nil {
		return nil
	}
	return s.cuentasRepo.BorrarCuentasPortalTenant(s.tenantID)
}

// ocupadoPor indica si hay una ejecución en curso para el chat.
func (s *FacturacionService) ocupadoPor(chatID int64) bool {
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	return s.rec.ocupado[chatID]
}
