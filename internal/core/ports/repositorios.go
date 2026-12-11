package ports

import (
	"time"

	"asistente-facturacion/internal/core/domain"
)

// FacturaRepository define el contrato para persistencia de facturas
type FacturaRepository interface {
	GuardarFactura(f *domain.Factura) error
	ObtenerFacturaPorID(id int64) (*domain.Factura, error)
	ListarFacturasPorEstado(estado domain.EstadoFactura) ([]*domain.Factura, error)
	ListarNuevasDelDia(fecha time.Time) ([]*domain.Factura, error)
	ActualizarEstadoFactura(id int64, estado domain.EstadoFactura) error
	ActualizarReintentos(id int64, reintentos int) error
	Cerrar() error
}

// ComercioRepository define el contrato para el catálogo de comercios
type ComercioRepository interface {
	GuardarComercio(c *domain.Comercio) error
	ObtenerComercioPorNombre(nombre string) (*domain.Comercio, error)
	ListarComercios() ([]*domain.Comercio, error)
}

// UsuarioEmisorRepository define el contrato para datos fiscales del usuario
type UsuarioEmisorRepository interface {
	GuardarUsuarioEmisor(u *domain.UsuarioEmisor) error
	ObtenerUsuarioEmisor() (*domain.UsuarioEmisor, error)
	ExisteUsuarioEmisor() bool
}
