package sqlite

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"asistente-facturacion/internal/core/domain"
)

// Repository implementa todos los repositorios usando SQLite
type Repository struct {
	db *sql.DB
}

// NewRepository abre o crea la base de datos SQLite
func NewRepository(path string) (*Repository, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	if err := crearTablas(db); err != nil {
		return nil, err
	}

	log.Printf("SQLite inicializado en: %s", path)
	return &Repository{db: db}, nil
}

// Cerrar cierra la conexión a la base de datos
func (r *Repository) Cerrar() error {
	return r.db.Close()
}

// crearTablas crea las tablas si no existen
func crearTablas(db *sql.DB) error {
	tablas := []string{
		`CREATE TABLE IF NOT EXISTS facturas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			comercio TEXT,
			rfc_receptor TEXT,
			nombre_receptor TEXT,
			monto REAL,
			fecha TEXT,
			estado TEXT,
			link_drive_xml TEXT,
			link_drive_pdf TEXT,
			fecha_creacion TEXT,
			fecha_actualiza TEXT,
			reintentos INTEGER DEFAULT 0,
			requiere_correo INTEGER DEFAULT 0,
			correo_comercio TEXT,
			notas TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS comercios (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nombre TEXT UNIQUE,
			portal_url TEXT,
			requiere_credencial INTEGER DEFAULT 0,
			usuario TEXT,
			contrasena TEXT,
			campos_formulario TEXT,
			ultima_facturacion TEXT,
			aprendido_en TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS usuario_emisor (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			rfc TEXT,
			nombre TEXT,
			regimen_fiscal TEXT,
			codigo_postal TEXT,
			correo TEXT,
			configurado INTEGER DEFAULT 0,
			fecha_alta TEXT
		)`,
	}

	for _, tabla := range tablas {
		if _, err := db.Exec(tabla); err != nil {
			return err
		}
	}
	return nil
}

// --- FacturaRepository ---

func (r *Repository) GuardarFactura(f *domain.Factura) error {
	if f.ID > 0 {
		_, err := r.db.Exec(
			`UPDATE facturas SET comercio = ?, rfc_receptor = ?, nombre_receptor = ?, monto = ?, fecha = ?, estado = ?, link_drive_xml = ?, link_drive_pdf = ?, fecha_creacion = ?, fecha_actualiza = ?, reintentos = ?, requiere_correo = ?, correo_comercio = ?, notas = ?
			 WHERE id = ?`,
			f.Comercio, f.RFCReceptor, f.NombreReceptor, f.Monto, f.Fecha.Format("2006-01-02"), f.Estado,
			f.LinkDriveXML, f.LinkDrivePDF, f.FechaCreacion.Format("2006-01-02"), f.FechaActualiza.Format("2006-01-02"),
			f.Reintentos, boolToInt(f.RequiereCorreo), f.CorreoComercio, f.Notas, f.ID,
		)
		return err
	}
	result, err := r.db.Exec(
		`INSERT INTO facturas (comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml, link_drive_pdf, fecha_creacion, fecha_actualiza, reintentos, requiere_correo, correo_comercio, notas)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.Comercio, f.RFCReceptor, f.NombreReceptor, f.Monto, f.Fecha.Format("2006-01-02"), f.Estado,
		f.LinkDriveXML, f.LinkDrivePDF, f.FechaCreacion.Format("2006-01-02"), f.FechaActualiza.Format("2006-01-02"),
		f.Reintentos, boolToInt(f.RequiereCorreo), f.CorreoComercio, f.Notas,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	f.ID = id
	return nil
}

func (r *Repository) ObtenerFacturaPorID(id int64) (*domain.Factura, error) {
	row := r.db.QueryRow(
		`SELECT id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml, link_drive_pdf, fecha_creacion, fecha_actualiza, reintentos, requiere_correo, correo_comercio, notas
		 FROM facturas WHERE id = ?`, id)
	return escanearFactura(row)
}

func (r *Repository) ListarFacturasPorEstado(estado domain.EstadoFactura) ([]*domain.Factura, error) {
	rows, err := r.db.Query(
		`SELECT id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml, link_drive_pdf, fecha_creacion, fecha_actualiza, reintentos, requiere_correo, correo_comercio, notas
		 FROM facturas WHERE estado = ? ORDER BY fecha_creacion DESC`, string(estado))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var facturas []*domain.Factura
	for rows.Next() {
		f, err := escanearFactura(rows)
		if err != nil {
			return nil, err
		}
		facturas = append(facturas, f)
	}
	return facturas, nil
}

func (r *Repository) ListarNuevasDelDia(fecha time.Time) ([]*domain.Factura, error) {
	fechaStr := fecha.Format("2006-01-02")
	rows, err := r.db.Query(
		`SELECT id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml, link_drive_pdf, fecha_creacion, fecha_actualiza, reintentos, requiere_correo, correo_comercio, notas
		 FROM facturas WHERE fecha_creacion = ? ORDER BY fecha_creacion DESC`, fechaStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var facturas []*domain.Factura
	for rows.Next() {
		f, err := escanearFactura(rows)
		if err != nil {
			return nil, err
		}
		facturas = append(facturas, f)
	}
	return facturas, nil
}

func (r *Repository) ActualizarEstadoFactura(id int64, estado domain.EstadoFactura) error {
	_, err := r.db.Exec(`UPDATE facturas SET estado = ?, fecha_actualiza = ? WHERE id = ?`, estado, time.Now().Format("2006-01-02"), id)
	return err
}

func (r *Repository) ActualizarReintentos(id int64, reintentos int) error {
	_, err := r.db.Exec(`UPDATE facturas SET reintentos = ? WHERE id = ?`, reintentos, id)
	return err
}

// --- ComercioRepository ---

func (r *Repository) GuardarComercio(c *domain.Comercio) error {
	result, err := r.db.Exec(
		`INSERT OR REPLACE INTO comercios (nombre, portal_url, requiere_credencial, usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Nombre, c.PortalURL, boolToInt(c.RequiereCredencial), c.Usuario, c.Contrasena, c.CamposFormulario, c.UltimaFacturacion, c.AprendidoEn,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	c.ID = id
	return nil
}

func (r *Repository) ObtenerComercioPorNombre(nombre string) (*domain.Comercio, error) {
	row := r.db.QueryRow(
		`SELECT id, nombre, portal_url, requiere_credencial, usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en
		 FROM comercios WHERE nombre = ?`, nombre)
	return escanearComercio(row)
}

func (r *Repository) ListarComercios() ([]*domain.Comercio, error) {
	rows, err := r.db.Query(
		`SELECT id, nombre, portal_url, requiere_credencial, usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en
		 FROM comercios ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comercios []*domain.Comercio
	for rows.Next() {
		c, err := escanearComercio(rows)
		if err != nil {
			return nil, err
		}
		comercios = append(comercios, c)
	}
	return comercios, nil
}

// --- UsuarioEmisorRepository ---

func (r *Repository) GuardarUsuarioEmisor(u *domain.UsuarioEmisor) error {
	result, err := r.db.Exec(
		`INSERT OR REPLACE INTO usuario_emisor (rfc, nombre, regimen_fiscal, codigo_postal, correo, configurado, fecha_alta)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.RFC, u.Nombre, u.RegimenFiscal, u.CodigoPostal, u.Correo, boolToInt(u.Configurado), u.FechaAlta,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	u.ID = id
	return nil
}

func (r *Repository) ObtenerUsuarioEmisor() (*domain.UsuarioEmisor, error) {
	row := r.db.QueryRow(
		`SELECT id, rfc, nombre, regimen_fiscal, codigo_postal, correo, configurado, fecha_alta
		 FROM usuario_emisor LIMIT 1`)
	return escanearUsuarioEmisor(row)
}

func (r *Repository) ExisteUsuarioEmisor() bool {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM usuario_emisor`).Scan(&count)
	return err == nil && count > 0
}

// scanner es una interfaz que implementan tanto sql.Row como sql.Rows
type scanner interface {
	Scan(dest ...interface{}) error
}

// --- Helpers ---

func escanearFactura(s scanner) (*domain.Factura, error) {
	var f domain.Factura
	var requiereCorreo int
	var reintentos int
	var fechaFecha, fechaCreacion, fechaActualiza interface{}
	err := s.Scan(
		&f.ID, &f.Comercio, &f.RFCReceptor, &f.NombreReceptor, &f.Monto, &fechaFecha,
		&f.Estado, &f.LinkDriveXML, &f.LinkDrivePDF, &fechaCreacion, &fechaActualiza,
		&reintentos, &requiereCorreo, &f.CorreoComercio, &f.Notas,
	)
	if err != nil {
		return nil, err
	}
	f.Reintentos = reintentos
	f.RequiereCorreo = requiereCorreo == 1

	f.Fecha = parsearFecha(fechaFecha)
	f.FechaCreacion = parsearFecha(fechaCreacion)
	f.FechaActualiza = parsearFecha(fechaActualiza)
	return &f, nil
}

func escanearComercio(s scanner) (*domain.Comercio, error) {
	var c domain.Comercio
	var requiereCredencial int
	err := s.Scan(
		&c.ID, &c.Nombre, &c.PortalURL, &requiereCredencial, &c.Usuario, &c.Contrasena,
		&c.CamposFormulario, &c.UltimaFacturacion, &c.AprendidoEn,
	)
	if err != nil {
		return nil, err
	}
	c.RequiereCredencial = requiereCredencial == 1
	return &c, nil
}

func escanearUsuarioEmisor(s scanner) (*domain.UsuarioEmisor, error) {
	var u domain.UsuarioEmisor
	var configurado int
	err := s.Scan(
		&u.ID, &u.RFC, &u.Nombre, &u.RegimenFiscal, &u.CodigoPostal, &u.Correo, &configurado, &u.FechaAlta,
	)
	if err != nil {
		return nil, err
	}
	u.Configurado = configurado == 1
	return &u, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// parsearFecha convierte un valor de SQLite (string, []byte, o time.Time) a time.Time
func parsearFecha(val interface{}) time.Time {
	switch v := val.(type) {
	case time.Time:
		return v
	case string:
		t, err := time.Parse("2006-01-02", v)
		if err == nil {
			return t
		}
	case []byte:
		t, err := time.Parse("2006-01-02", string(v))
		if err == nil {
			return t
		}
	}
	return time.Time{}
}
