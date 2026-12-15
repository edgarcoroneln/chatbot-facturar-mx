package sqlite

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"asistente-facturacion/internal/core/domain"
)

func nuevoRepoTemporal(t *testing.T) *Repository {
	t.Helper()
	repo, err := NewRepository(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("no se pudo crear el repositorio: %v", err)
	}
	return repo
}

// Un chat nuevo no tenía forma de obtener tenant, por lo que /config y el botón
// "Configurar mis datos" quedaban bloqueados con "Primero configura tu cuenta".
func TestRegistrarTenantParaChat_AltaDeChatNuevo(t *testing.T) {
	repo := nuevoRepoTemporal(t)

	if _, err := repo.ObtenerUsuarioPorChatID(111); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("se esperaba sql.ErrNoRows para un chat sin cuenta, se obtuvo: %v", err)
	}

	u, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatalf("RegistrarTenantParaChat falló: %v", err)
	}
	if u.TenantID != 1 || u.ChatID != 111 {
		t.Errorf("tenant/chat inesperados: tenant=%d chat=%d", u.TenantID, u.ChatID)
	}
	if u.Configurado || u.Plan != "gratis" || u.CuotaRestante != 3 {
		t.Errorf("valores iniciales inesperados: %+v", u)
	}
}

func TestRegistrarTenantParaChat_EsIdempotenteYAislaTenants(t *testing.T) {
	repo := nuevoRepoTemporal(t)

	a1, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatal(err)
	}
	a2, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatal(err)
	}
	if a1.TenantID != a2.TenantID {
		t.Errorf("registrar dos veces el mismo chat cambió el tenant: %d -> %d", a1.TenantID, a2.TenantID)
	}

	b, err := repo.RegistrarTenantParaChat(222)
	if err != nil {
		t.Fatal(err)
	}
	if b.TenantID == a1.TenantID {
		t.Errorf("dos chats distintos comparten tenant %d", b.TenantID)
	}
}

func TestRegistrarTenantParaChat_OnboardingConservaTenant(t *testing.T) {
	repo := nuevoRepoTemporal(t)
	u, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatal(err)
	}

	// Simula lo que hace OnboardingService.ConfigurarUsuarioEmisor al terminar /config
	u.RFC = "XAXX010101000"
	u.Nombre = "Prueba"
	u.Configurado = true
	if err := repo.GuardarUsuarioEmisor(u); err != nil {
		t.Fatal(err)
	}

	got, err := repo.ObtenerUsuarioPorChatID(111)
	if err != nil {
		t.Fatal(err)
	}
	if got.TenantID != u.TenantID || !got.Configurado || got.RFC != "XAXX010101000" {
		t.Errorf("el onboarding no quedó guardado en el mismo tenant: %+v", got)
	}
}

// Antes el INSERT de facturas tenía 22 columnas y 21 "?", así que ninguna factura se guardaba.
func TestFactura_GuardarYLeerConDatosDelTicket(t *testing.T) {
	repo := nuevoRepoTemporal(t)
	f := &domain.Factura{
		TenantID: 1, Comercio: "OXXO", RFCReceptor: "LIR2405255F9", NombreReceptor: "LONAS E IMPRESOS RC",
		Monto: 1234.5, Fecha: time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local), Estado: domain.EstadoPendiente,
		UsoCFDI: "G03", FolioTicket: "4581237", CodigoFacturacion: "AB12", Sucursal: "Metepec", RFCComercio: "CCO8605231N4",
		FechaCreacion: time.Now(), FechaActualiza: time.Now(),
	}
	if err := repo.GuardarFactura(f); err != nil {
		t.Fatalf("GuardarFactura: %v", err)
	}
	got, err := repo.ObtenerFacturaPorID(f.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.FolioTicket != "4581237" || got.CodigoFacturacion != "AB12" || got.Sucursal != "Metepec" ||
		got.RFCComercio != "CCO8605231N4" || got.Monto != 1234.5 {
		t.Errorf("factura leída inesperada: %+v", got)
	}
	got.Estado = domain.EstadoCompletada
	if err := repo.GuardarFactura(got); err != nil {
		t.Fatalf("actualizar factura: %v", err)
	}
}

// Una base creada con una versión anterior (sin las columnas nuevas) se migra al abrirla.
func TestMigrarColumnas_BaseAnterior(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vieja.db")
	db, err := sql.Open("sqlite3", ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE facturas (id INTEGER PRIMARY KEY AUTOINCREMENT, tenant_id INTEGER NOT NULL DEFAULT 0,
		comercio TEXT, rfc_receptor TEXT, nombre_receptor TEXT, monto REAL, fecha TEXT, estado TEXT, link_drive_xml TEXT,
		link_drive_pdf TEXT, link_drive_foto TEXT, fecha_creacion TEXT, fecha_actualiza TEXT, reintentos INTEGER DEFAULT 0,
		requiere_correo INTEGER DEFAULT 0, correo_comercio TEXT, notas TEXT, forma_pago TEXT, metodo_pago TEXT,
		uso_cfdi TEXT, estatus_sat TEXT, uuid TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO facturas (tenant_id, comercio, rfc_receptor, nombre_receptor, monto, fecha, estado,
		link_drive_xml, link_drive_pdf, link_drive_foto, fecha_creacion, fecha_actualiza, correo_comercio, notas, forma_pago,
		metodo_pago, uso_cfdi, estatus_sat, uuid) VALUES (1,'Vieja','XAXX010101000','X',10,'2026-12-01','PENDIENTE','','','',
		'2026-12-01','2026-12-01','','','','','','','')`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	repo, err := NewRepository(ruta)
	if err != nil {
		t.Fatalf("no se pudo abrir/migrar la base anterior: %v", err)
	}
	facturas, err := repo.ListarFacturasPorEstado(domain.EstadoPendiente, 1)
	if err != nil || len(facturas) != 1 || facturas[0].Comercio != "Vieja" {
		t.Fatalf("la factura existente debe seguir legible tras migrar: %v %+v", err, facturas)
	}
}

func TestRecetas_GuardarActualizarYCredenciales(t *testing.T) {
	repo := nuevoRepoTemporal(t)
	if r, err := repo.ObtenerRecetaPorDominio("portal.mx"); err != nil || r != nil {
		t.Fatalf("sin receta debe dar nil, nil: %v %v", r, err)
	}
	rec := &domain.RecetaPortal{Dominio: "portal.mx", Origen: "grabada", Estado: domain.RecetaBorrador,
		Pasos: []domain.PasoReceta{{Accion: domain.PasoIr, Valor: "{{portal}}"}, {Accion: domain.PasoLlenar, Selector: "#folio", Valor: "{{folio}}"}}}
	if err := repo.GuardarReceta(rec); err != nil || rec.ID == 0 {
		t.Fatalf("guardar: %v id=%d", err, rec.ID)
	}
	rec.Estado, rec.Exitos = domain.RecetaAprobada, 3
	if err := repo.GuardarReceta(rec); err != nil {
		t.Fatal(err)
	}
	got, err := repo.ObtenerRecetaPorDominio("portal.mx")
	if err != nil || got.Estado != domain.RecetaAprobada || got.Exitos != 3 || len(got.Pasos) != 2 || got.Pasos[1].Valor != "{{folio}}" {
		t.Fatalf("receta leída: %+v %v", got, err)
	}
	if lista, _ := repo.ListarRecetas(); len(lista) != 1 {
		t.Fatalf("guardar dos veces no debe duplicar: %d", len(lista))
	}

	if err := repo.GuardarCredencialPortal(1, "portal.mx", "yo@correo.mx", "cifrado1"); err != nil {
		t.Fatal(err)
	}
	repo.GuardarCredencialPortal(1, "portal.mx", "yo@correo.mx", "cifrado2")
	u, c, err := repo.ObtenerCredencialPortal(1, "portal.mx")
	if err != nil || u != "yo@correo.mx" || c != "cifrado2" {
		t.Fatalf("credencial: %q %q %v", u, c, err)
	}
	if u, _, _ := repo.ObtenerCredencialPortal(2, "portal.mx"); u != "" {
		t.Fatal("las credenciales son por usuario")
	}
}
