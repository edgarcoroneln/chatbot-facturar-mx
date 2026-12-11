package domain

// EstadoFactura define los estados posibles de una factura en el sistema
type EstadoFactura string

const (
	EstadoPendiente   EstadoFactura = "PENDIENTE"
	EstadoCompletada  EstadoFactura = "COMPLETADA"
	EstadoFallida     EstadoFactura = "FALLIDA"
	EstadoEsperando   EstadoFactura = "ESPERANDO_USUARIO"
)
