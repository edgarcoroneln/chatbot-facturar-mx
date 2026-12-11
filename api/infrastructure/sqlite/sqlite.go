package sqlite

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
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

// Close cierra la conexión a la base de datos
func (r *Repository) Close() error {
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

// Implementación de FacturaRepository

func (r *Repository) Guardar(f *domain.Factura) error {
	_, err := r.db.Exec(
		`INSERT INTO facturas (comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml, link_drive_pdf, fecha_creacion, fecha_actualiza, reintentos, requiere_correo, correo_comercio, notas)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.Comercio, f.RFCReceptor, f.NombreReceptor, f.Monto, f.Fecha.Format("2006-01-02"), f.Estado,
		f.LinkDriveXML, f.LinkDrivePDF, f.FechaCreacion.Format("2006-01-02"), f.FechaActualiza.Format("2006-01-02"),
		f.Reintentos, boolToInt(f.RequiereCorreo), f.CorreoComercio, f.Notas,
	)
	return err
}

func (r *Repository) ObtenerPorID(id int64) (*domain.Factura, error) {
	return nil, nil // placeholder
}

func (r *Repository) ListarPorEstado(estado domain.EstadoFactura) ([]*domain.Factura, error) {
	return nil, nil // placeholder
}

func (r *Repository) ListarNuevasDelDia(fecha time.Time) ([]*domain.Factura, error) {
	return nil, nil // placeholder
}

func (r *Repository) ActualizarEstado(id int64, estado domain.EstadoFactura) error {
	_, err := r.db.Exec(`UPDATE facturas SET estado = ?, fecha_actualiza = ? WHERE id = ?`, estado, time.Now().Format("2006-01-02"), id)
	return err
}

func (r *Repository) ActualizarReintentos(id int64, reintentos int) error {
	_, err := r.db.Exec(`UPDATE facturas SET reintentos = ? WHERE id = ?`, reintentos, id)
	return err
}

func (r *Repository) Cerrar() error {
	return r.db.Close()
}

// Implementación de ComercioRepository

func (r *Repository) Guardar(c *domain.Comercio) error {
	_, err := r.db.Exec(
		`INSERT OR REPLACE INTO comercios (nombre, portal_url, requiere_credencial, usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Nombre, c.PortalURL, boolToInt(c.RequiereCredencial), c.Usuario, c.Contrasena, c.CamposFormulario, c.UltimaFacturacion, c.AprendidoEn,
	)
	return err
}

func (r *Repository) ObtenerPorNombre(nombre string) (*domain.Comercio, error) {
	return nil, nil // placeholder
}

func (r *Repository) ListarTodos() ([]*domain.Comercio, error) {
	return nil, nil // placeholder
}

// Implementación de UsuarioEmisorRepository

func (r *Repository) Guardar(u *domain.UsuarioEmisor) error {
	_, err := r.db.Exec(
		`INSERT OR REPLACE INTO usuario_emisor (rfc, nombre, regimen_fiscal, codigo_postal, correo, configurado, fecha_alta)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.RFC, u.Nombre, u.RegimenFiscal, u.CodigoPostal, u.Correo, boolToInt(u.Configurado), u.FechaAlta,
	)
	return err
}

func (r *Repository) Obtener() (*domain.UsuarioEmisor, error) {
	return nil, nil // placeholder
}

func (r *Repository) Existe() bool {
	return false // placeholder
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
