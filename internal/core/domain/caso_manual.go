package domain

import "time"

// CasoManual representa un caso que requiere intervención humana del operador (HU-33)
type CasoManual struct {
	ID             int64
	TenantID       int64
	FacturaID      int64          // referencia a la factura asociada
	Comercio       string         // nombre del comercio
	RFCEmisor      string         // RFC del emisor
	Monto          float64        // monto de la factura
	FechaCreacion  time.Time      // cuándo se creó el caso
	FechaVencimiento time.Time   // cuándo vence el SLA (24h)
	Estado         EstadoCasoManual // estado del caso
	TipoCaso       string         // tipo: "fallo_navegacion", "captcha", "fallo_portal", "datos_incompletos", "otro"
	Descripcion    string         // descripción del problema
	ResueltoPor    string         // usuario operador que resolvió
	FechaResolucion *time.Time   // cuándo se resolvió
	NotasResolucion string        // notas de cómo se resolvió
	SLAHoras       int            // horas de SLA (default 24)
}

// EstadoCasoManual define los estados posibles de un caso manual
type EstadoCasoManual string

const (
	EstadoCasoAbierto     EstadoCasoManual = "ABIERTO"
	EstadoCasoEnProceso   EstadoCasoManual = "EN_PROCESO"
	EstadoCasoResuelto    EstadoCasoManual = "RESUELTO"
	EstadoCasoCerrado     EstadoCasoManual = "CERRADO"
	EstadoCasoVencido     EstadoCasoManual = "VENCIDO" // SLA expirado sin resolver
)
