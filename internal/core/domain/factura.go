package domain

import "time"

// Factura representa una factura CFDI en proceso de emisión
type Factura struct {
	ID             int64
	Comercio       string
	RFCReceptor    string
	NombreReceptor string
	Monto          float64
	Fecha          time.Time
	Estado         EstadoFactura
	LinkDriveXML   string
	LinkDrivePDF   string
	LinkSheets     string
	FechaCreacion  time.Time
	FechaActualiza time.Time
	Reintentos     int
	RequiereCorreo bool   // true si el comercio no tiene portal
	CorreoComercio string // correo del comercio para solicitar factura
	Notas          string // notas de fallas o intervención manual
}
