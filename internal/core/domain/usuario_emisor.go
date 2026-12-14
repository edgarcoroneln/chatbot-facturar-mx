package domain

// UsuarioEmisor representa los datos fiscales del usuario que emite CFDI
type UsuarioEmisor struct {
	ID           int64
	TenantID     int64  // aísla los datos por usuario (multiusuario)
	RFC          string
	Nombre       string
	RegimenFiscal string
	CodigoPostal string
	Correo       string
	Configurado  bool   // true si ya completó el onboarding
	FechaAlta    string
	DriveCarpetaID  string // ID de carpeta de Google Drive del usuario (HU-18/21)
	SheetsID        string // ID de hoja de Google Sheets del usuario (HU-20/21)
	ChatID          int64  // chat_id de Telegram del usuario (HU-21)
	Plan            string // plan actual: gratis, prepago, profesional, negocio, despacho (HU-24)
	CuotaRestante   int    // cuotas restantes en el plan actual (HU-24)
	ConsentimientoPrivacidad bool // si aceptó el aviso de privacidad (HU-22)
	FechaConsentimiento string // fecha en que aceptó el aviso (HU-22)
}
