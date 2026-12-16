package services

import (
	"strings"
	"sync"
	"testing"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

type sesionGrabacionFalsa struct {
	terminada chan struct{}
	eventos   []ports.EventoGrabado
	previos   bool
	una       sync.Once
}

func (s *sesionGrabacionFalsa) Terminada() <-chan struct{} { return s.terminada }
func (s *sesionGrabacionFalsa) Terminar() ([]ports.EventoGrabado, error) {
	s.una.Do(func() { close(s.terminada) })
	return s.eventos, nil
}
func (s *sesionGrabacionFalsa) Descargas() ([]byte, []byte) { return []byte("<xml/>"), []byte("%PDF") }
func (s *sesionGrabacionFalsa) PreviosHechos() bool         { return s.previos }

type grabadorFalso struct {
	mu      sync.Mutex
	previos *ports.PasosPrevios
	sesion  *sesionGrabacionFalsa
}

func (g *grabadorFalso) IniciarGrabacion(_ string, previos *ports.PasosPrevios) (ports.SesionGrabacion, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.previos = previos
	g.sesion.previos = previos != nil
	return g.sesion, nil
}

func recetaConLogin() *domain.RecetaPortal {
	return &domain.RecetaPortal{Dominio: "portal.ejemplo.mx", Estado: domain.RecetaAprobada, Pasos: []domain.PasoReceta{
		{Accion: domain.PasoIr, Valor: "{{portal}}"},
		{Accion: domain.PasoLlenar, Selector: "#usuario", Valor: "{{usuario_portal}}"},
		{Accion: domain.PasoLlenar, Selector: "#clave", Valor: "{{contrasena_portal}}"},
		{Accion: domain.PasoCaptcha, Selector: "#codigo"},
		{Accion: domain.PasoClic, Selector: "#entrar"},
		{Accion: domain.PasoClic, Selector: `a:has-text("Nueva factura")`},
		{Accion: domain.PasoLlenar, Selector: "#folio", Valor: "{{folio}}"},
	}}
}

func TestPasosDeLogin(t *testing.T) {
	if n := pasosDeLogin(recetaConLogin()); n != 5 {
		t.Errorf("pasos de login = %d, se esperaban 5 (hasta el clic en Ingresar)", n)
	}
	sinLogin := &domain.RecetaPortal{Pasos: []domain.PasoReceta{{Accion: domain.PasoIr}, {Accion: domain.PasoClic, Selector: "#x"}}}
	if n := pasosDeLogin(sinLogin); n != 0 {
		t.Errorf("sin contraseña no hay login, dio %d", n)
	}
	if pasosDeLogin(nil) != 0 {
		t.Error("nil debe dar 0")
	}
}

// La receta falla después del login: «enséñame» hace el login solo y la receta nueva es ese
// login + lo que grabó el usuario.
func TestEnsename_DesdeElLogin(t *testing.T) {
	ej := &ejecutorFalso{captcha: make(chan string, 1), err: &ports.ErrPasoFallido{Indice: 6, Detalle: "no encontré el folio"}}
	cifrado, err := NewEncryptionService([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	tg := NewMockTelegramService()
	svc := NewFacturacionService(0, NewMockFacturaRepository(), NewMockComercioRepository(), NewMockUsuarioEmisorRepository(), nil,
		tg, NewMockDriveService(false), NewMockSheetsService(false), NewMockCorreoService(), NewMockPlaywrightService(), NewMockLLMService(), cifrado)
	repo := &repoRecetasFalso{recetas: map[string]*domain.RecetaPortal{}, creds: map[string][2]string{}}
	repo.GuardarReceta(recetaConLogin())
	grab := &grabadorFalso{sesion: &sesionGrabacionFalsa{terminada: make(chan struct{}), eventos: []ports.EventoGrabado{
		{Tipo: "clic", Selector: "#nueva", Etiqueta: "Nueva factura", Momento: 1},
		{Tipo: "llenar", Selector: "#folio", Valor: "669692", Etiqueta: "Folio", Momento: 2},
		{Tipo: "clic", Selector: "#generar", Etiqueta: "Generar", Momento: 3},
		{Tipo: "descarga", Selector: "#xml", Valor: "f.xml", Momento: 4},
		{Tipo: "descarga", Selector: "#pdf", Valor: "f.pdf", Momento: 5},
	}}}
	svc.SetRecetas(repo, nuevasCuentasFalsas(), ej, grab, nil)
	if err := svc.guardarCuenta("LIR2405255F9", "portal.ejemplo.mx", "", "yo@correo.mx", "S3creta!", domain.CuentaVerificada); err != nil {
		t.Fatal(err)
	}

	f, c := facturaYComercio()
	if err := svc.navegarConReceta(7, f, c); err != nil {
		t.Fatal(err)
	}
	esperar(t, func() bool { return svc.EsperaCaptcha(7) })
	svc.ResponderCaptcha(7, "AB12")
	<-ej.captcha
	esperar(t, func() bool { p := svc.pendiente(7); return p != nil && !svc.ocupadoPor(7) && p.fallaEnPaso == 7 })

	svc.EnsenarPortal(7)
	grab.mu.Lock()
	previos := grab.previos
	grab.mu.Unlock()
	if previos == nil || len(previos.Receta.Pasos) != 5 {
		t.Fatalf("el bot debía hacer solo los 5 pasos del login, previos = %+v", previos)
	}
	if !strings.Contains(textos(tg), "Ya inicié sesión") {
		t.Errorf("faltó avisar que ya inició sesión:\n%s", textos(tg))
	}

	svc.TerminarEnsenanza(7)
	r, _ := repo.ObtenerRecetaPorDominio("portal.ejemplo.mx")
	if r == nil || len(r.Pasos) < 8 {
		t.Fatalf("receta resultante: %+v", r)
	}
	if r.Pasos[0].Accion != domain.PasoIr || r.Pasos[2].Valor != "{{contrasena_portal}}" || r.Pasos[4].Selector != "#entrar" {
		t.Errorf("la receta debe empezar con el login aprendido: %s", DescribirReceta(r))
	}
	for i, p := range r.Pasos[1:] {
		if p.Accion == domain.PasoIr {
			t.Errorf("paso %d: «abrir el portal» repetido: %s", i+2, DescribirReceta(r))
		}
	}
	if r.Pasos[5].Selector != "#nueva" || r.Pasos[6].Valor != "{{folio}}" {
		t.Errorf("después del login van los pasos grabados: %s", DescribirReceta(r))
	}
}
