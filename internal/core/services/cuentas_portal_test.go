package services

import (
	"strings"
	"testing"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// servicioConCuentas: portal cuya receta inicia sesión (pide cuenta), con cifrado real.
func servicioConCuentas(t *testing.T, ej *ejecutorFalso) (*FacturacionService, *MockTelegramService, *cuentasFalsas) {
	t.Helper()
	cifrado, err := NewEncryptionService([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	tg := NewMockTelegramService()
	svc := NewFacturacionService(0, NewMockFacturaRepository(), NewMockComercioRepository(), NewMockUsuarioEmisorRepository(), nil,
		tg, NewMockDriveService(false), NewMockSheetsService(false), NewMockCorreoService(), NewMockPlaywrightService(), NewMockLLMService(), cifrado)
	repo := &repoRecetasFalso{recetas: map[string]*domain.RecetaPortal{}, creds: map[string][2]string{}}
	repo.GuardarReceta(&domain.RecetaPortal{Dominio: "portal.ejemplo.mx", Estado: domain.RecetaAprobada, Pasos: []domain.PasoReceta{
		{Accion: domain.PasoIr, Valor: "{{portal}}"},
		{Accion: domain.PasoLlenar, Selector: "#u", Valor: "{{usuario_portal}}"},
		{Accion: domain.PasoLlenar, Selector: "#p", Valor: "{{contrasena_portal}}"},
	}})
	cuentas := nuevasCuentasFalsas()
	svc.SetRecetas(repo, cuentas, ej, nil, nil)
	return svc, tg, cuentas
}

// Sin cuenta no se intenta el portal: se pide la cuenta, se guarda cifrada con el RFC de la factura,
// se reanuda la factura y, al salir bien, la cuenta queda verificada.
func TestCuentaFaltante_SePideSeGuardaYSeReanuda(t *testing.T) {
	ej := &ejecutorFalso{captcha: make(chan string, 1)}
	svc, tg, cuentas := servicioConCuentas(t, ej)
	f, c := facturaYComercio()
	if err := svc.navegarConReceta(7, f, c); err != nil {
		t.Fatal(err)
	}
	if ej.llamadas != 0 {
		t.Fatal("sin cuenta no debe intentar el portal")
	}
	if m := textos(tg); !strings.Contains(m, "no permite facturar sin cuenta") || !strings.Contains(m, "LIR2405255F9") {
		t.Fatalf("debe pedir la cuenta del RFC: %s", m)
	}
	if sitio, _ := cuentas.ObtenerSitio("portal.ejemplo.mx"); sitio == nil || sitio.BloqueosSinCuenta != 1 {
		t.Errorf("debe contar el ticket detenido por falta de cuenta: %+v", sitio)
	}

	svc.IniciarCapturaCuenta(7)
	if !svc.CapturaCuentaActiva(7) {
		t.Fatal("debe esperar el usuario")
	}
	if svc.RecibirDatoCuenta(7, "yo@correo.mx") {
		t.Error("el usuario no se borra del chat")
	}
	if !svc.RecibirDatoCuenta(7, "S3creta!") {
		t.Error("el mensaje con la contraseña debe borrarse")
	}
	cuenta, _ := cuentas.ObtenerCuentaPortal(0, "LIR2405255F9", "portal.ejemplo.mx", "")
	if cuenta == nil || cuenta.Usuario != "yo@correo.mx" || cuenta.ContrasenaCifrada == "" || cuenta.ContrasenaCifrada == "S3creta!" {
		t.Fatalf("la cuenta debe guardarse cifrada: %+v", cuenta)
	}
	if strings.Contains(textos(tg), "S3creta!") {
		t.Error("la contraseña nunca debe aparecer en los mensajes")
	}

	// se reanuda sola: pide el CAPTCHA, factura y verifica la cuenta
	esperar(t, func() bool { return svc.EsperaCaptcha(7) })
	svc.ResponderCaptcha(7, "AB12")
	<-ej.captcha
	esperar(t, func() bool { return strings.Contains(textos(tg), "Factura lista") })
	if ej.vars["usuario_portal"] != "yo@correo.mx" || ej.vars["contrasena_portal"] != "S3creta!" {
		t.Errorf("la receta debe recibir la cuenta descifrada")
	}
	esperar(t, func() bool {
		c, _ := cuentas.ObtenerCuentaPortal(0, "LIR2405255F9", "portal.ejemplo.mx", "")
		return c.Estado == domain.CuentaVerificada
	})
	// otro RFC del mismo usuario no tiene esa cuenta
	if c, _ := cuentas.ObtenerCuentaPortal(0, "OTRO010101AAA", "portal.ejemplo.mx", ""); c != nil {
		t.Error("las cuentas son por RFC")
	}
}

// El portal rechaza la contraseña: la cuenta se marca rechazada, la receta no cuenta como rota y se
// pide actualizarla. Mientras siga rechazada no se vuelve a intentar.
func TestCuentaRechazada_SePideActualizar(t *testing.T) {
	ej := &ejecutorFalso{captcha: make(chan string, 1), err: &ports.ErrPasoFallido{Indice: 3, Detalle: "no encontré Nueva factura"},
		mensaje: "Iniciar Sesión. Usuario o contraseña incorrectos."}
	svc, tg, cuentas := servicioConCuentas(t, ej)
	if err := svc.guardarCuenta("LIR2405255F9", "portal.ejemplo.mx", "", "yo@correo.mx", "Vieja1", domain.CuentaVerificada); err != nil {
		t.Fatal(err)
	}
	f, c := facturaYComercio()
	svc.navegarConReceta(7, f, c)
	esperar(t, func() bool { return svc.EsperaCaptcha(7) })
	svc.ResponderCaptcha(7, "AB12")
	<-ej.captcha
	esperar(t, func() bool { return strings.Contains(textos(tg), "no aceptó tu usuario o contraseña") })
	cuenta, _ := cuentas.ObtenerCuentaPortal(0, "LIR2405255F9", "portal.ejemplo.mx", "")
	if cuenta.Estado != domain.CuentaRechazada {
		t.Fatalf("estado = %s", cuenta.Estado)
	}
	receta, _ := svc.recetaRepo.ObtenerRecetaPorDominio("portal.ejemplo.mx")
	if receta.Estado != domain.RecetaAprobada || receta.Fallas != 0 {
		t.Errorf("una cuenta rechazada no rompe la receta: %s fallas=%d", receta.Estado, receta.Fallas)
	}
	esperar(t, func() bool { return !svc.ocupadoPor(7) })
	svc.navegarConReceta(7, f, c)
	if ej.llamadas != 1 {
		t.Error("con la cuenta rechazada no debe volver a intentar")
	}
}

func TestMisPortales_ListaActualizaYBorra(t *testing.T) {
	svc, tg, cuentas := servicioConCuentas(t, &ejecutorFalso{captcha: make(chan string, 1)})
	svc.guardarCuenta("LIR2405255F9", "portal.ejemplo.mx", "", "yo@correo.mx", "S3creta!", domain.CuentaVerificada)
	svc.MisPortales(7)
	if m := textos(tg); !strings.Contains(m, "1. ✅ portal.ejemplo.mx") || strings.Contains(m, "S3creta!") {
		t.Fatalf("lista: %s", m)
	}
	svc.ActualizarCuentaListada(7, 1)
	svc.RecibirDatoCuenta(7, "nuevo@correo.mx")
	svc.RecibirDatoCuenta(7, "Nueva2!")
	if c, _ := cuentas.ObtenerCuentaPortal(0, "LIR2405255F9", "portal.ejemplo.mx", ""); c.Usuario != "nuevo@correo.mx" || c.Estado != domain.CuentaPorVerificar {
		t.Errorf("actualizar: %+v", c)
	}
	svc.BorrarCuentaListada(7, 1)
	if l, _ := cuentas.ListarCuentasPortal(0); len(l) != 0 {
		t.Error("debe borrarla")
	}
}

// agenteNulo solo existe para que el servicio ofrezca la IA (el ejecutorIA no lo usa).
type agenteNulo struct{}

func (agenteNulo) SiguienteAccion(string, []string, []ports.ElementoPagina, string, []string) (ports.AccionAgente, error) {
	return ports.AccionAgente{Accion: "terminar"}, nil
}
func (agenteNulo) ElegirElemento(string, []ports.ElementoPagina) (int, error) { return -1, nil }

// ejecutorIA imita al agente: sin cuenta se detiene en el inicio de sesión; con cuenta factura.
type ejecutorIA struct {
	ejecutorFalso
	exploraciones int
}

func (e *ejecutorIA) Explorar(_, _ string, vars map[string]string, _ ports.AgenteNavegador, _ ports.ManejadorEjecucion) (*ports.ResultadoEjecucion, error) {
	e.exploraciones++
	if vars["contrasena_portal"] == "" {
		return &ports.ResultadoEjecucion{Mensaje: "Iniciar Sesión"}, ports.ErrRequiereCuenta
	}
	return &ports.ResultadoEjecucion{XML: []byte("<xml/>"), PDF: []byte("%PDF"), PasosExplorados: []domain.PasoReceta{
		{Accion: domain.PasoIr, Valor: "{{portal}}"}, {Accion: domain.PasoLlenar, Selector: "#u", Valor: "{{usuario_portal}}"},
		{Accion: domain.PasoLlenar, Selector: "#p", Valor: "{{contrasena_portal}}"}, {Accion: domain.PasoDescargar, Selector: "#pdf", Tipo: "pdf"},
	}}, nil
}

// Portal nuevo sin receta: la IA llega al inicio de sesión, pide la cuenta, y al darla retoma sola,
// factura, propone la receta y deja la cuenta verificada.
func TestIA_PideCuentaYRetoma(t *testing.T) {
	ej := &ejecutorIA{ejecutorFalso: ejecutorFalso{captcha: make(chan string, 1)}}
	cifrado, _ := NewEncryptionService([]byte("0123456789abcdef0123456789abcdef"))
	tg := NewMockTelegramService()
	svc := NewFacturacionService(0, NewMockFacturaRepository(), NewMockComercioRepository(), NewMockUsuarioEmisorRepository(), nil,
		tg, NewMockDriveService(false), NewMockSheetsService(false), NewMockCorreoService(), NewMockPlaywrightService(), NewMockLLMService(), cifrado)
	cuentas := nuevasCuentasFalsas()
	svc.SetRecetas(&repoRecetasFalso{recetas: map[string]*domain.RecetaPortal{}, creds: map[string][2]string{}}, cuentas, ej, nil, agenteNulo{})
	f, c := facturaYComercio()
	svc.navegarConReceta(7, f, c) // sin receta: ofrece opciones
	svc.ExplorarConIA(7)
	esperar(t, func() bool { return strings.Contains(textos(tg), "no permite facturar sin cuenta") })
	esperar(t, func() bool { return !svc.ocupadoPor(7) })
	if s, _ := cuentas.ObtenerSitio("portal.ejemplo.mx"); s == nil || s.RequiereCuenta != domain.CuentaRequerida {
		t.Fatalf("el portal debe quedar como «requiere cuenta»: %+v", s)
	}
	svc.IniciarCapturaCuenta(7)
	svc.RecibirDatoCuenta(7, "yo@correo.mx")
	svc.RecibirDatoCuenta(7, "S3creta!")
	esperar(t, func() bool { return strings.Contains(textos(tg), "Guardo esta receta") })
	if ej.exploraciones != 2 {
		t.Errorf("la IA debe retomarse sola: %d exploraciones", ej.exploraciones)
	}
	esperar(t, func() bool {
		c, _ := cuentas.ObtenerCuentaPortal(0, "LIR2405255F9", "portal.ejemplo.mx", "")
		return c != nil && c.Estado == domain.CuentaVerificada
	})
}
