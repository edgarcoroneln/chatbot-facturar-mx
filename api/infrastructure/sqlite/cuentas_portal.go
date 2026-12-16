package sqlite

// HU-51: portales que exigen cuenta y cuentas por RFC.
// Código generado con qwen3:8b (Ollama local) y revisado.

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"asistente-facturacion/internal/core/domain"
)

func (r *Repository) GuardarSitio(s *domain.SitioFacturacion) error {
	now := time.Now().Format(time.RFC3339)
	query := `INSERT INTO sitio_facturacion (dominio, nombre, url_inicio, url_alta, plataforma, requiere_cuenta, actualizada)
              VALUES (?, ?, ?, ?, ?, ?, ?)
              ON CONFLICT(dominio) DO UPDATE SET
              nombre = CASE WHEN excluded.nombre <> '' THEN excluded.nombre ELSE sitio_facturacion.nombre END,
              url_inicio = CASE WHEN excluded.url_inicio <> '' THEN excluded.url_inicio ELSE sitio_facturacion.url_inicio END,
              url_alta = CASE WHEN excluded.url_alta <> '' THEN excluded.url_alta ELSE sitio_facturacion.url_alta END,
              plataforma = CASE WHEN excluded.plataforma <> '' THEN excluded.plataforma ELSE sitio_facturacion.plataforma END,
              requiere_cuenta = CASE WHEN excluded.requiere_cuenta NOT IN ('', 'por_confirmar') THEN excluded.requiere_cuenta ELSE sitio_facturacion.requiere_cuenta END,
              actualizada = ?`
	requiere := s.RequiereCuenta
	if requiere == "" {
		requiere = domain.CuentaPorConfirmar
	}
	_, err := r.db.Exec(query, s.Dominio, s.Nombre, s.URLInicio, s.URLAlta, s.Plataforma, requiere, now, now)
	return err
}

func (r *Repository) ObtenerSitio(dominio string) (*domain.SitioFacturacion, error) {
	var sitio domain.SitioFacturacion
	var actualizada string
	err := r.db.QueryRow(`SELECT dominio, nombre, url_inicio, url_alta, plataforma, requiere_cuenta, bloqueos_sin_cuenta, actualizada
		FROM sitio_facturacion WHERE dominio = ?`, dominio).Scan(
		&sitio.Dominio, &sitio.Nombre, &sitio.URLInicio, &sitio.URLAlta, &sitio.Plataforma,
		&sitio.RequiereCuenta, &sitio.BloqueosSinCuenta, &actualizada,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sitio.Actualizada, _ = time.Parse(time.RFC3339, actualizada)
	return &sitio, nil
}

func (r *Repository) SumarBloqueoSinCuenta(dominio string) error {
	_, err := r.db.Exec("INSERT OR IGNORE INTO sitio_facturacion (dominio) VALUES (?)", dominio)
	if err != nil {
		return err
	}
	_, err = r.db.Exec("UPDATE sitio_facturacion SET bloqueos_sin_cuenta = bloqueos_sin_cuenta + 1 WHERE dominio = ?", dominio)
	return err
}

func (r *Repository) GuardarCuentaPortal(c *domain.CuentaPortal) error {
	now := time.Now().Format(time.RFC3339)
	if c.Estado == "" {
		c.Estado = domain.CuentaPorVerificar
	}
	query := `INSERT INTO cuenta_portal (tenant_id, rfc, dominio, sucursal, usuario, contrasena_cifrada, estado, actualizada)
              VALUES (?, ?, ?, ?, ?, ?, ?, ?)
              ON CONFLICT(tenant_id, rfc, dominio, sucursal) DO UPDATE SET
              usuario = excluded.usuario,
              contrasena_cifrada = excluded.contrasena_cifrada,
              estado = excluded.estado,
              actualizada = excluded.actualizada`
	_, err := r.db.Exec(query, c.TenantID, c.RFC, c.Dominio, c.Sucursal, c.Usuario, c.ContrasenaCifrada, c.Estado, now)
	return err
}

func (r *Repository) ObtenerCuentaPortal(tenantID int64, rfc, dominio, sucursal string) (*domain.CuentaPortal, error) {
	// primero la cuenta de la sucursal; si no hay, la del portal completo (sucursal "")
	for _, suc := range []string{sucursal, ""} {
		c, err := escanearCuentaPortal(r.db.QueryRow(`SELECT `+columnasCuentaPortal+` FROM cuenta_portal
			WHERE tenant_id = ? AND rfc = ? AND dominio = ? AND sucursal = ?`, tenantID, rfc, dominio, suc))
		if err == nil {
			return c, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if suc == "" {
			break
		}
	}
	return nil, nil
}

func (r *Repository) ListarCuentasPortal(tenantID int64) ([]*domain.CuentaPortal, error) {
	rows, err := r.db.Query(`SELECT `+columnasCuentaPortal+` FROM cuenta_portal WHERE tenant_id = ? ORDER BY dominio, rfc, sucursal`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cuentas []*domain.CuentaPortal
	for rows.Next() {
		c, err := escanearCuentaPortal(rows)
		if err != nil {
			return nil, err
		}
		cuentas = append(cuentas, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cuentas, nil
}

func (r *Repository) MarcarCuentaPortal(tenantID int64, rfc, dominio, sucursal string, estado domain.EstadoCuenta) error {
	now := time.Now().Format(time.RFC3339)
	res, err := r.db.Exec("UPDATE cuenta_portal SET estado = ?, actualizada = ? WHERE tenant_id = ? AND rfc = ? AND dominio = ? AND sucursal = ?", estado, now, tenantID, rfc, dominio, sucursal)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("no hay cuenta de %s para %s", dominio, rfc)
	}
	return nil
}

func (r *Repository) BorrarCuentaPortal(tenantID int64, rfc, dominio, sucursal string) error {
	_, err := r.db.Exec("DELETE FROM cuenta_portal WHERE tenant_id = ? AND rfc = ? AND dominio = ? AND sucursal = ?", tenantID, rfc, dominio, sucursal)
	return err
}

func (r *Repository) BorrarCuentasPortalTenant(tenantID int64) error {
	_, err := r.db.Exec("DELETE FROM cuenta_portal WHERE tenant_id = ?", tenantID)
	return err
}

const columnasCuentaPortal = `tenant_id, rfc, dominio, sucursal, usuario, contrasena_cifrada, estado, actualizada`

func escanearCuentaPortal(s scanner) (*domain.CuentaPortal, error) {
	var c domain.CuentaPortal
	var actualizada string
	if err := s.Scan(&c.TenantID, &c.RFC, &c.Dominio, &c.Sucursal, &c.Usuario, &c.ContrasenaCifrada, &c.Estado, &actualizada); err != nil {
		return nil, err
	}
	c.Actualizada, _ = time.Parse(time.RFC3339, actualizada)
	return &c, nil
}
