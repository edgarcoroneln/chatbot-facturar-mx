package domain

// Comercio representa un comercio aprendido por el agente
type Comercio struct {
	ID                 int64
	Nombre             string
	PortalURL          string
	RequiereCredencial bool   // true si el portal pide usuario/contraseña
	Usuario            string
	Contrasena         string // debe guardarse cifrada
	CamposFormulario   string // JSON con los campos que pide el portal
	UltimaFacturacion  string // fecha de la última facturación exitosa
	AprendidoEn        string // fecha en que se aprendió el comercio
}
