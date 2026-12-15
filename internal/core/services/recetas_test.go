package services

import (
	"strings"
	"testing"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

var varsPrueba = map[string]string{
	"portal": "https://portal.ejemplo.mx/", "rfc": "LIR2405255F9", "nombre": "LONAS E IMPRESOS RC", "cp": "52167",
	"folio": "000000123499", "codigo_facturacion": "00847-0065-0CSJME-4", "total": "300.00", "fecha": "11/12/2026",
	"uso_cfdi": "G03", "forma_pago": "Tarjeta de débito",
}

func TestRellenarValor(t *testing.T) {
	v, err := domain.RellenarValor("Folio {{folio}} / {{ total }}", varsPrueba)
	if err != nil || v != "Folio 000000123499 / 300.00" {
		t.Fatalf("%q %v", v, err)
	}
	if _, err := domain.RellenarValor("{{contrasena_portal}}", varsPrueba); err == nil || !strings.Contains(err.Error(), "contrasena_portal") {
		t.Fatalf("debe avisar qué dato falta: %v", err)
	}
}

// Lo que el usuario hizo en el portal se convierte en receta reutilizable: sus datos se vuelven
// variables y la receta no guarda ni su contraseña ni su RFC.
func TestRecetaDesdeGrabacion(t *testing.T) {
	eventos := []ports.EventoGrabado{
		{Tipo: "llenar", Selector: "#usuario", Valor: "yo@correo.mx", TipoCampo: "text", Etiqueta: "Usuario"},
		{Tipo: "llenar", Selector: "#clave", Valor: "S3creta!", TipoCampo: "password", Etiqueta: "Contraseña"},
		{Tipo: "llenar", Selector: "#captcha", Valor: "X7K2", TipoCampo: "text", Etiqueta: "Código de seguridad", ImagenCercana: "#imgCaptcha"},
		{Tipo: "clic", Selector: "#entrar", Etiqueta: "Ingresar"},
		{Tipo: "llenar", Selector: "#folio", Valor: "00000012349", Etiqueta: "Folio"},  // se equivocó...
		{Tipo: "llenar", Selector: "#folio", Valor: "000000123499", Etiqueta: "Folio"}, // ...y corrigió
		{Tipo: "llenar", Selector: "#webid", Valor: "00847 0065 0CSJME 4", Etiqueta: "Web ID"},
		{Tipo: "llenar", Selector: "#total", Valor: "300", Etiqueta: "Total"},
		{Tipo: "llenar", Selector: "#rfc", Valor: "lir2405255f9", Etiqueta: "RFC"},
		{Tipo: "seleccionar", Selector: "#uso", Valor: "G03", Etiqueta: "Uso CFDI"},
		{Tipo: "seleccionar", Selector: "#tipo", Valor: "Persona Moral", Etiqueta: "Tipo"},
		{Tipo: "clic", Selector: "#generar", Etiqueta: "Generar factura"},
		{Tipo: "clic", Selector: "a.xml", Etiqueta: "XML"},
		{Tipo: "descarga", Selector: "a.xml", Valor: "factura.xml"},
		{Tipo: "clic", Selector: "a.pdf", Etiqueta: "PDF"},
		{Tipo: "descarga", Selector: "a.pdf", Valor: "factura.pdf"},
	}
	r, usuario, contrasena := RecetaDesdeGrabacion("https://www.portal.ejemplo.mx/login", eventos, varsPrueba)
	if r.Dominio != "portal.ejemplo.mx" || usuario != "yo@correo.mx" || contrasena != "S3creta!" {
		t.Fatalf("dominio/credenciales: %q %q %q", r.Dominio, usuario, contrasena)
	}
	var valores []string
	for _, p := range r.Pasos {
		valores = append(valores, string(p.Accion)+":"+p.Selector+"="+p.Valor)
	}
	esperado := []string{
		"ir:={{portal}}", "llenar:#usuario={{usuario_portal}}", "llenar:#clave={{contrasena_portal}}", "captcha:#captcha=",
		"clic:#entrar=", "llenar:#folio={{folio}}", "llenar:#webid={{codigo_facturacion}}", "llenar:#total={{total}}",
		"llenar:#rfc={{rfc}}", "seleccionar:#uso={{uso_cfdi}}", "seleccionar:#tipo=Persona Moral", "clic:#generar=",
		"descargar:a.xml=", "descargar:a.pdf=",
	}
	if strings.Join(valores, "\n") != strings.Join(esperado, "\n") {
		t.Fatalf("receta:\n%s\nesperado:\n%s", strings.Join(valores, "\n"), strings.Join(esperado, "\n"))
	}
	if r.Pasos[3].ImagenSelector != "#imgCaptcha" || r.Pasos[12].Tipo != "xml" || r.Pasos[13].Tipo != "pdf" {
		t.Errorf("captcha/descargas: %+v %+v", r.Pasos[3], r.Pasos[12:])
	}
	todo := DescribirReceta(r)
	for _, secreto := range []string{"S3creta", "yo@correo", "LIR2405255F9", "123499"} {
		if strings.Contains(todo, secreto) || strings.Contains(strings.Join(valores, " "), secreto) {
			t.Errorf("la receta no debe guardar datos del usuario (%s)", secreto)
		}
	}
	if !RecetaCompleta(r) || r.Estado != domain.RecetaBorrador {
		t.Error("la receta grabada debe quedar completa y en borrador")
	}
}
