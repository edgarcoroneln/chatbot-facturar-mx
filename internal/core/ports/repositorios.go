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

	// --- HU-33: Casos Manuales ---
	GuardarCasoManual(c *domain.CasoManual) error
	ObtenerCasoManualPorID(id int64, tenantID int64) (*domain.CasoManual, error)
	ListarCasosManuales(tenantID int64, estado domain.EstadoCasoManual) ([]*domain.CasoManual, error)
	ListarCasosVencidos(tenantID int64) ([]*domain.CasoManual, error)
	ActualizarEstadoCasoManual(id int64, estado domain.EstadoCasoManual, resueltoPor string, notas string, tenantID int64) error
	ContarCasosAbiertos(tenantID int64) (int, error)

	// --- HU-34: Métricas de Éxito ---
	GuardarMetricaExito(m *domain.MetricaExito) error
	ObtenerMetricaExito(comercio string, tenantID int64, fecha time.Time) (*domain.MetricaExito, error)
	ListarMetricasExito(tenantID int64, comercio string, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.MetricaExito, error)
	ActualizarMetricaExito(m *domain.MetricaExito) error

	// --- HU-34: Canarios Diarios ---
	GuardarCanarioDiario(c *domain.CanarioDiario) error
	ObtenerCanariosDiarios(tenantID int64, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.CanarioDiario, error)
	ObtenerCanariosPorComercio(comercio string, tenantID int64, limite int) ([]*domain.CanarioDiario, error)
	ContarCanariosFallidosUltimaSemana(tenantID int64) (int, error)
}

// ComercioRepository define el contrato para el catálogo de comercios
type ComercioRepository interface {
	GuardarComercio(c *domain.Comercio) error
	ObtenerComercioPorNombre(nombre string, tenantID int64) (*domain.Comercio, error)
	ListarComercios(tenantID int64) ([]*domain.Comercio, error)
	ObtenerComercioPorPortal(portalURL string, tenantID int64) (*domain.Comercio, error)
	ActualizarPortalComercio(id int64, tenantID int64, portalURL string) error
}

// UsuarioEmisorRepository define el contrato para datos fiscales del usuario
type UsuarioEmisorRepository interface {
	GuardarUsuarioEmisor(u *domain.UsuarioEmisor) error
	ObtenerUsuarioEmisor(tenantID int64) (*domain.UsuarioEmisor, error)
	ExisteUsuarioEmisor(tenantID int64) bool
	ObtenerUsuarioPorChatID(chatID int64) (*domain.UsuarioEmisor, error)
	ObtenerTenantPorChatID(chatID int64) (int64, error)
}

// RFCEmisorRepository define el contrato para múltiples RFC por usuario (HU-38)
type RFCEmisorRepository interface {
	GuardarRFCEmisor(r *domain.RFCEmisor) error
	ObtenerRFCEmisorPorID(id int64, tenantID int64) (*domain.RFCEmisor, error)
	ListarRFCsPorTenant(tenantID int64) ([]*domain.RFCEmisor, error)
	ObtenerRFCPrincipal(tenantID int64) (*domain.RFCEmisor, error)
	EstablecerRFCPrincipal(tenantID int64, rfcID int64) error
	EliminarRFCEmisor(id int64, tenantID int64) error
}

// CasoManualRepository define el contrato para casos manuales de operador (HU-33)
type CasoManualRepository interface {
	GuardarCasoManual(c *domain.CasoManual) error
	ObtenerCasoManualPorID(id int64, tenantID int64) (*domain.CasoManual, error)
	ListarCasosManuales(tenantID int64, estado domain.EstadoCasoManual) ([]*domain.CasoManual, error)
	ListarCasosVencidos(tenantID int64) ([]*domain.CasoManual, error)
	ActualizarEstadoCasoManual(id int64, estado domain.EstadoCasoManual, resueltoPor string, notas string, tenantID int64) error
	ContarCasosAbiertos(tenantID int64) (int, error)
}

// MetricaExitoRepository define el contrato para métricas de éxito por comercio (HU-34)
type MetricaExitoRepository interface {
	GuardarMetricaExito(m *domain.MetricaExito) error
	ObtenerMetricaExito(comercio string, tenantID int64, fecha time.Time) (*domain.MetricaExito, error)
	ListarMetricasExito(tenantID int64, comercio string, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.MetricaExito, error)
	ActualizarMetricaExito(m *domain.MetricaExito) error
}

// CanarioDiarioRepository define el contrato para canarios diarios por portal (HU-34)
type CanarioDiarioRepository interface {
	GuardarCanarioDiario(c *domain.CanarioDiario) error
	ObtenerCanariosDiarios(tenantID int64, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.CanarioDiario, error)
	ObtenerCanariosPorComercio(comercio string, tenantID int64, limite int) ([]*domain.CanarioDiario, error)
	ContarCanariosFallidosUltimaSemana(tenantID int64) (int, error)
}
