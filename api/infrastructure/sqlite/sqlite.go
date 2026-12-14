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

// crearTablas crea las tablas si no existen, con soporte multiusuario (tenant_id)
func crearTablas(db *sql.DB) error {
	tablas := []string{
		`CREATE TABLE IF NOT EXISTS facturas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			comercio TEXT,
			rfc_receptor TEXT,
			nombre_receptor TEXT,
			monto REAL,
			fecha TEXT,
			estado TEXT,
			link_drive_xml TEXT,
			link_drive_pdf TEXT,
			link_drive_foto TEXT,
			fecha_creacion TEXT,
			fecha_actualiza TEXT,
			reintentos INTEGER DEFAULT 0,
			requiere_correo INTEGER DEFAULT 0,
			correo_comercio TEXT,
			notas TEXT,
			forma_pago TEXT,
			metodo_pago TEXT,
			uso_cfdi TEXT,
			estatus_sat TEXT,
			uuid TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_facturas_tenant ON facturas(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_facturas_estado_tenant ON facturas(estado, tenant_id)`,
		`CREATE TABLE IF NOT EXISTS comercios (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			nombre TEXT,
			portal_url TEXT,
			dominio_oficial TEXT,
			plazo_facturacion_dias INTEGER DEFAULT 30,
			requiere_credencial INTEGER DEFAULT 0,
			usuario TEXT,
			contrasena TEXT,
			campos_formulario TEXT,
			ultima_facturacion TEXT,
			aprendido_en TEXT,
			tasa_exito REAL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_comercios_tenant ON comercios(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_comercios_nombre_tenant ON comercios(nombre, tenant_id)`,
		`CREATE TABLE IF NOT EXISTS usuario_emisor (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			chat_id INTEGER UNIQUE,
			rfc TEXT,
			nombre TEXT,
			regimen_fiscal TEXT,
			codigo_postal TEXT,
			correo TEXT,
			configurado INTEGER DEFAULT 0,
			fecha_alta TEXT,
			drive_carpeta_id TEXT,
			sheets_id TEXT,
			plan TEXT DEFAULT 'gratis',
			cuota_restante INTEGER DEFAULT 3,
			consentimiento_privacidad INTEGER DEFAULT 0,
			fecha_consentimiento TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_usuario_tenant ON usuario_emisor(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_usuario_chat_id ON usuario_emisor(chat_id)`,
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
			`UPDATE facturas SET comercio = ?, rfc_receptor = ?, nombre_receptor = ?, monto = ?, fecha = ?, estado = ?,
				link_drive_xml = ?, link_drive_pdf = ?, link_drive_foto = ?, fecha_creacion = ?, fecha_actualiza = ?,
				reintentos = ?, requiere_correo = ?, correo_comercio = ?, notas = ?, forma_pago = ?, metodo_pago = ?,
				uso_cfdi = ?, estatus_sat = ?, uuid = ?
			 WHERE id = ? AND tenant_id = ?`,
			f.Comercio, f.RFCReceptor, f.NombreReceptor, f.Monto, f.Fecha.Format("2006-01-02"), f.Estado,
			f.LinkDriveXML, f.LinkDrivePDF, f.LinkDriveFoto, f.FechaCreacion.Format("2006-01-02"), f.FechaActualiza.Format("2006-01-02"),
			f.Reintentos, boolToInt(f.RequiereCorreo), f.CorreoComercio, f.Notas, f.FormaPago, f.MetodoPago,
			f.UsoCFDI, f.EstatusSAT, f.UUID, f.ID, f.TenantID,
		)
		return err
	}
	result, err := r.db.Exec(
		`INSERT INTO facturas (tenant_id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml,
			link_drive_pdf, link_drive_foto, fecha_creacion, fecha_actualiza, reintentos, requiere_correo, correo_comercio,
			notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.TenantID, f.Comercio, f.RFCReceptor, f.NombreReceptor, f.Monto, f.Fecha.Format("2006-01-02"), f.Estado,
		f.LinkDriveXML, f.LinkDrivePDF, f.LinkDriveFoto, f.FechaCreacion.Format("2006-01-02"), f.FechaActualiza.Format("2006-01-02"),
		f.Reintentos, boolToInt(f.RequiereCorreo), f.CorreoComercio, f.Notas, f.FormaPago, f.MetodoPago,
		f.UsoCFDI, f.EstatusSAT, f.UUID,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	f.ID = id
	return nil
}

func (r *Repository) ObtenerFacturaPorID(id int64, tenantID int64) (*domain.Factura, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml,
			link_drive_pdf, link_drive_foto, fecha_creacion, fecha_actualiza, reintentos, requiere_correo,
			correo_comercio, notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid
		 FROM facturas WHERE id = ? AND tenant_id = ?`, id, tenantID)
	return escanearFactura(row)
}

func (r *Repository) ListarFacturasPorEstado(estado domain.EstadoFactura, tenantID int64) ([]*domain.Factura, error) {
	rows, err := r.db.Query(
		`SELECT id, tenant_id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml,
			link_drive_pdf, link_drive_foto, fecha_creacion, fecha_actualiza, reintentos, requiere_correo,
			correo_comercio, notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid
		 FROM facturas WHERE estado = ? AND tenant_id = ? ORDER BY fecha_creacion DESC`, string(estado), tenantID)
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

func (r *Repository) ListarNuevasDelDia(fecha time.Time, tenantID int64) ([]*domain.Factura, error) {
	fechaStr := fecha.Format("2006-01-02")
	rows, err := r.db.Query(
		`SELECT id, tenant_id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml,
			link_drive_pdf, link_drive_foto, fecha_creacion, fecha_actualiza, reintentos, requiere_correo,
			correo_comercio, notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid
		 FROM facturas WHERE fecha_creacion = ? AND tenant_id = ? ORDER BY fecha_creacion DESC`, fechaStr, tenantID)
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

func (r *Repository) ActualizarEstadoFactura(id int64, estado domain.EstadoFactura, tenantID int64) error {
	_, err := r.db.Exec(`UPDATE facturas SET estado = ?, fecha_actualiza = ? WHERE id = ? AND tenant_id = ?`,
		estado, time.Now().Format("2006-01-02"), id, tenantID)
	return err
}

func (r *Repository) ActualizarReintentos(id int64, reintentos int, tenantID int64) error {
	_, err := r.db.Exec(`UPDATE facturas SET reintentos = ? WHERE id = ? AND tenant_id = ?`, reintentos, id, tenantID)
	return err
}

// --- ComercioRepository ---

func (r *Repository) GuardarComercio(c *domain.Comercio) error {
	result, err := r.db.Exec(
		`INSERT OR REPLACE INTO comercios (tenant_id, nombre, portal_url, dominio_oficial, plazo_facturacion_dias,
			requiere_credencial, usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en, tasa_exito)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.TenantID, c.Nombre, c.PortalURL, c.DominioOficial, c.PlazoFacturacionDias, boolToInt(c.RequiereCredencial),
		c.Usuario, c.Contrasena, c.CamposFormulario, c.UltimaFacturacion, c.AprendidoEn, c.TasaExito,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	c.ID = id
	return nil
}

func (r *Repository) ObtenerComercioPorNombre(nombre string, tenantID int64) (*domain.Comercio, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, nombre, portal_url, dominio_oficial, plazo_facturacion_dias, requiere_credencial,
			usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en, tasa_exito
		 FROM comercios WHERE nombre = ? AND tenant_id = ?`, nombre, tenantID)
	return escanearComercio(row)
}

func (r *Repository) ObtenerComercioPorPortal(portalURL string, tenantID int64) (*domain.Comercio, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, nombre, portal_url, dominio_oficial, plazo_facturacion_dias, requiere_credencial,
			usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en, tasa_exito
		 FROM comercios WHERE portal_url = ? AND tenant_id = ?`, portalURL, tenantID)
	return escanearComercio(row)
}

func (r *Repository) ListarComercios(tenantID int64) ([]*domain.Comercio, error) {
	rows, err := r.db.Query(
		`SELECT id, tenant_id, nombre, portal_url, dominio_oficial, plazo_facturacion_dias, requiere_credencial,
			usuario, contrasena, campos_formulario, ultima_facturacion, aprendido_en, tasa_exito
		 FROM comercios WHERE tenant_id = ? ORDER BY nombre`, tenantID)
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
		`INSERT OR REPLACE INTO usuario_emisor (tenant_id, chat_id, rfc, nombre, regimen_fiscal, codigo_postal, correo,
			configurado, fecha_alta, drive_carpeta_id, sheets_id, plan, cuota_restante, consentimiento_privacidad,
			fecha_consentimiento)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.TenantID, u.ChatID, u.RFC, u.Nombre, u.RegimenFiscal, u.CodigoPostal, u.Correo, boolToInt(u.Configurado),
		u.FechaAlta, u.DriveCarpetaID, u.SheetsID, u.Plan, u.CuotaRestante, boolToInt(u.ConsentimientoPrivacidad),
		u.FechaConsentimiento,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	u.ID = id
	return nil
}

func (r *Repository) ObtenerUsuarioEmisor(tenantID int64) (*domain.UsuarioEmisor, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, chat_id, rfc, nombre, regimen_fiscal, codigo_postal, correo, configurado, fecha_alta,
			drive_carpeta_id, sheets_id, plan, cuota_restante, consentimiento_privacidad, fecha_consentimiento
		 FROM usuario_emisor WHERE tenant_id = ? LIMIT 1`, tenantID)
	return escanearUsuarioEmisor(row)
}

func (r *Repository) ExisteUsuarioEmisor(tenantID int64) bool {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM usuario_emisor WHERE tenant_id = ?`, tenantID).Scan(&count)
	return err == nil && count > 0
}

func (r *Repository) ObtenerUsuarioPorChatID(chatID int64) (*domain.UsuarioEmisor, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, chat_id, rfc, nombre, regimen_fiscal, codigo_postal, correo, configurado, fecha_alta,
			drive_carpeta_id, sheets_id, plan, cuota_restante, consentimiento_privacidad, fecha_consentimiento
		 FROM usuario_emisor WHERE chat_id = ? LIMIT 1`, chatID)
	return escanearUsuarioEmisor(row)
}

func (r *Repository) ObtenerTenantPorChatID(chatID int64) (int64, error) {
	var tenantID int64
	err := r.db.QueryRow(`SELECT tenant_id FROM usuario_emisor WHERE chat_id = ? LIMIT 1`, chatID).Scan(&tenantID)
	return tenantID, err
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
		&f.ID, &f.TenantID, &f.Comercio, &f.RFCReceptor, &f.NombreReceptor, &f.Monto, &fechaFecha,
		&f.Estado, &f.LinkDriveXML, &f.LinkDrivePDF, &f.LinkDriveFoto, &fechaCreacion, &fechaActualiza,
		&reintentos, &requiereCorreo, &f.CorreoComercio, &f.Notas, &f.FormaPago, &f.MetodoPago,
		&f.UsoCFDI, &f.EstatusSAT, &f.UUID,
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
	var plazo int
	err := s.Scan(
		&c.ID, &c.TenantID, &c.Nombre, &c.PortalURL, &c.DominioOficial, &plazo, &requiereCredencial,
		&c.Usuario, &c.Contrasena, &c.CamposFormulario, &c.UltimaFacturacion, &c.AprendidoEn, &c.TasaExito,
	)
	if err != nil {
		return nil, err
	}
	c.RequiereCredencial = requiereCredencial == 1
	c.PlazoFacturacionDias = plazo
	return &c, nil
}

func escanearUsuarioEmisor(s scanner) (*domain.UsuarioEmisor, error) {
	var u domain.UsuarioEmisor
	var configurado int
	var consentimiento int
	err := s.Scan(
		&u.ID, &u.TenantID, &u.ChatID, &u.RFC, &u.Nombre, &u.RegimenFiscal, &u.CodigoPostal, &u.Correo,
		&configurado, &u.FechaAlta, &u.DriveCarpetaID, &u.SheetsID, &u.Plan, &u.CuotaRestante,
		&consentimiento, &u.FechaConsentimiento,
	)
	if err != nil {
		return nil, err
	}
	u.Configurado = configurado == 1
	u.ConsentimientoPrivacidad = consentimiento == 1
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
