package services

import (
	"strings"
	"sync"
	"testing"
	"time"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

type repoRecetasFalso struct {
	mu      sync.Mutex
	recetas map[string]*domain.RecetaPortal
	creds   map[string][2]string
}

func (r *repoRecetasFalso) GuardarReceta(x *domain.RecetaPortal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *x
	r.recetas[x.Dominio] = &c
	return nil
}
func (r *repoRecetasFalso) ObtenerRecetaPorDominio(d string) (*domain.RecetaPortal, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if x := r.recetas[d]; x != nil {
		c := *x
		return &c, nil
	}
	return nil, nil
}
func (r *repoRecetasFalso) ListarRecetas() ([]*domain.RecetaPortal, error) { return nil, nil }
func (r *repoRecetasFalso) GuardarCredencialPortal(_ int64, d, u, c string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.creds[d] = [2]string{u, c}
	return nil
}
func (r *repoRecetasFalso) ObtenerCredencialPortal(_ int64, d string) (string, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.creds[d]
	return c[0], c[1], nil
}

// ejecutorFalso pide el CAPTCHA (como un portal real) y regresa la factura.
type ejecutorFalso struct {
	captcha  chan string
	err      error
	mensaje  string
	llamadas int
	vars     map[string]string
}

func (e *ejecutorFalso) EjecutarReceta(_ *domain.RecetaPortal, vars map[string]string, h ports.ManejadorEjecucion) (*ports.ResultadoEjecucion, error) {
	e.llamadas++
	e.vars = vars
	r, err := h.PedirCaptcha([]byte("png"))
	if err != nil {
		return &ports.ResultadoEjecucion{}, err
	}
	e.captcha <- r
	if e.err != nil {
		m := e.mensaje
		if m == "" {
			m = "Ticket no encontrado"
		}
		return &ports.ResultadoEjecucion{Mensaje: m}, e.err
	}
	return &ports.ResultadoEjecucion{XML: []byte("<xml/>"), PDF: []byte("%PDF")}, nil
}
func (e *ejecutorFalso) Explorar(string, string, map[string]string, ports.AgenteNavegador, ports.ManejadorEjecucion) (*ports.ResultadoEjecucion, error) {
	return nil, nil
}

func servicioConRecetas(t *testing.T, receta *domain.RecetaPortal, ej *ejecutorFalso) (*FacturacionService, *MockTelegramService, *repoRecetasFalso) {
	tg := NewMockTelegramService()
	svc := NewFacturacionService(0, NewMockFacturaRepository(), NewMockComercioRepository(), NewMockUsuarioEmisorRepository(), nil,
		tg, NewMockDriveService(false), NewMockSheetsService(false), NewMockCorreoService(), NewMockPlaywrightService(), NewMockLLMService(), nil)
	repo := &repoRecetasFalso{recetas: map[string]*domain.RecetaPortal{}, creds: map[string][2]string{}}
	if receta != nil {
		repo.GuardarReceta(receta)
	}
	svc.SetRecetas(repo, nuevasCuentasFalsas(), ej, nil, nil)
	return svc, tg, repo
}

func esperar(t *testing.T, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("tiempo agotado")
}

func textos(tg *MockTelegramService) string {
	var sb strings.Builder
	for _, m := range tg.ObtenerMensajesEnviados() {
		sb.WriteString(m.texto + "\n")
	}
	return sb.String()
}

func facturaYComercio() (*domain.Factura, *domain.Comercio) {
	return &domain.Factura{ID: 1, Comercio: "SERVICIO VASA 1", Monto: 300, RFCReceptor: "LIR2405255F9", Fecha: time.Now(), FolioTicket: "669692"},
		&domain.Comercio{Nombre: "SERVICIO VASA 1", PortalURL: "https://portal.ejemplo.mx/?x=1"}
}

// Receta aprobada: pide el CAPTCHA por Telegram, recibe la respuesta y manda los archivos aunque
// Drive no esté configurado.
func TestRecetaAprobada_CaptchaYArchivosPorTelegram(t *testing.T) {
	ej := &ejecutorFalso{captcha: make(chan string, 1)}
	svc, tg, repo := servicioConRecetas(t, &domain.RecetaPortal{Dominio: "portal.ejemplo.mx", Estado: domain.RecetaAprobada}, ej)
	f, c := facturaYComercio()
	if err := svc.navegarConReceta(7, f, c); err != nil {
		t.Fatal(err)
	}
	if !svc.PortalEnCurso(7) {
		t.Error("debe marcarse en curso para no mandar «Ticket recibido»")
	}
	esperar(t, func() bool { return svc.EsperaCaptcha(7) })
	if !svc.ResponderCaptcha(7, " AB12 ") {
		t.Fatal("no se entregó el CAPTCHA")
	}
	if r := <-ej.captcha; r != "AB12" {
		t.Errorf("captcha = %q", r)
	}
	esperar(t, func() bool { tg.mu.Lock(); defer tg.mu.Unlock(); return len(tg.documentosEnviados) >= 3 })
	esperar(t, func() bool { return strings.Contains(textos(tg), "Factura lista") })
	if svc.PortalEnCurso(7) {
		t.Error("la factura terminada debe salir de pendientes")
	}
	r, _ := repo.ObtenerRecetaPorDominio("portal.ejemplo.mx")
	if r.Exitos != 1 {
		t.Errorf("éxitos = %d", r.Exitos)
	}
}

// Sin receta: se ofrecen las opciones y no se navega.
func TestSinReceta_OfreceAprender(t *testing.T) {
	svc, tg, _ := servicioConRecetas(t, nil, &ejecutorFalso{captcha: make(chan string, 1)})
	f, c := facturaYComercio()
	if err := svc.navegarConReceta(7, f, c); err != nil {
		t.Fatal(err)
	}
	m := textos(tg)
	if !strings.Contains(m, "Todavía no sé facturar") || !strings.Contains(m, "Lo hago yo") {
		t.Errorf("mensajes: %s", m)
	}
	svc.FacturaManual(7)
	if !strings.Contains(textos(tg), "Folio: 669692") {
		t.Errorf("faltan los datos para facturar a mano: %s", textos(tg))
	}
}

// Un paso falla: la receta queda rota y se ofrece aprender de nuevo.
func TestRecetaFalla_QuedaRota(t *testing.T) {
	ej := &ejecutorFalso{captcha: make(chan string, 1), err: &ports.ErrPasoFallido{Indice: 5, Detalle: "no encontré el botón"}}
	svc, tg, repo := servicioConRecetas(t, &domain.RecetaPortal{Dominio: "portal.ejemplo.mx", Estado: domain.RecetaAprobada}, ej)
	f, c := facturaYComercio()
	svc.navegarConReceta(7, f, c)
	esperar(t, func() bool { return svc.EsperaCaptcha(7) })
	svc.ResponderCaptcha(7, "AB12")
	esperar(t, func() bool { return strings.Contains(textos(tg), "¿Cómo seguimos") })
	r, _ := repo.ObtenerRecetaPorDominio("portal.ejemplo.mx")
	if r.Estado != domain.RecetaRota || r.Fallas != 1 {
		t.Errorf("receta: estado=%s fallas=%d", r.Estado, r.Fallas)
	}
	if !strings.Contains(textos(tg), "Ticket no encontrado") {
		t.Error("debe mostrar lo que decía el portal")
	}
}
