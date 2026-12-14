package domain

// RFCEmisor representa un RFC registrado por un usuario (multiusuario, multi-RFC)
type RFCEmisor struct {
	ID           int64
	TenantID     int64  // aísla los datos por usuario
	RFC          string // RFC con homoclave (12 o 13 caracteres)
	Nombre       string // nombre o razón social asociado a este RFC
	RegimenFiscal string // régimen fiscal del SAT
	CodigoPostal string // código postal del domicilio fiscal
	Correo       string // correo para notificaciones de este RFC
	EsPrincipal  bool   // true si es el RFC favorito/principal usado por defecto
	FechaAlta    string // fecha en que se registró este RFC
	FechaBaja    string // fecha en que se desactivó (soft delete)
	Activo       bool   // true si el RFC está activo para facturar
}
