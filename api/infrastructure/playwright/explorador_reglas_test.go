package playwright

import (
	"testing"

	"asistente-facturacion/internal/core/ports"
)

func TestVariablePorEtiqueta(t *testing.T) {
	casos := []struct {
		tipo, etiqueta string
		login          bool
		esperado       string
	}{
		{"input", "Folio de ticket", false, "folio"},
		{"input", "Web ID", false, "codigo_facturacion"},
		{"input", "WEBID", false, "codigo_facturacion"},
		{"input", "Código de facturación", false, "codigo_facturacion"},
		{"input", "No. de Ticket", false, "folio"},
		{"input", "Total", false, "total"},
		{"input", "Importe", false, "total"},
		{"input", "RFC", false, "rfc"},
		{"input", "RFC de la estación", false, "rfc_comercio"},
		{"select", "Uso de CFDI", false, "uso_cfdi"},
		{"input", "Razón social", false, "nombre"},
		{"input", "Código postal", false, "cp"},
		{"select", "Régimen fiscal", false, "regimen"},
		{"input", "Correo electrónico", false, "correo"},
		{"input", "Correo electrónico", true, "usuario_portal"},
		{"input", "Usuario", true, "usuario_portal"},
		{"password", "Contraseña", true, "contrasena_portal"},
		{"input", "Teléfono", false, ""},
	}
	for _, c := range casos {
		got := variablePorEtiqueta(ports.ElementoPagina{Tipo: c.tipo, Etiqueta: c.etiqueta}, c.login)
		if got != c.esperado {
			t.Errorf("%s %q (login=%v) -> %q, esperado %q", c.tipo, c.etiqueta, c.login, got, c.esperado)
		}
	}
}
