package sqlite

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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

	// Primero se agregan columnas faltantes a tablas de versiones anteriores (los índices de
	// crearTablas dependen de ellas) y después se crean tablas e índices que no existan.
	if err := migrarColumnas(db); err != nil {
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

// crearTablas crea las tablas si no existen, con soporte multiusuario (tenant_id) y multi-RFC (HU-38)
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
			uuid TEXT,
			rfc_emisor_id INTEGER DEFAULT 0,
			folio_ticket TEXT DEFAULT '',
			codigo_facturacion TEXT DEFAULT '',
			sucursal TEXT DEFAULT '',
			rfc_comercio TEXT DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_facturas_tenant ON facturas(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_facturas_estado_tenant ON facturas(estado, tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_facturas_rfc_emisor ON facturas(rfc_emisor_id)`,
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
		// Recetas de portal (compartidas) y credenciales de portal por usuario (cifradas)
		`CREATE TABLE IF NOT EXISTS receta_portal (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			dominio TEXT NOT NULL UNIQUE,
			nombre TEXT DEFAULT '',
			pasos TEXT NOT NULL,
			origen TEXT DEFAULT '',
			estado TEXT DEFAULT 'borrador',
			exitos INTEGER DEFAULT 0,
			fallas INTEGER DEFAULT 0,
			actualizada TEXT DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS sitio_facturacion (
			dominio TEXT PRIMARY KEY,
			nombre TEXT DEFAULT '',
			url_inicio TEXT DEFAULT '',
			url_alta TEXT DEFAULT '',
			plataforma TEXT DEFAULT '',
			requiere_cuenta TEXT DEFAULT 'por_confirmar',
			bloqueos_sin_cuenta INTEGER DEFAULT 0,
			actualizada TEXT DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS cuenta_portal (
			tenant_id INTEGER NOT NULL,
			rfc TEXT NOT NULL,
			dominio TEXT NOT NULL,
			sucursal TEXT NOT NULL DEFAULT '',
			usuario TEXT DEFAULT '',
			contrasena_cifrada TEXT DEFAULT '',
			estado TEXT DEFAULT 'por_verificar',
			actualizada TEXT DEFAULT '',
			PRIMARY KEY (tenant_id, rfc, dominio, sucursal)
		)`,
		// credencial_portal (antes de HU-51): sus cuentas pasan a cuenta_portal con el RFC del usuario
		`CREATE TABLE IF NOT EXISTS credencial_portal (
			tenant_id INTEGER NOT NULL,
			dominio TEXT NOT NULL,
			usuario TEXT DEFAULT '',
			contrasena_cifrada TEXT DEFAULT '',
			PRIMARY KEY (tenant_id, dominio)
		)`,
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
			fecha_consentimiento TEXT,
			rfc_principal_id INTEGER DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_usuario_tenant ON usuario_emisor(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_usuario_chat_id ON usuario_emisor(chat_id)`,
		`CREATE TABLE IF NOT EXISTS rfc_emisor (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			rfc TEXT NOT NULL,
			nombre TEXT,
			regimen_fiscal TEXT,
			codigo_postal TEXT,
			correo TEXT,
			es_principal INTEGER DEFAULT 0,
			fecha_alta TEXT,
			fecha_baja TEXT,
			activo INTEGER DEFAULT 1
		)`,
		`CREATE INDEX IF NOT EXISTS idx_rfc_emisor_tenant ON rfc_emisor(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_rfc_emisor_activo ON rfc_emisor(activo)`,
		`CREATE INDEX IF NOT EXISTS idx_rfc_emisor_principal ON rfc_emisor(es_principal, tenant_id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_rfc_emisor_rfc_tenant ON rfc_emisor(rfc, tenant_id) WHERE activo = 1`,
		// --- HU-33: Casos Manuales ---
		`CREATE TABLE IF NOT EXISTS caso_manual (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			factura_id INTEGER,
			comercio TEXT,
			rfc_emisor TEXT,
			monto REAL,
			fecha_creacion TEXT,
			fecha_vencimiento TEXT,
			estado TEXT,
			tipo_caso TEXT,
			descripcion TEXT,
			resuelto_por TEXT,
			fecha_resolucion TEXT,
			notas_resolucion TEXT,
			sla_horas INTEGER DEFAULT 24
		)`,
		`CREATE INDEX IF NOT EXISTS idx_caso_manual_tenant ON caso_manual(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_caso_manual_estado ON caso_manual(estado, tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_caso_manual_fecha_venc ON caso_manual(fecha_vencimiento)`,
		// --- HU-34: Métricas de Éxito ---
		`CREATE TABLE IF NOT EXISTS metrica_exito (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			comercio TEXT,
			portal_url TEXT,
			fecha TEXT,
			total_intentos INTEGER DEFAULT 0,
			exitosos INTEGER DEFAULT 0,
			fallidos INTEGER DEFAULT 0,
			tasa_exito REAL DEFAULT 0,
			tiempo_promedio_segundos REAL DEFAULT 0,
			ultima_actualizacion TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_metrica_exito_tenant ON metrica_exito(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_metrica_exito_comercio ON metrica_exito(comercio, tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_metrica_exito_fecha ON metrica_exito(fecha, tenant_id)`,
		// --- HU-34: Canarios Diarios ---
		`CREATE TABLE IF NOT EXISTS canario_diario (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			comercio TEXT,
			portal_url TEXT,
			fecha TEXT,
			exitoso INTEGER DEFAULT 0,
			error_mensaje TEXT,
			tiempo_ejecucion_segundos REAL DEFAULT 0,
			detecto_captcha INTEGER DEFAULT 0,
			creado_en TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_canario_diario_tenant ON canario_diario(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_canario_diario_fecha ON canario_diario(fecha, tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_canario_diario_comercio ON canario_diario(comercio, tenant_id)`,
		// HU-51: las cuentas guardadas antes pasan a cuenta_portal con el RFC del usuario
		`INSERT OR IGNORE INTO cuenta_portal (tenant_id, rfc, dominio, sucursal, usuario, contrasena_cifrada, estado, actualizada)
			SELECT c.tenant_id, u.rfc, c.dominio, '', c.usuario, c.contrasena_cifrada, 'por_verificar', ''
			FROM credencial_portal c JOIN usuario_emisor u ON u.tenant_id = c.tenant_id
			WHERE c.contrasena_cifrada <> '' AND IFNULL(u.rfc, '') <> ''`,
		// portales conocidos que exigen cuenta
		`INSERT OR IGNORE INTO sitio_facturacion (dominio, nombre, url_inicio, url_alta, plataforma, requiere_cuenta)
			VALUES ('g500facturagas.azurewebsites.net', 'FacturaGAS G500', 'https://g500facturagas.azurewebsites.net/',
				'https://g500facturagas.azurewebsites.net/', 'FacturaGAS / ControlGAS', 'si')`,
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
				uso_cfdi = ?, estatus_sat = ?, uuid = ?, rfc_emisor_id = ?,
				folio_ticket = ?, codigo_facturacion = ?, sucursal = ?, rfc_comercio = ?
			 WHERE id = ? AND tenant_id = ?`,
			f.Comercio, f.RFCReceptor, f.NombreReceptor, f.Monto, f.Fecha.Format("2006-01-02"), f.Estado,
			f.LinkDriveXML, f.LinkDrivePDF, f.LinkDriveFoto, f.FechaCreacion.Format("2006-01-02"), f.FechaActualiza.Format("2006-01-02"),
			f.Reintentos, boolToInt(f.RequiereCorreo), f.CorreoComercio, f.Notas, f.FormaPago, f.MetodoPago,
			f.UsoCFDI, f.EstatusSAT, f.UUID, f.RFCEmisorID,
			f.FolioTicket, f.CodigoFacturacion, f.Sucursal, f.RFCComercio, f.ID, f.TenantID,
		)
		return err
	}
	result, err := r.db.Exec(
		`INSERT INTO facturas (tenant_id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml,
			link_drive_pdf, link_drive_foto, fecha_creacion, fecha_actualiza, reintentos, requiere_correo, correo_comercio,
			notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid, rfc_emisor_id,
			folio_ticket, codigo_facturacion, sucursal, rfc_comercio)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.TenantID, f.Comercio, f.RFCReceptor, f.NombreReceptor, f.Monto, f.Fecha.Format("2006-01-02"), f.Estado,
		f.LinkDriveXML, f.LinkDrivePDF, f.LinkDriveFoto, f.FechaCreacion.Format("2006-01-02"), f.FechaActualiza.Format("2006-01-02"),
		f.Reintentos, boolToInt(f.RequiereCorreo), f.CorreoComercio, f.Notas, f.FormaPago, f.MetodoPago,
		f.UsoCFDI, f.EstatusSAT, f.UUID, f.RFCEmisorID,
		f.FolioTicket, f.CodigoFacturacion, f.Sucursal, f.RFCComercio,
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
			correo_comercio, notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid, rfc_emisor_id,
			folio_ticket, codigo_facturacion, sucursal, rfc_comercio
		 FROM facturas WHERE id = ? AND tenant_id = ?`, id, tenantID)
	return escanearFactura(row)
}

func (r *Repository) ListarFacturasPorEstado(estado domain.EstadoFactura, tenantID int64) ([]*domain.Factura, error) {
	rows, err := r.db.Query(
		`SELECT id, tenant_id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado, link_drive_xml,
			link_drive_pdf, link_drive_foto, fecha_creacion, fecha_actualiza, reintentos, requiere_correo,
			correo_comercio, notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid, rfc_emisor_id,
			folio_ticket, codigo_facturacion, sucursal, rfc_comercio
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
			correo_comercio, notas, forma_pago, metodo_pago, uso_cfdi, estatus_sat, uuid, rfc_emisor_id,
			folio_ticket, codigo_facturacion, sucursal, rfc_comercio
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
			fecha_consentimiento, rfc_principal_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.TenantID, u.ChatID, u.RFC, u.Nombre, u.RegimenFiscal, u.CodigoPostal, u.Correo, boolToInt(u.Configurado),
		u.FechaAlta, u.DriveCarpetaID, u.SheetsID, u.Plan, u.CuotaRestante, boolToInt(u.ConsentimientoPrivacidad),
		u.FechaConsentimiento, u.RFCPrincipalID,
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
			drive_carpeta_id, sheets_id, plan, cuota_restante, consentimiento_privacidad, fecha_consentimiento,
			rfc_principal_id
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
			drive_carpeta_id, sheets_id, plan, cuota_restante, consentimiento_privacidad, fecha_consentimiento,
			rfc_principal_id
		 FROM usuario_emisor WHERE chat_id = ? LIMIT 1`, chatID)
	return escanearUsuarioEmisor(row)
}

func (r *Repository) ObtenerTenantPorChatID(chatID int64) (int64, error) {
	var tenantID int64
	err := r.db.QueryRow(`SELECT tenant_id FROM usuario_emisor WHERE chat_id = ? LIMIT 1`, chatID).Scan(&tenantID)
	return tenantID, err
}

// RegistrarTenantParaChat da de alta un tenant nuevo (sin configurar, plan gratis) para un chat_id
// de Telegram que aún no tiene cuenta, y regresa el usuario. Es idempotente: si el chat_id ya
// existe, no crea nada y regresa el usuario existente. Los tenant_id empiezan en 1.
func (r *Repository) RegistrarTenantParaChat(chatID int64) (*domain.UsuarioEmisor, error) {
	_, err := r.db.Exec(
		`INSERT OR IGNORE INTO usuario_emisor (tenant_id, chat_id, rfc, nombre, regimen_fiscal, codigo_postal,
			correo, configurado, fecha_alta, drive_carpeta_id, sheets_id, plan, cuota_restante,
			consentimiento_privacidad, fecha_consentimiento, rfc_principal_id)
		 SELECT COALESCE(MAX(tenant_id), 0) + 1, ?, '', '', '', '', '', 0, ?, '', '', 'gratis', 3, 0, '', 0
		 FROM usuario_emisor`,
		chatID, time.Now().Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	return r.ObtenerUsuarioPorChatID(chatID)
}

// --- RFCEmisorRepository (HU-38: Multi-RFC por cuenta) ---

func (r *Repository) GuardarRFCEmisor(rfc *domain.RFCEmisor) error {
	if rfc.ID > 0 {
		_, err := r.db.Exec(
			`UPDATE rfc_emisor SET tenant_id = ?, rfc = ?, nombre = ?, regimen_fiscal = ?, codigo_postal = ?,
				correo = ?, es_principal = ?, fecha_alta = ?, fecha_baja = ?, activo = ?
			 WHERE id = ? AND tenant_id = ?`,
			rfc.TenantID, rfc.RFC, rfc.Nombre, rfc.RegimenFiscal, rfc.CodigoPostal, rfc.Correo,
			boolToInt(rfc.EsPrincipal), rfc.FechaAlta, rfc.FechaBaja, boolToInt(rfc.Activo), rfc.ID, rfc.TenantID,
		)
		return err
	}
	result, err := r.db.Exec(
		`INSERT INTO rfc_emisor (tenant_id, rfc, nombre, regimen_fiscal, codigo_postal, correo,
			es_principal, fecha_alta, fecha_baja, activo)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rfc.TenantID, rfc.RFC, rfc.Nombre, rfc.RegimenFiscal, rfc.CodigoPostal, rfc.Correo,
		boolToInt(rfc.EsPrincipal), rfc.FechaAlta, rfc.FechaBaja, boolToInt(rfc.Activo),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	rfc.ID = id
	return nil
}

func (r *Repository) ObtenerRFCEmisorPorID(id int64, tenantID int64) (*domain.RFCEmisor, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, rfc, nombre, regimen_fiscal, codigo_postal, correo, es_principal,
			fecha_alta, fecha_baja, activo
		 FROM rfc_emisor WHERE id = ? AND tenant_id = ?`, id, tenantID)
	return escanearRFCEmisor(row)
}

func (r *Repository) ListarRFCsPorTenant(tenantID int64) ([]*domain.RFCEmisor, error) {
	rows, err := r.db.Query(
		`SELECT id, tenant_id, rfc, nombre, regimen_fiscal, codigo_postal, correo, es_principal,
			fecha_alta, fecha_baja, activo
		 FROM rfc_emisor WHERE tenant_id = ? ORDER BY es_principal DESC, fecha_alta ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rfcList []*domain.RFCEmisor
	for rows.Next() {
		r, err := escanearRFCEmisor(rows)
		if err != nil {
			return nil, err
		}
		rfcList = append(rfcList, r)
	}
	return rfcList, nil
}

func (r *Repository) ObtenerRFCPrincipal(tenantID int64) (*domain.RFCEmisor, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, rfc, nombre, regimen_fiscal, codigo_postal, correo, es_principal,
			fecha_alta, fecha_baja, activo
		 FROM rfc_emisor WHERE tenant_id = ? AND es_principal = 1 AND activo = 1 LIMIT 1`, tenantID)
	return escanearRFCEmisor(row)
}

func (r *Repository) EstablecerRFCPrincipal(tenantID int64, rfcID int64) error {
	// Primero, quitar el flag de principal a todos los RFCs de este tenant
	if _, err := r.db.Exec(`UPDATE rfc_emisor SET es_principal = 0 WHERE tenant_id = ?`, tenantID); err != nil {
		return err
	}
	// Luego, marcar el RFC seleccionado como principal
	_, err := r.db.Exec(`UPDATE rfc_emisor SET es_principal = 1 WHERE id = ? AND tenant_id = ? AND activo = 1`, rfcID, tenantID)
	return err
}

func (r *Repository) EliminarRFCEmisor(id int64, tenantID int64) error {
	_, err := r.db.Exec(`UPDATE rfc_emisor SET activo = 0, fecha_baja = ? WHERE id = ? AND tenant_id = ?`,
		time.Now().Format("2006-01-02"), id, tenantID)
	return err
}

// --- CasoManualRepository (HU-33: Cola de casos manuales y consola del operador) ---

func (r *Repository) GuardarCasoManual(c *domain.CasoManual) error {
	if c.ID > 0 {
		_, err := r.db.Exec(
			`UPDATE caso_manual SET comercio = ?, rfc_emisor = ?, monto = ?, fecha_creacion = ?,
				fecha_vencimiento = ?, estado = ?, tipo_caso = ?, descripcion = ?, resuelto_por = ?,
				fecha_resolucion = ?, notas_resolucion = ?, sla_horas = ?
			 WHERE id = ? AND tenant_id = ?`,
			c.Comercio, c.RFCEmisor, c.Monto, c.FechaCreacion.Format("2006-01-02"),
			c.FechaVencimiento.Format("2006-01-02"), c.Estado, c.TipoCaso, c.Descripcion,
			c.ResueltoPor, c.FechaResolucion.Format("2006-01-02"), c.NotasResolucion, c.SLAHoras,
			c.ID, c.TenantID,
		)
		return err
	}
	result, err := r.db.Exec(
		`INSERT INTO caso_manual (tenant_id, factura_id, comercio, rfc_emisor, monto, fecha_creacion,
			fecha_vencimiento, estado, tipo_caso, descripcion, resuelto_por, fecha_resolucion,
			notas_resolucion, sla_horas)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.TenantID, c.FacturaID, c.Comercio, c.RFCEmisor, c.Monto,
		c.FechaCreacion.Format("2006-01-02"), c.FechaVencimiento.Format("2006-01-02"),
		c.Estado, c.TipoCaso, c.Descripcion, c.ResueltoPor, c.FechaResolucion.Format("2006-01-02"),
		c.NotasResolucion, c.SLAHoras,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	c.ID = id
	return nil
}

func (r *Repository) ObtenerCasoManualPorID(id int64, tenantID int64) (*domain.CasoManual, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, factura_id, comercio, rfc_emisor, monto, fecha_creacion,
			fecha_vencimiento, estado, tipo_caso, descripcion, resuelto_por, fecha_resolucion,
			notas_resolucion, sla_horas
		 FROM caso_manual WHERE id = ? AND tenant_id = ?`, id, tenantID)
	return escanearCasoManual(row)
}

func (r *Repository) ListarCasosManuales(tenantID int64, estado domain.EstadoCasoManual) ([]*domain.CasoManual, error) {
	var query string
	var args []interface{}

	if string(estado) == "" {
		query = `SELECT id, tenant_id, factura_id, comercio, rfc_emisor, monto, fecha_creacion,
			fecha_vencimiento, estado, tipo_caso, descripcion, resuelto_por, fecha_resolucion,
			notas_resolucion, sla_horas
		 FROM caso_manual WHERE tenant_id = ? ORDER BY fecha_creacion DESC`
		args = append(args, tenantID)
	} else {
		query = `SELECT id, tenant_id, factura_id, comercio, rfc_emisor, monto, fecha_creacion,
			fecha_vencimiento, estado, tipo_caso, descripcion, resuelto_por, fecha_resolucion,
			notas_resolucion, sla_horas
		 FROM caso_manual WHERE tenant_id = ? AND estado = ? ORDER BY fecha_creacion DESC`
		args = append(args, tenantID, string(estado))
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var casos []*domain.CasoManual
	for rows.Next() {
		c, err := escanearCasoManual(rows)
		if err != nil {
			return nil, err
		}
		casos = append(casos, c)
	}
	return casos, nil
}

func (r *Repository) ListarCasosVencidos(tenantID int64) ([]*domain.CasoManual, error) {
	rows, err := r.db.Query(
		`SELECT id, tenant_id, factura_id, comercio, rfc_emisor, monto, fecha_creacion,
			fecha_vencimiento, estado, tipo_caso, descripcion, resuelto_por, fecha_resolucion,
			notas_resolucion, sla_horas
		 FROM caso_manual WHERE tenant_id = ? AND fecha_vencimiento < date('now')
		 AND estado IN ('ABIERTO', 'EN_PROCESO')
		 ORDER BY fecha_vencimiento ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var casos []*domain.CasoManual
	for rows.Next() {
		c, err := escanearCasoManual(rows)
		if err != nil {
			return nil, err
		}
		casos = append(casos, c)
	}
	return casos, nil
}

func (r *Repository) ActualizarEstadoCasoManual(id int64, estado domain.EstadoCasoManual, resueltoPor string, notas string, tenantID int64) error {
	var fechaResolucion string
	if estado == domain.EstadoCasoResuelto || estado == domain.EstadoCasoCerrado {
		fechaResolucion = time.Now().Format("2006-01-02 15:04:05")
	}
	_, err := r.db.Exec(
		`UPDATE caso_manual SET estado = ?, resuelto_por = ?, fecha_resolucion = ?, notas_resolucion = ?
		 WHERE id = ? AND tenant_id = ?`,
		estado, resueltoPor, fechaResolucion, notas, id, tenantID,
	)
	return err
}

func (r *Repository) ContarCasosAbiertos(tenantID int64) (int, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM caso_manual WHERE tenant_id = ? AND estado IN ('ABIERTO', 'EN_PROCESO')`,
		tenantID,
	).Scan(&count)
	return count, err
}

// --- MetricaExitoRepository (HU-34: Métricas de éxito por comercio) ---

func (r *Repository) GuardarMetricaExito(m *domain.MetricaExito) error {
	// Verificar si ya existe una métrica para este comercio y fecha
	existente, err := r.ObtenerMetricaExito(m.Comercio, m.TenantID, m.Fecha)
	if err != nil && err.Error() != "sql: no rows in result set" {
		return err
	}
	if existente != nil {
		// Actualizar existente
		m.ID = existente.ID
		_, err := r.db.Exec(
			`UPDATE metrica_exito SET total_intentos = ?, exitosos = ?, fallidos = ?,
				tasa_exito = ?, tiempo_promedio_segundos = ?, ultima_actualizacion = ?
			 WHERE id = ? AND tenant_id = ?`,
			m.TotalIntentos, m.Exitosos, m.Fallidos, m.TasaExito, m.TiempoPromedioSegundos,
			m.UltimaActualizacion.Format("2006-01-02"), m.ID, m.TenantID,
		)
		return err
	}

	result, err := r.db.Exec(
		`INSERT INTO metrica_exito (tenant_id, comercio, portal_url, fecha, total_intentos,
			exitosos, fallidos, tasa_exito, tiempo_promedio_segundos, ultima_actualizacion)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.TenantID, m.Comercio, m.PortalURL, m.Fecha.Format("2006-01-02"),
		m.TotalIntentos, m.Exitosos, m.Fallidos, m.TasaExito, m.TiempoPromedioSegundos,
		m.UltimaActualizacion.Format("2006-01-02"),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	m.ID = id
	return nil
}

func (r *Repository) ObtenerMetricaExito(comercio string, tenantID int64, fecha time.Time) (*domain.MetricaExito, error) {
	row := r.db.QueryRow(
		`SELECT id, tenant_id, comercio, portal_url, fecha, total_intentos, exitosos, fallidos,
			tasa_exito, tiempo_promedio_segundos, ultima_actualizacion
		 FROM metrica_exito WHERE comercio = ? AND tenant_id = ? AND fecha = ?`,
		comercio, tenantID, fecha.Format("2006-01-02"),
	)
	return escanearMetricaExito(row)
}

func (r *Repository) ListarMetricasExito(tenantID int64, comercio string, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.MetricaExito, error) {
	var query string
	var args []interface{}

	if comercio != "" {
		query = `SELECT id, tenant_id, comercio, portal_url, fecha, total_intentos, exitosos, fallidos,
			tasa_exito, tiempo_promedio_segundos, ultima_actualizacion
		 FROM metrica_exito WHERE tenant_id = ? AND comercio = ? AND fecha >= ? AND fecha <= ?
		 ORDER BY fecha DESC`
		args = append(args, tenantID, comercio, fechaDesde.Format("2006-01-02"), fechaHasta.Format("2006-01-02"))
	} else {
		query = `SELECT id, tenant_id, comercio, portal_url, fecha, total_intentos, exitosos, fallidos,
			tasa_exito, tiempo_promedio_segundos, ultima_actualizacion
		 FROM metrica_exito WHERE tenant_id = ? AND fecha >= ? AND fecha <= ?
		 ORDER BY fecha DESC`
		args = append(args, tenantID, fechaDesde.Format("2006-01-02"), fechaHasta.Format("2006-01-02"))
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metricas []*domain.MetricaExito
	for rows.Next() {
		m, err := escanearMetricaExito(rows)
		if err != nil {
			return nil, err
		}
		metricas = append(metricas, m)
	}
	return metricas, nil
}

func (r *Repository) ActualizarMetricaExito(m *domain.MetricaExito) error {
	_, err := r.db.Exec(
		`UPDATE metrica_exito SET total_intentos = ?, exitosos = ?, fallidos = ?,
			tasa_exito = ?, tiempo_promedio_segundos = ?, ultima_actualizacion = ?
		 WHERE id = ? AND tenant_id = ?`,
		m.TotalIntentos, m.Exitosos, m.Fallidos, m.TasaExito, m.TiempoPromedioSegundos,
		m.UltimaActualizacion.Format("2006-01-02"), m.ID, m.TenantID,
	)
	return err
}

// --- CanarioDiarioRepository (HU-34: Canarios diarios por portal) ---

func (r *Repository) GuardarCanarioDiario(c *domain.CanarioDiario) error {
	result, err := r.db.Exec(
		`INSERT INTO canario_diario (tenant_id, comercio, portal_url, fecha, exitoso,
			error_mensaje, tiempo_ejecucion_segundos, detecto_captcha, creado_en)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.TenantID, c.Comercio, c.PortalURL, c.Fecha.Format("2006-01-02"),
		boolToInt(c.Exitoso), c.ErrorMensaje, c.TiempoEjecucionSegundos,
		boolToInt(c.DetectoCAPTCHA), c.CreadoEn.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	c.ID = id
	return nil
}

func (r *Repository) ObtenerCanariosDiarios(tenantID int64, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.CanarioDiario, error) {
	rows, err := r.db.Query(
		`SELECT id, tenant_id, comercio, portal_url, fecha, exitoso, error_mensaje,
			tiempo_ejecucion_segundos, detecto_captcha, creado_en
		 FROM canario_diario WHERE tenant_id = ? AND fecha >= ? AND fecha <= ?
		 ORDER BY fecha DESC, creado_en DESC`,
		tenantID, fechaDesde.Format("2006-01-02"), fechaHasta.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var canarios []*domain.CanarioDiario
	for rows.Next() {
		c, err := escanearCanarioDiario(rows)
		if err != nil {
			return nil, err
		}
		canarios = append(canarios, c)
	}
	return canarios, nil
}

func (r *Repository) ObtenerCanariosPorComercio(comercio string, tenantID int64, limite int) ([]*domain.CanarioDiario, error) {
	rows, err := r.db.Query(
		`SELECT id, tenant_id, comercio, portal_url, fecha, exitoso, error_mensaje,
			tiempo_ejecucion_segundos, detecto_captcha, creado_en
		 FROM canario_diario WHERE tenant_id = ? AND comercio = ?
		 ORDER BY fecha DESC, creado_en DESC LIMIT ?`,
		tenantID, comercio, limite,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var canarios []*domain.CanarioDiario
	for rows.Next() {
		c, err := escanearCanarioDiario(rows)
		if err != nil {
			return nil, err
		}
		canarios = append(canarios, c)
	}
	return canarios, nil
}

func (r *Repository) ContarCanariosFallidosUltimaSemana(tenantID int64) (int, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM canario_diario WHERE tenant_id = ? AND exitoso = 0
		 AND fecha >= date('now', '-7 days')`,
		tenantID,
	).Scan(&count)
	return count, err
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
	var rfcEmisorID int64
	err := s.Scan(
		&f.ID, &f.TenantID, &f.Comercio, &f.RFCReceptor, &f.NombreReceptor, &f.Monto, &fechaFecha,
		&f.Estado, &f.LinkDriveXML, &f.LinkDrivePDF, &f.LinkDriveFoto, &fechaCreacion, &fechaActualiza,
		&reintentos, &requiereCorreo, &f.CorreoComercio, &f.Notas, &f.FormaPago, &f.MetodoPago,
		&f.UsoCFDI, &f.EstatusSAT, &f.UUID, &rfcEmisorID,
		&f.FolioTicket, &f.CodigoFacturacion, &f.Sucursal, &f.RFCComercio,
	)
	if err != nil {
		return nil, err
	}
	f.Reintentos = reintentos
	f.RequiereCorreo = requiereCorreo == 1
	f.RFCEmisorID = rfcEmisorID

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
	var rfcPrincipalID int64
	err := s.Scan(
		&u.ID, &u.TenantID, &u.ChatID, &u.RFC, &u.Nombre, &u.RegimenFiscal, &u.CodigoPostal, &u.Correo,
		&configurado, &u.FechaAlta, &u.DriveCarpetaID, &u.SheetsID, &u.Plan, &u.CuotaRestante,
		&consentimiento, &u.FechaConsentimiento, &rfcPrincipalID,
	)
	if err != nil {
		return nil, err
	}
	u.Configurado = configurado == 1
	u.ConsentimientoPrivacidad = consentimiento == 1
	u.RFCPrincipalID = rfcPrincipalID
	return &u, nil
}

func escanearRFCEmisor(s scanner) (*domain.RFCEmisor, error) {
	var r domain.RFCEmisor
	var esPrincipal int
	var activo int
	var fechaBaja interface{}
	err := s.Scan(
		&r.ID, &r.TenantID, &r.RFC, &r.Nombre, &r.RegimenFiscal, &r.CodigoPostal, &r.Correo,
		&esPrincipal, &r.FechaAlta, &fechaBaja, &activo,
	)
	if err != nil {
		return nil, err
	}
	r.EsPrincipal = esPrincipal == 1
	r.Activo = activo == 1
	if fechaBaja != nil {
		if fb, ok := fechaBaja.(string); ok {
			r.FechaBaja = fb
		}
	}
	return &r, nil
}

func escanearCasoManual(s scanner) (*domain.CasoManual, error) {
	var c domain.CasoManual
	var estado string
	var fechaVencimiento, fechaResolucion interface{}
	var slaHoras int
	err := s.Scan(
		&c.ID, &c.TenantID, &c.FacturaID, &c.Comercio, &c.RFCEmisor, &c.Monto, &c.FechaCreacion,
		&fechaVencimiento, &estado, &c.TipoCaso, &c.Descripcion, &c.ResueltoPor,
		&fechaResolucion, &c.NotasResolucion, &slaHoras,
	)
	if err != nil {
		return nil, err
	}
	c.Estado = domain.EstadoCasoManual(estado)
	c.FechaVencimiento = parsearFecha(fechaVencimiento)
	c.SLAHoras = slaHoras

	if fechaResolucion != nil {
		if fr, ok := fechaResolucion.(string); ok {
			t, err := time.Parse("2006-01-02 15:04:05", fr)
			if err == nil {
				c.FechaResolucion = &t
			}
		}
	}
	return &c, nil
}

func escanearMetricaExito(s scanner) (*domain.MetricaExito, error) {
	var m domain.MetricaExito
	var fecha, ultimaActualizacion interface{}
	err := s.Scan(
		&m.ID, &m.TenantID, &m.Comercio, &m.PortalURL, &fecha,
		&m.TotalIntentos, &m.Exitosos, &m.Fallidos, &m.TasaExito,
		&m.TiempoPromedioSegundos, &ultimaActualizacion,
	)
	if err != nil {
		return nil, err
	}
	m.Fecha = parsearFecha(fecha)
	if ultimaActualizacion != nil {
		if ua, ok := ultimaActualizacion.(string); ok {
			t, err := time.Parse("2006-01-02", ua)
			if err == nil {
				m.UltimaActualizacion = t
			}
		}
	}
	return &m, nil
}

func escanearCanarioDiario(s scanner) (*domain.CanarioDiario, error) {
	var c domain.CanarioDiario
	var fecha, creadoEn interface{}
	var exitoso int
	var detectoCaptcha int
	err := s.Scan(
		&c.ID, &c.TenantID, &c.Comercio, &c.PortalURL, &fecha,
		&exitoso, &c.ErrorMensaje, &c.TiempoEjecucionSegundos, &detectoCaptcha, &creadoEn,
	)
	if err != nil {
		return nil, err
	}
	c.Fecha = parsearFecha(fecha)
	c.Exitoso = exitoso == 1
	c.DetectoCAPTCHA = detectoCaptcha == 1
	if creadoEn != nil {
		if ce, ok := creadoEn.(string); ok {
			t, err := time.Parse("2006-01-02 15:04:05", ce)
			if err == nil {
				c.CreadoEn = t
			}
		}
	}
	return &c, nil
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

// columnasAgregadas son columnas que se añadieron después de crear el esquema original. En una
// base existente CREATE TABLE IF NOT EXISTS no las agrega, así que migrarColumnas las crea si
// faltan (con DEFAULT para que las filas existentes sigan leyéndose).
var columnasAgregadas = []struct{ tabla, columna, definicion string }{
	{"usuario_emisor", "rfc_principal_id", "INTEGER DEFAULT 0"},
	{"facturas", "rfc_emisor_id", "INTEGER DEFAULT 0"},
	{"facturas", "folio_ticket", "TEXT DEFAULT ''"},
	{"facturas", "codigo_facturacion", "TEXT DEFAULT ''"},
	{"facturas", "sucursal", "TEXT DEFAULT ''"},
	{"facturas", "rfc_comercio", "TEXT DEFAULT ''"},
}

func migrarColumnas(db *sql.DB) error {
	for _, c := range columnasAgregadas {
		var tabla int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, c.tabla).Scan(&tabla); err != nil {
			return err
		}
		if tabla == 0 {
			continue // base nueva: crearTablas la crea completa
		}
		var existe int
		err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, c.tabla, c.columna).Scan(&existe)
		if err != nil {
			return err
		}
		if existe > 0 {
			continue
		}
		if _, err := db.Exec("ALTER TABLE " + c.tabla + " ADD COLUMN " + c.columna + " " + c.definicion); err != nil {
			return fmt.Errorf("migrando %s.%s: %w", c.tabla, c.columna, err)
		}
		log.Printf("Migración: columna %s.%s agregada", c.tabla, c.columna)
	}
	return nil
}

// ActualizarPortalComercio cambia el portal de facturación de un comercio del catálogo.
func (r *Repository) ActualizarPortalComercio(id int64, tenantID int64, portalURL string) error {
	_, err := r.db.Exec(`UPDATE comercios SET portal_url = ? WHERE id = ? AND tenant_id = ?`, portalURL, id, tenantID)
	return err
}

// --- Recetas de portal ---

func (r *Repository) GuardarReceta(rec *domain.RecetaPortal) error {
	pasos, err := json.Marshal(rec.Pasos)
	if err != nil {
		return err
	}
	rec.Actualizada = time.Now()
	_, err = r.db.Exec(
		`INSERT INTO receta_portal (dominio, nombre, pasos, origen, estado, exitos, fallas, actualizada)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(dominio) DO UPDATE SET nombre = excluded.nombre, pasos = excluded.pasos, origen = excluded.origen,
			estado = excluded.estado, exitos = excluded.exitos, fallas = excluded.fallas, actualizada = excluded.actualizada`,
		rec.Dominio, rec.Nombre, string(pasos), rec.Origen, string(rec.Estado), rec.Exitos, rec.Fallas,
		rec.Actualizada.Format(time.RFC3339))
	if err != nil {
		return err
	}
	return r.db.QueryRow(`SELECT id FROM receta_portal WHERE dominio = ?`, rec.Dominio).Scan(&rec.ID)
}

func escanearReceta(s scanner) (*domain.RecetaPortal, error) {
	var rec domain.RecetaPortal
	var pasos, estado, actualizada string
	if err := s.Scan(&rec.ID, &rec.Dominio, &rec.Nombre, &pasos, &rec.Origen, &estado, &rec.Exitos, &rec.Fallas, &actualizada); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(pasos), &rec.Pasos); err != nil {
		return nil, fmt.Errorf("receta %s con pasos inválidos: %w", rec.Dominio, err)
	}
	rec.Estado = domain.EstadoReceta(estado)
	rec.Actualizada, _ = time.Parse(time.RFC3339, actualizada)
	return &rec, nil
}

const columnasReceta = `id, dominio, nombre, pasos, origen, estado, exitos, fallas, actualizada`

func (r *Repository) ObtenerRecetaPorDominio(dominio string) (*domain.RecetaPortal, error) {
	rec, err := escanearReceta(r.db.QueryRow(`SELECT `+columnasReceta+` FROM receta_portal WHERE dominio = ?`, dominio))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return rec, err
}

func (r *Repository) ListarRecetas() ([]*domain.RecetaPortal, error) {
	rows, err := r.db.Query(`SELECT ` + columnasReceta + ` FROM receta_portal ORDER BY dominio`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var lista []*domain.RecetaPortal
	for rows.Next() {
		rec, err := escanearReceta(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, rec)
	}
	return lista, rows.Err()
}
