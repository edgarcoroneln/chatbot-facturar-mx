package domain

import "time"

// Factura representa una factura CFDI en proceso de emisión
type Factura struct {
	ID             int64
	TenantID       int64  // aísla los datos por usuario (multiusuario)
	Comercio       string
	RFCReceptor    string
	NombreReceptor string
	Monto          float64
	Fecha          time.Time
	Estado         EstadoFactura
	LinkDriveXML   string
	LinkDrivePDF   string
	LinkDriveFoto  string // link a la foto del ticket en Drive (HU-36)
	LinkSheets     string
	FechaCreacion  time.Time
	FechaActualiza time.Time
	Reintentos     int
	RequiereCorreo bool   // true si el comercio no tiene portal
	CorreoComercio string // correo del comercio para solicitar factura
	Notas          string // notas de fallas o intervención manual
	FormaPago      string // forma de pago real del ticket (HU-30)
	MetodoPago     string // método de pago (HU-30)
	UsoCFDI        string // uso de CFDI (HU-30)
	EstatusSAT     string // estatus consultado en el SAT (HU-29)
	UUID           string // UUID del CFDI (HU-35)
	RFCEmisorID    int64  // ID del RFCEmisor usado para esta factura (HU-38)

	// Datos impresos en el ticket que el portal del comercio pide para localizar la compra
	FolioTicket       string
	CodigoFacturacion string
	Sucursal          string
	RFCComercio       string
}
