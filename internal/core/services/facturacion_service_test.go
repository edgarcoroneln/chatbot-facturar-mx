package services

import (
	"testing"
)

func TestValidarDatos(t *testing.T) {
	s := &FacturacionService{}

	tests := []struct {
		datos    map[string]interface{}
		wantOk   bool
		wantFalt []string
	}{
		{
			datos: map[string]interface{}{
				"rfc_receptor":   "XEXX010101000",
				"nombre_receptor": "Juan Perez",
				"monto":          100.50,
				"fecha":          "2026-12-10",
				"comercio":       "Walmart",
			},
			wantOk:   true,
			wantFalt: nil,
		},
		{
			datos: map[string]interface{}{
				"nombre_receptor": "Juan Perez",
				"monto":           100.50,
				"fecha":           "2026-12-10",
				"comercio":        "Walmart",
			},
			wantOk:   false,
			wantFalt: []string{"RFC del receptor"},
		},
		{
			datos: map[string]interface{}{
				"rfc_receptor":  "XEXX010101000",
				"monto":         100.50,
				"fecha":         "2026-12-10",
				"comercio":      "Walmart",
			},
			wantOk:   false,
			wantFalt: []string{"Nombre del receptor"},
		},
		{
			datos: map[string]interface{}{
				"rfc_receptor":  "XEXX010101000",
				"nombre_receptor": "Juan Perez",
				"fecha":         "2026-12-10",
				"comercio":      "Walmart",
			},
			wantOk:   false,
			wantFalt: []string{"Monto"},
		},
		{
			datos: map[string]interface{}{
				"rfc_receptor":  "XEXX010101000",
				"nombre_receptor": "Juan Perez",
				"monto":         100.50,
				"comercio":      "Walmart",
			},
			wantOk:   false,
			wantFalt: []string{"Fecha"},
		},
		{
			datos: map[string]interface{}{
				"rfc_receptor":  "XEXX010101000",
				"nombre_receptor": "Juan Perez",
				"monto":         100.50,
				"fecha":         "2026-12-10",
			},
			wantOk:   false,
			wantFalt: []string{"Nombre del comercio"},
		},
		{
			datos: map[string]interface{}{},
			wantOk: false,
			wantFalt: []string{"RFC del receptor", "Nombre del receptor", "Monto", "Fecha", "Nombre del comercio"},
		},
	}
	for _, tt := range tests {
		gotOk, gotFalt := s.validarDatos(tt.datos)
		if gotOk != tt.wantOk {
			t.Errorf("validarDatos() gotOk = %v, want %v", gotOk, tt.wantOk)
		}
		if len(gotFalt) != len(tt.wantFalt) {
			t.Errorf("validarDatos() faltantes = %v, want %v", gotFalt, tt.wantFalt)
		}
	}
}

func TestFormatMonto(t *testing.T) {
	got := formatMonto(123.45)
	want := "123.45"
	if got != want {
		t.Errorf("formatMonto(123.45) = %q, want %q", got, want)
	}
	got = formatMonto(0)
	want = "0.00"
	if got != want {
		t.Errorf("formatMonto(0) = %q, want %q", got, want)
	}
	got = formatMonto(999.9)
	want = "999.90"
	if got != want {
		t.Errorf("formatMonto(999.9) = %q, want %q", got, want)
	}
}
