package services

import (
	"strings"
	"testing"

	"asistente-facturacion/internal/core/domain"
)

func TestAccesoRechazado(t *testing.T) {
	si := []string{"Usuario o contraseña incorrectos", "Contraseña inválida", "Credenciales incorrectas", "El usuario no existe",
		"Datos de acceso incorrectos", "usuario y/o contraseña no válidos", "Password incorrecto", "Invalid username or password",
		"FacturaGAS Iniciar Sesión. El usuario o la contraseña son incorrectos. Recuperar contraseña"}
	no := []string{"Bienvenido", "Recuperar contraseña", "Ingrese su usuario y contraseña", "Ticket no encontrado",
		"Código de seguridad incorrecto", "El captcha es incorrecto", "Iniciar Sesión Usuario Contraseña Ingresar Crear Cuenta"}
	for _, c := range si {
		if !AccesoRechazado(c) {
			t.Errorf("%q debe contar como acceso rechazado", c)
		}
	}
	for _, c := range no {
		if AccesoRechazado(c) {
			t.Errorf("%q NO es acceso rechazado", c)
		}
	}
}

func TestTextoMisPortales(t *testing.T) {
	if !strings.Contains(TextoMisPortales(nil), "Todavía no tengo cuentas") {
		t.Error("sin cuentas")
	}
	txt := TextoMisPortales([]*domain.CuentaPortal{
		{RFC: "AAA010101AAA", Dominio: "portal.mx", Usuario: "yo@correo.mx", ContrasenaCifrada: "SECRETO", Estado: domain.CuentaVerificada},
		{RFC: "BBB010101BBB", Dominio: "otro.mx", Sucursal: "PL/1/EXP/ES/2015", Usuario: "edgar", Estado: domain.CuentaRechazada},
	})
	for _, debe := range []string{"1. ✅ portal.mx — RFC AAA010101AAA — usuario y***@correo.mx",
		"2. ❌ otro.mx — RFC BBB010101BBB — usuario ed*** — sucursal PL/1/EXP/ES/2015 (el portal la rechazó, actualízala)"} {
		if !strings.Contains(txt, debe) {
			t.Errorf("falta %q en:\n%s", debe, txt)
		}
	}
	if strings.Contains(txt, "SECRETO") || strings.Contains(txt, "yo@correo") {
		t.Error("no debe mostrar la contraseña ni el usuario completo")
	}
}
