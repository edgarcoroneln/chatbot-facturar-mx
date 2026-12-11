package domain

// UsuarioEmisor representa los datos fiscales del usuario que emite CFDI
type UsuarioEmisor struct {
	ID           int64
	RFC          string
	Nombre       string
	RegimenFiscal string
	CodigoPostal string
	Correo       string
	Configurado  bool   // true si ya completó el onboarding
	FechaAlta    string
}
