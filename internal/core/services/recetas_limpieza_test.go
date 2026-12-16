package services

import (
	"strings"
	"testing"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// Reproduce una grabación real (datos inventados): el usuario se equivocó al iniciar sesión,
// pulsó «Agregar ticket» varias veces, intentó facturar dos veces, corrigió sus datos fiscales y
// al final facturó. La receta debe quedar solo con el camino que funcionó.
func TestRecetaDesdeGrabacion_QuitaReintentosYDesvios(t *testing.T) {
	login := "https://portal.test/?PermisoCRE=PL/1234/EXP/ES/2015&seccion="
	inicio, fiscales, factura := "https://portal.test/Inicio.aspx", "https://portal.test/DatosFiscales.aspx", "https://portal.test/Factura.aspx"
	ll := func(sel, val, url string) ports.EventoGrabado {
		return ports.EventoGrabado{Tipo: "llenar", Selector: sel, Valor: val, URL: url, Etiqueta: sel}
	}
	cl := func(sel, url string) ports.EventoGrabado {
		return ports.EventoGrabado{Tipo: "clic", Selector: sel, URL: url, Etiqueta: sel}
	}
	contra := ll("#pwdUser", "Otra1234", login)
	contra.TipoCampo = "password"
	contraBuena := ll("#pwdUser", "Buena1234", login)
	contraBuena.TipoCampo = "password"
	captcha := ll("#loginCaptcha_CaptchaTextBox", "x7k2p", login)
	estacion := ll("#ctl00_rstation_Input", "PL/1234/EXP/ES/2015: ESTACION PRUEBA", factura)
	estacion.TipoCampo = "autocompletar"
	uso := ports.EventoGrabado{Tipo: "seleccionar", Selector: "#sleUsoCFDI", Valor: "3", Texto: "G03 - Gastos en general", URL: factura}
	eventos := []ports.EventoGrabado{
		ll("#mailUser", "yo@correo.mx", login), contra, captcha,
		cl("#loginControl", login), cl("#loginControl", login), // falló: contraseña mal
		contraBuena, ll("#loginCaptcha_CaptchaTextBox", "q9w8e", login), cl("#loginControl", login),
		cl("#nuevaFactura", inicio), cl("#agregarTicket", factura), cl("#agregarTicket", factura), cl("#agregarTicket", factura),
		cl("#continuar", factura), cl("#facturar", factura), uso, cl("#generar", factura), // falló: datos fiscales
		cl("#datosFiscales", factura), ll("#nf_pM", "MI NOMBRE CORREGIDO", fiscales), cl("#guardar", fiscales),
		cl("#nuevaFactura", fiscales),
		ll("#noTran", "123499", factura), ll("#webId", "00847-0065-0CSJME-4", factura),
		cl("#agregarTicket", factura), cl("#agregarTicket", factura), estacion,
		cl("#continuar", factura), cl("#facturar", factura), uso, cl("#generar", factura),
		{Tipo: "clic", Selector: "#nwDesp", URL: factura}, {Tipo: "descarga", Selector: "#nwDesp", Valor: "f.pdf"},
		{Tipo: "clic", Selector: "#nwXml", URL: factura}, {Tipo: "descarga", Selector: "#nwXml", Valor: "f.xml"},
		cl("#salir", factura), cl("#confirmarSalir", factura),
	}
	vars := map[string]string{"portal": login, "folio": "000000123499", "codigo_facturacion": "00847-0065-0CSJME-4",
		"permiso_cre": "PL/1234/EXP/ES/2015", "uso_cfdi": "G03", "correo": "yo@correo.mx", "nombre": "MI NOMBRE"}

	r, usuario, contrasena := RecetaDesdeGrabacion(login, eventos, vars)
	var pasos []string
	for _, p := range r.Pasos {
		pasos = append(pasos, string(p.Accion)+" "+p.Selector+" "+p.Valor)
	}
	t.Logf("receta:\n%s", strings.Join(pasos, "\n"))
	esperado := []string{
		"ir  {{portal}}",
		"llenar #mailUser {{usuario_portal}}",
		"llenar #pwdUser {{contrasena_portal}}",
		"captcha #loginCaptcha_CaptchaTextBox ",
		"clic #loginControl ",
		"clic #nuevaFactura ",
		"llenar #noTran {{folio|sin_ceros}}",
		"llenar #webId {{codigo_facturacion}}",
		"clic #agregarTicket ",
		"llenar #ctl00_rstation_Input {{permiso_cre}}",
		"clic #continuar ",
		"clic #facturar ",
		"seleccionar #sleUsoCFDI {{uso_cfdi}}",
		"clic #generar ",
		"descargar #nwDesp ",
		"descargar #nwXml ",
	}
	if strings.Join(pasos, "\n") != strings.Join(esperado, "\n") {
		t.Errorf("esperaba:\n%s", strings.Join(esperado, "\n"))
	}
	if usuario != "yo@correo.mx" || contrasena != "Buena1234" {
		t.Errorf("credenciales: %q %q", usuario, contrasena)
	}
	for _, p := range r.Pasos {
		if p.Selector == "#ctl00_rstation_Input" && p.Tipo != "autocompletar" {
			t.Error("la estación debe quedar como autocompletar")
		}
	}
	if v, err := domain.RellenarValor("{{folio|sin_ceros}}", vars); err != nil || v != "123499" {
		t.Errorf("sin_ceros: %q %v", v, err)
	}
}
