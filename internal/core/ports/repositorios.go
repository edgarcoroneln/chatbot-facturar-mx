package ports

import (
	"time"

	"asistente-facturacion/internal/core/domain"
)

// FacturaRepository define el contrato para persistencia de facturas
type FacturaRepository interface {
	GuardarFactura(f *domain.Factura) error
	ObtenerFacturaPorID(id int64, tenantID int64) (*domain.Factura, error)
	ListarFacturasPorEstado(estado domain.EstadoFactura, tenantID int64) ([]*domain.Factura, error)
	ListarNuevasDelDia(fecha time.Time, tenantID int64) ([]*domain.Factura, error)
	ActualizarEstadoFactura(id int64, estado domain.EstadoFactura, tenantID int64) error
	ActualizarReintentos(id int64, reintentos int, tenantID int64) error
	Cerrar() error
}

// ComercioRepository define el contrato para el catálogo de comercios
type ComercioRepository interface {
	GuardarComercio(c *domain.Comercio) error
	ObtenerComercioPorNombre(nombre string, tenantID int64) (*domain.Comercio, error)
	ListarComercios(tenantID int64) ([]*domain.Comercio, error)
	ObtenerComercioPorPortal(portalURL string, tenantID int64) (*domain.Comercio, error)
}

// UsuarioEmisorRepository define el contrato para datos fiscales del usuario
type UsuarioEmisorRepository interface {
	GuardarUsuarioEmisor(u *domain.UsuarioEmisor) error
	ObtenerUsuarioEmisor(tenantID int64) (*domain.UsuarioEmisor, error)
	ExisteUsuarioEmisor(tenantID int64) bool
	ObtenerUsuarioPorChatID(chatID int64) (*domain.UsuarioEmisor, error)
	ObtenerTenantPorChatID(chatID int64) (int64, error)
}
