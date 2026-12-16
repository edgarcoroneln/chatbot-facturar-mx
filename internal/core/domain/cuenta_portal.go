package domain

import "time"

// HU-51: portales de facturación que exigen cuenta (usuario y contraseña).

// RequiereCuenta indica si un portal pide iniciar sesión para facturar.
type RequiereCuenta string

const (
	CuentaPorConfirmar RequiereCuenta = "por_confirmar"
	CuentaRequerida    RequiereCuenta = "si"
	CuentaNoRequerida  RequiereCuenta = "no"
)

// SitioFacturacion es un portal de facturación (por dominio). Lo comparten todos los comercios y
// sucursales que lo usan; p. ej. FacturaGAS sirve a todas las estaciones G500.
type SitioFacturacion struct {
	Dominio           string
	Nombre            string
	URLInicio         string // pantalla de inicio de sesión
	URLAlta           string // dónde se crea la cuenta
	Plataforma        string // p. ej. "FacturaGAS / ControlGAS"
	RequiereCuenta    RequiereCuenta
	BloqueosSinCuenta int // tickets detenidos porque el usuario no tenía cuenta (métrica HU-34)
	Actualizada       time.Time
}

// EstadoCuenta de la cuenta del usuario en un portal.
type EstadoCuenta string

const (
	CuentaPorVerificar EstadoCuenta = "por_verificar"
	CuentaVerificada   EstadoCuenta = "verificada"
	CuentaRechazada    EstadoCuenta = "rechazada"
)

// CuentaPortal es la cuenta de un RFC del usuario en un portal. Sucursal vacía = sirve para todo
// el portal; con sucursal (p. ej. el permiso CRE) es una cuenta solo para esa sucursal.
type CuentaPortal struct {
	TenantID          int64
	RFC               string
	Dominio           string
	Sucursal          string
	Usuario           string
	ContrasenaCifrada string // cifrada con EncryptionService (HU-23); nunca en claro
	Estado            EstadoCuenta
	Actualizada       time.Time
}
