package ports

import (
	"asistente-facturacion/internal/core/domain"
	"time"
)

// FacturaRepository define el contrato para persistencia de facturas
type FacturaRepository interface {
	Guardar(f *domain.Factura) error
	ObtenerPorID(id int64) (*domain.Factura, error)
	ListarPorEstado(estado domain.EstadoFactura) ([]*domain.Factura, error)
	ListarNuevasDelDia(fecha time.Time) ([]*domain.Factura, error)
	ActualizarEstado(id int64, estado domain.EstadoFactura) error
	ActualizarReintentos(id int64, reintentos int) error
	Cerrar() error
}

// ComercioRepository define el contrato para el catálogo de comercios
type ComercioRepository interface {
	Guardar(c *domain.Comercio) error
	ObtenerPorNombre(nombre string) (*domain.Comercio, error)
	ListarTodos() ([]*domain.Comercio, error)
}

// UsuarioEmisorRepository define el contrato para datos fiscales del usuario
type UsuarioEmisorRepository interface {
	Guardar(u *domain.UsuarioEmisor) error
	Obtener() (*domain.UsuarioEmisor, error)
	Existe() bool
}
