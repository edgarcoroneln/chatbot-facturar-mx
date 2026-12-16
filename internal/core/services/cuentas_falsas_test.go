package services

// Repositorio falso generado con qwen3:8b (Ollama local) y revisado.

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

type cuentasFalsas struct {
	mu      sync.Mutex
	sitios  map[string]*domain.SitioFacturacion
	cuentas map[string]*domain.CuentaPortal
}

func nuevasCuentasFalsas() *cuentasFalsas {
	return &cuentasFalsas{
		sitios:  make(map[string]*domain.SitioFacturacion),
		cuentas: make(map[string]*domain.CuentaPortal),
	}
}

func (r *cuentasFalsas) GuardarSitio(s *domain.SitioFacturacion) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.sitios[s.Dominio]; ok {
		if s.Nombre != "" {
			existing.Nombre = s.Nombre
		}
		if s.URLInicio != "" {
			existing.URLInicio = s.URLInicio
		}
		if s.URLAlta != "" {
			existing.URLAlta = s.URLAlta
		}
		if s.Plataforma != "" {
			existing.Plataforma = s.Plataforma
		}
		if s.RequiereCuenta != "" && s.RequiereCuenta != domain.CuentaPorConfirmar {
			existing.RequiereCuenta = s.RequiereCuenta
		}
	} else {
		r.sitios[s.Dominio] = s
	}
	return nil
}

func (r *cuentasFalsas) ObtenerSitio(dominio string) (*domain.SitioFacturacion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if sitio, ok := r.sitios[dominio]; ok {
		return copySitio(sitio), nil
	}
	return nil, nil
}

func (r *cuentasFalsas) SumarBloqueoSinCuenta(dominio string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	sitio, ok := r.sitios[dominio]
	if !ok {
		sitio = &domain.SitioFacturacion{Dominio: dominio}
		r.sitios[dominio] = sitio
	}
	sitio.BloqueosSinCuenta++
	return nil
}

func (r *cuentasFalsas) GuardarCuentaPortal(c *domain.CuentaPortal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copia := *c // upsert completo, como el repositorio real
	if copia.Estado == "" {
		copia.Estado = domain.CuentaPorVerificar
	}
	r.cuentas[fmt.Sprintf("%d|%s|%s|%s", c.TenantID, c.RFC, c.Dominio, c.Sucursal)] = &copia
	return nil
}

func (r *cuentasFalsas) ObtenerCuentaPortal(tenantID int64, rfc, dominio, sucursal string) (*domain.CuentaPortal, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := fmt.Sprintf("%d|%s|%s|%s", tenantID, rfc, dominio, sucursal)
	if cuenta, ok := r.cuentas[key]; ok {
		return copyCuenta(cuenta), nil
	}
	return nil, nil
}

func (r *cuentasFalsas) ListarCuentasPortal(tenantID int64) ([]*domain.CuentaPortal, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var cuentas []*domain.CuentaPortal
	for _, cuenta := range r.cuentas {
		if cuenta.TenantID == tenantID {
			cuentas = append(cuentas, cuenta)
		}
	}

	sort.Slice(cuentas, func(i, j int) bool {
		if cuentas[i].Dominio != cuentas[j].Dominio {
			return cuentas[i].Dominio < cuentas[j].Dominio
		}
		if cuentas[i].RFC != cuentas[j].RFC {
			return cuentas[i].RFC < cuentas[j].RFC
		}
		return cuentas[i].Sucursal < cuentas[j].Sucursal
	})

	result := make([]*domain.CuentaPortal, len(cuentas))
	for i, c := range cuentas {
		result[i] = copyCuenta(c)
	}
	return result, nil
}

func (r *cuentasFalsas) MarcarCuentaPortal(tenantID int64, rfc, dominio, sucursal string, estado domain.EstadoCuenta) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := fmt.Sprintf("%d|%s|%s|%s", tenantID, rfc, dominio, sucursal)
	if cuenta, ok := r.cuentas[key]; ok {
		if cuenta.Estado != estado {
			cuenta.Estado = estado
			return nil
		}
		return fmt.Errorf("cuenta no encontrada o estado no cambia")
	}
	return fmt.Errorf("cuenta no encontrada")
}

func (r *cuentasFalsas) BorrarCuentaPortal(tenantID int64, rfc, dominio, sucursal string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := fmt.Sprintf("%d|%s|%s|%s", tenantID, rfc, dominio, sucursal)
	if _, ok := r.cuentas[key]; ok {
		delete(r.cuentas, key)
		return nil
	}
	return fmt.Errorf("cuenta no encontrada")
}

func (r *cuentasFalsas) BorrarCuentasPortalTenant(tenantID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for key := range r.cuentas {
		if strings.HasPrefix(key, fmt.Sprintf("%d|", tenantID)) {
			delete(r.cuentas, key)
		}
	}
	return nil
}

func copySitio(s *domain.SitioFacturacion) *domain.SitioFacturacion {
	if s == nil {
		return nil
	}
	return &domain.SitioFacturacion{
		Dominio:           s.Dominio,
		Nombre:            s.Nombre,
		URLInicio:         s.URLInicio,
		URLAlta:           s.URLAlta,
		Plataforma:        s.Plataforma,
		RequiereCuenta:    s.RequiereCuenta,
		BloqueosSinCuenta: s.BloqueosSinCuenta,
	}
}

func copyCuenta(c *domain.CuentaPortal) *domain.CuentaPortal {
	if c == nil {
		return nil
	}
	return &domain.CuentaPortal{
		TenantID:          c.TenantID,
		RFC:               c.RFC,
		Dominio:           c.Dominio,
		Sucursal:          c.Sucursal,
		Usuario:           c.Usuario,
		ContrasenaCifrada: c.ContrasenaCifrada,
		Estado:            c.Estado,
	}
}

var _ ports.CuentaPortalRepository = (*cuentasFalsas)(nil)
