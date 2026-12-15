package services

import "testing"

func TestValidarRFCMexicano(t *testing.T) {
	tests := []struct {
		rfc  string
		want bool
	}{
		// Persona física: 4 letras + 6 dígitos + 3 alfanuméricos = 13
		{"ABCD123456XYZ", true},
		{"XEXX010101000", true},
		// Persona moral: 3 letras + 6 dígitos + 3 alfanuméricos = 12
		{"ABC123456XYZ", true},
		// Inválidos
		{"", false},
		{"ABCD123456", false},      // 12 chars: 4 letras + 6 dígitos, le faltan 3 alfanuméricos
		{"ABC1234567890", false},   // 13 chars: 3 letras + 6 dígitos + 4 alfanuméricos (sobra 1)
		{"ABCD123456XY", false},    // 12 chars: 4 letras + 6 dígitos + 2 alfanuméricos (le falta 1)
		{"lowercase123XYZ", false}, // 14 chars, largo incorrecto
		{"ABCD123456XY!", false},   // carácter especial
		{"ABCD123456789!", false},  // 14 chars con carácter especial
		{"ABCD12345678", false},    // 12 chars pero 4 letras + 6 dígitos + 2 alfanuméricos
	}
	for _, tt := range tests {
		got := validarRFCMexicano(tt.rfc)
		if got != tt.want {
			t.Errorf("validarRFCMexicano(%q) = %v, want %v", tt.rfc, got, tt.want)
		}
	}
}

func TestValidarCP(t *testing.T) {
	tests := []struct {
		cp   string
		want bool
	}{
		{"01000", true},
		{"12345", true},
		{"00000", true},
		{"", false},
		{"1234", false},
		{"123456", false},
		{"12a45", false},
		{"abcde", false},
	}
	for _, tt := range tests {
		got := validarCP(tt.cp)
		if got != tt.want {
			t.Errorf("validarCP(%q) = %v, want %v", tt.cp, got, tt.want)
		}
	}
}
