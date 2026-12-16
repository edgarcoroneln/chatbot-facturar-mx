package services

// HU-51: textos y detección de acceso rechazado en portales con cuenta.

import (
	"regexp"
	"strconv"
	"strings"

	"asistente-facturacion/internal/core/domain"
)

var (
	// "usuario o contraseña incorrectos", "contraseña inválida", "credenciales incorrectas"...
	reAccesoRechazado = regexp.MustCompile(`(usuario|contrasena|password|clave|credencial(es)?|datos de acceso)[^.\n]{0,30}(incorrect|invalid|no valid|erron|no coincid)` +
		`|(incorrect|invalid)[^.\n]{0,15}(usuario|contrasena|password|username|credencial)` +
		`|usuario no (existe|registrado|encontrado)|el usuario no existe|acceso denegado`)
	// lo que habla del CAPTCHA no es un problema de la cuenta
	reEsCaptcha      = regexp.MustCompile(`captcha|codigo de seguridad|codigo de verificacion|imagen`)
	sinAcentosAcceso = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
)

// AccesoRechazado indica si el portal dice que el usuario o la contraseña no son válidos.
func AccesoRechazado(textoPagina string) bool {
	t := sinAcentosAcceso.Replace(strings.ToLower(textoPagina))
	for _, frase := range regexp.MustCompile(`[.\n!]`).Split(t, -1) {
		if reAccesoRechazado.MatchString(frase) && !reEsCaptcha.MatchString(frase) {
			return true
		}
	}
	return false
}

// TextoMisPortales describe las cuentas guardadas (nunca muestra la contraseña).
func TextoMisPortales(cuentas []*domain.CuentaPortal) string {
	if len(cuentas) == 0 {
		return "🔑 Todavía no tengo cuentas de portales guardadas.\n\nCuando un portal pida iniciar sesión te pediré tu usuario y contraseña una sola vez y los guardaré cifrados."
	}
	var sb strings.Builder
	sb.WriteString("🔑 Tus cuentas en portales de facturación:\n")
	for i, c := range cuentas {
		icono, nota := "⏳", " (se verifica en la próxima factura)"
		switch c.Estado {
		case domain.CuentaVerificada:
			icono, nota = "✅", ""
		case domain.CuentaRechazada:
			icono, nota = "❌", " (el portal la rechazó, actualízala)"
		}
		usuario := enmascararUsuario(c.Usuario)
		if c.Usuario == "" {
			usuario = "sin usuario"
		}
		sb.WriteString("\n" + strconv.Itoa(i+1) + ". " + icono + " " + c.Dominio + " — RFC " + c.RFC + " — usuario " + usuario)
		if c.Sucursal != "" {
			sb.WriteString(" — sucursal " + c.Sucursal)
		}
		sb.WriteString(nota)
	}
	sb.WriteString("\n\nUsa los botones para actualizar o borrar una cuenta.")
	return sb.String()
}

// enmascararUsuario: "yo@correo.mx" -> "y***@correo.mx"; "edgar" -> "ed***".
func enmascararUsuario(u string) string {
	r := []rune(u)
	if i := strings.Index(u, "@"); i > 0 {
		return string(r[:1]) + "***" + u[i:]
	}
	if len(r) <= 2 {
		return "***"
	}
	return string(r[:2]) + "***"
}
