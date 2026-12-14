package domain

// Comercio representa un comercio aprendido por el agente
type Comercio struct {
	ID                 int64
	TenantID           int64  // aísla los datos por usuario (multiusuario)
	Nombre             string
	PortalURL          string
	DominioOficial     string // dominio oficial para lista blanca anti-phishing (HU-32)
	PlazoFacturacionDias int   // plazo en días para facturar (HU-27)
	RequiereCredencial bool   // true si el portal pide usuario/contraseña
	Usuario            string
	Contrasena         string // debe guardarse cifrada (HU-23)
	CamposFormulario   string // JSON con los campos que pide el portal
	UltimaFacturacion  string // fecha de la última facturación exitosa
	AprendidoEn        string // fecha en que se aprendió el comercio
	TasaExito          float64 // métrica de éxito por comercio (HU-34)
}
