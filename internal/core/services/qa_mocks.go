package services

import (
	"fmt"
	"sync"
	"time"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// ============================================================================
// MOCKS PARA REPOSITORIOS
// ============================================================================

// MockFacturaRepository implementa FacturaRepository en memoria para tests
type MockFacturaRepository struct {
	mu            sync.Mutex
	facturas      map[int64]*domain.Factura
	nextID        int64
	guardarCalled int
	obtenerCalled int
	listarCalled  int
	actualizarOK  bool
	listarErr     error
	guardarErr    error
	// HU-33: Casos Manuales
	casosManuales map[int64]*domain.CasoManual
	casosNextID   int64
	// HU-34: Métricas de Éxito
	metricasExito map[string]*domain.MetricaExito // clave: comercio_fecha
	// HU-34: Canarios Diarios
	canariosDiarios []*domain.CanarioDiario
	canariosNextID  int64
}

func NewMockFacturaRepository() *MockFacturaRepository {
	return &MockFacturaRepository{
		facturas:        make(map[int64]*domain.Factura),
		nextID:          1,
		actualizarOK:    true,
		casosManuales:   make(map[int64]*domain.CasoManual),
		casosNextID:     1,
		metricasExito:   make(map[string]*domain.MetricaExito),
		canariosDiarios: make([]*domain.CanarioDiario, 0),
		canariosNextID:  1,
	}
}

func (m *MockFacturaRepository) GuardarFactura(f *domain.Factura) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.guardarCalled++
	if m.guardarErr != nil {
		return m.guardarErr
	}
	if f.ID > 0 && m.facturas[f.ID] != nil {
		m.facturas[f.ID] = f
		return nil
	}
	f.ID = m.nextID
	m.nextID++
	m.facturas[f.ID] = f
	return nil
}

func (m *MockFacturaRepository) ObtenerFacturaPorID(id int64, tenantID int64) (*domain.Factura, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.obtenerCalled++
	f, ok := m.facturas[id]
	if !ok || f.TenantID != tenantID {
		return nil, fmt.Errorf("factura %d no encontrada para tenant %d", id, tenantID)
	}
	return f, nil
}

func (m *MockFacturaRepository) ListarFacturasPorEstado(estado domain.EstadoFactura, tenantID int64) ([]*domain.Factura, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listarCalled++
	if m.listarErr != nil {
		return nil, m.listarErr
	}
	var result []*domain.Factura
	for _, f := range m.facturas {
		if f.Estado == estado && f.TenantID == tenantID {
			result = append(result, f)
		}
	}
	return result, nil
}

func (m *MockFacturaRepository) ListarNuevasDelDia(fecha time.Time, tenantID int64) ([]*domain.Factura, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.listarErr != nil {
		return nil, m.listarErr
	}
	fechaStr := fecha.Format("2006-01-02")
	var result []*domain.Factura
	for _, f := range m.facturas {
		if f.FechaCreacion.Format("2006-01-02") == fechaStr && f.TenantID == tenantID {
			result = append(result, f)
		}
	}
	return result, nil
}

func (m *MockFacturaRepository) ActualizarEstadoFactura(id int64, estado domain.EstadoFactura, tenantID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.actualizarOK {
		return fmt.Errorf("error actualizando estado")
	}
	if f, ok := m.facturas[id]; ok && f.TenantID == tenantID {
		f.Estado = estado
		f.FechaActualiza = time.Now()
	}
	return nil
}

func (m *MockFacturaRepository) ActualizarReintentos(id int64, reintentos int, tenantID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f, ok := m.facturas[id]; ok && f.TenantID == tenantID {
		f.Reintentos = reintentos
	}
	return nil
}

func (m *MockFacturaRepository) Cerrar() error { return nil }

// --- HU-33: Casos Manuales (Mock) ---

func (m *MockFacturaRepository) GuardarCasoManual(c *domain.CasoManual) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c.ID > 0 && m.casosManuales[c.ID] != nil {
		m.casosManuales[c.ID] = c
		return nil
	}
	c.ID = m.casosNextID
	m.casosNextID++
	m.casosManuales[c.ID] = c
	return nil
}

func (m *MockFacturaRepository) ObtenerCasoManualPorID(id int64, tenantID int64) (*domain.CasoManual, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.casosManuales[id]
	if !ok || c.TenantID != tenantID {
		return nil, fmt.Errorf("caso manual %d no encontrado para tenant %d", id, tenantID)
	}
	return c, nil
}

func (m *MockFacturaRepository) ListarCasosManuales(tenantID int64, estado domain.EstadoCasoManual) ([]*domain.CasoManual, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var resultado []*domain.CasoManual
	for _, c := range m.casosManuales {
		if c.TenantID == tenantID && (string(estado) == "" || c.Estado == estado) {
			resultado = append(resultado, c)
		}
	}
	return resultado, nil
}

func (m *MockFacturaRepository) ListarCasosVencidos(tenantID int64) ([]*domain.CasoManual, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var resultado []*domain.CasoManual
	ahora := time.Now()
	for _, c := range m.casosManuales {
		if c.TenantID == tenantID &&
			(c.Estado == domain.EstadoCasoAbierto || c.Estado == domain.EstadoCasoEnProceso) &&
			c.FechaVencimiento.Before(ahora) {
			resultado = append(resultado, c)
		}
	}
	return resultado, nil
}

func (m *MockFacturaRepository) ActualizarEstadoCasoManual(id int64, estado domain.EstadoCasoManual, resueltoPor string, notas string, tenantID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.casosManuales[id]
	if !ok || c.TenantID != tenantID {
		return fmt.Errorf("caso manual %d no encontrado para tenant %d", id, tenantID)
	}
	c.Estado = estado
	c.ResueltoPor = resueltoPor
	c.NotasResolucion = notas
	if estado == domain.EstadoCasoResuelto || estado == domain.EstadoCasoCerrado {
		ahora := time.Now()
		c.FechaResolucion = &ahora
	}
	m.casosManuales[id] = c
	return nil
}

func (m *MockFacturaRepository) ContarCasosAbiertos(tenantID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, c := range m.casosManuales {
		if c.TenantID == tenantID && (c.Estado == domain.EstadoCasoAbierto || c.Estado == domain.EstadoCasoEnProceso) {
			count++
		}
	}
	return count, nil
}

// --- HU-34: Métricas de Éxito (Mock) ---

func (m *MockFacturaRepository) GuardarMetricaExito(metrica *domain.MetricaExito) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	clave := fmt.Sprintf("%s_%s", metrica.Comercio, metrica.Fecha.Format("2006-01-02"))
	m.metricasExito[clave] = metrica
	return nil
}

func (m *MockFacturaRepository) ObtenerMetricaExito(comercio string, tenantID int64, fecha time.Time) (*domain.MetricaExito, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clave := fmt.Sprintf("%s_%s", comercio, fecha.Format("2006-01-02"))
	metrica, ok := m.metricasExito[clave]
	if !ok || metrica.TenantID != tenantID {
		return nil, fmt.Errorf("metrica no encontrada para comercio %s, fecha %s", comercio, fecha.Format("2006-01-02"))
	}
	return metrica, nil
}

func (m *MockFacturaRepository) ListarMetricasExito(tenantID int64, comercio string, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.MetricaExito, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var resultado []*domain.MetricaExito
	for _, metrica := range m.metricasExito {
		if metrica.TenantID == tenantID &&
			(comercio == "" || metrica.Comercio == comercio) &&
			(!metrica.Fecha.Before(fechaDesde) && !metrica.Fecha.After(fechaHasta)) {
			resultado = append(resultado, metrica)
		}
	}
	return resultado, nil
}

func (m *MockFacturaRepository) ActualizarMetricaExito(metrica *domain.MetricaExito) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	clave := fmt.Sprintf("%s_%s", metrica.Comercio, metrica.Fecha.Format("2006-01-02"))
	m.metricasExito[clave] = metrica
	return nil
}

// --- HU-34: Canarios Diarios (Mock) ---

func (m *MockFacturaRepository) GuardarCanarioDiario(canario *domain.CanarioDiario) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	canario.ID = m.canariosNextID
	m.canariosNextID++
	m.canariosDiarios = append(m.canariosDiarios, canario)
	return nil
}

func (m *MockFacturaRepository) ObtenerCanariosDiarios(tenantID int64, fechaDesde time.Time, fechaHasta time.Time) ([]*domain.CanarioDiario, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var resultado []*domain.CanarioDiario
	for _, c := range m.canariosDiarios {
		if c.TenantID == tenantID &&
			(!c.Fecha.Before(fechaDesde) && !c.Fecha.After(fechaHasta)) {
			resultado = append(resultado, c)
		}
	}
	return resultado, nil
}

func (m *MockFacturaRepository) ObtenerCanariosPorComercio(comercio string, tenantID int64, limite int) ([]*domain.CanarioDiario, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var resultado []*domain.CanarioDiario
	for _, c := range m.canariosDiarios {
		if c.TenantID == tenantID && c.Comercio == comercio {
			resultado = append(resultado, c)
			if len(resultado) >= limite {
				break
			}
		}
	}
	return resultado, nil
}

func (m *MockFacturaRepository) ContarCanariosFallidosUltimaSemana(tenantID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	unaSemanaAtras := time.Now().AddDate(0, 0, -7)
	for _, c := range m.canariosDiarios {
		if c.TenantID == tenantID && !c.Exitoso && !c.Fecha.Before(unaSemanaAtras) {
			count++
		}
	}
	return count, nil
}

// --- Fin HU-33 y HU-34 ---

// MockComercioRepository implementa ComercioRepository en memoria para tests
type MockComercioRepository struct {
	mu              sync.Mutex
	comercios       map[string]*domain.Comercio
	nextID          int64
	guardarCalled   int
	obtenerCalled   int
	listarCalled    int
	guardarErr      error
	obtenerErr      error
	obtenerNotFound bool
}

func NewMockComercioRepository() *MockComercioRepository {
	return &MockComercioRepository{
		comercios: make(map[string]*domain.Comercio),
		nextID:    1,
	}
}

func (m *MockComercioRepository) GuardarComercio(c *domain.Comercio) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.guardarCalled++
	if m.guardarErr != nil {
		return m.guardarErr
	}
	c.ID = m.nextID
	m.nextID++
	m.comercios[c.Nombre] = c
	return nil
}

func (m *MockComercioRepository) ObtenerComercioPorNombre(nombre string, tenantID int64) (*domain.Comercio, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.obtenerCalled++
	if m.obtenerErr != nil {
		return nil, m.obtenerErr
	}
	if m.obtenerNotFound {
		return nil, fmt.Errorf("comercio %s no encontrado", nombre)
	}
	c, ok := m.comercios[nombre]
	if !ok || c.TenantID != tenantID {
		return nil, fmt.Errorf("comercio %s no encontrado para tenant %d", nombre, tenantID)
	}
	return c, nil
}

func (m *MockComercioRepository) ObtenerComercioPorPortal(portalURL string, tenantID int64) (*domain.Comercio, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.comercios {
		if c.PortalURL == portalURL && c.TenantID == tenantID {
			return c, nil
		}
	}
	return nil, fmt.Errorf("comercio con portal %s no encontrado para tenant %d", portalURL, tenantID)
}

func (m *MockComercioRepository) ListarComercios(tenantID int64) ([]*domain.Comercio, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listarCalled++
	var result []*domain.Comercio
	for _, c := range m.comercios {
		if c.TenantID == tenantID {
			result = append(result, c)
		}
	}
	return result, nil
}

// MockUsuarioEmisorRepository implementa UsuarioEmisorRepository en memoria para tests
type MockUsuarioEmisorRepository struct {
	mu            sync.Mutex
	usuario       *domain.UsuarioEmisor
	existe        bool
	guardarCalled int
	obtenerCalled int
	existeCalled  int
	guardarErr    error
	obtenerErr    error
}

func NewMockUsuarioEmisorRepository() *MockUsuarioEmisorRepository {
	return &MockUsuarioEmisorRepository{
		existe: false,
	}
}

func (m *MockUsuarioEmisorRepository) GuardarUsuarioEmisor(u *domain.UsuarioEmisor) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.guardarCalled++
	if m.guardarErr != nil {
		return m.guardarErr
	}
	m.usuario = u
	m.existe = true
	return nil
}

func (m *MockUsuarioEmisorRepository) ObtenerUsuarioEmisor(tenantID int64) (*domain.UsuarioEmisor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.obtenerCalled++
	if m.obtenerErr != nil {
		return nil, m.obtenerErr
	}
	if m.usuario == nil || m.usuario.TenantID != tenantID {
		return &domain.UsuarioEmisor{Configurado: false}, nil
	}
	return m.usuario, nil
}

func (m *MockUsuarioEmisorRepository) ExisteUsuarioEmisor(tenantID int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.existeCalled++
	return m.existe
}

func (m *MockUsuarioEmisorRepository) ObtenerUsuarioPorChatID(chatID int64) (*domain.UsuarioEmisor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.usuario == nil || m.usuario.ChatID != chatID {
		return nil, fmt.Errorf("usuario no encontrado para chat_id %d", chatID)
	}
	return m.usuario, nil
}

func (m *MockUsuarioEmisorRepository) ObtenerTenantPorChatID(chatID int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.usuario == nil || m.usuario.ChatID != chatID {
		return 0, fmt.Errorf("usuario no encontrado para chat_id %d", chatID)
	}
	return m.usuario.TenantID, nil
}

// --- MockRFCEmisorRepository (HU-38: Multi-RFC) ---
type MockRFCEmisorRepository struct {
	mu            sync.Mutex
	rfcs          map[int64]*domain.RFCEmisor
	nextID        int64
	guardarCalled int
	obtenerCalled int
	listarCalled  int
	guardarErr    error
	obtenerErr    error
	listarErr     error
}

func NewMockRFCEmisorRepository() *MockRFCEmisorRepository {
	return &MockRFCEmisorRepository{
		rfcs:   make(map[int64]*domain.RFCEmisor),
		nextID: 1,
	}
}

func (m *MockRFCEmisorRepository) GuardarRFCEmisor(r *domain.RFCEmisor) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.guardarCalled++
	if m.guardarErr != nil {
		return m.guardarErr
	}
	if r.ID > 0 && m.rfcs[r.ID] != nil {
		m.rfcs[r.ID] = r
		return nil
	}
	r.ID = m.nextID
	m.nextID++
	m.rfcs[r.ID] = r
	return nil
}

func (m *MockRFCEmisorRepository) ObtenerRFCEmisorPorID(id int64, tenantID int64) (*domain.RFCEmisor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.obtenerCalled++
	if m.obtenerErr != nil {
		return nil, m.obtenerErr
	}
	r, ok := m.rfcs[id]
	if !ok || r.TenantID != tenantID {
		return nil, fmt.Errorf("RFC %d no encontrado para tenant %d", id, tenantID)
	}
	return r, nil
}

func (m *MockRFCEmisorRepository) ListarRFCsPorTenant(tenantID int64) ([]*domain.RFCEmisor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listarCalled++
	if m.listarErr != nil {
		return nil, m.listarErr
	}
	var result []*domain.RFCEmisor
	for _, r := range m.rfcs {
		if r.TenantID == tenantID && r.Activo {
			result = append(result, r)
		}
	}
	return result, nil
}

func (m *MockRFCEmisorRepository) ObtenerRFCPrincipal(tenantID int64) (*domain.RFCEmisor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rfcs {
		if r.TenantID == tenantID && r.EsPrincipal && r.Activo {
			return r, nil
		}
	}
	return nil, fmt.Errorf("no se encontró RFC principal para tenant %d", tenantID)
}

func (m *MockRFCEmisorRepository) EstablecerRFCPrincipal(tenantID int64, rfcID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Quitar principal a todos
	for _, r := range m.rfcs {
		if r.TenantID == tenantID {
			r.EsPrincipal = false
		}
	}
	// Marcar el seleccionado
	r, ok := m.rfcs[rfcID]
	if !ok || r.TenantID != tenantID || !r.Activo {
		return fmt.Errorf("RFC %d no encontrado o no activo para tenant %d", rfcID, tenantID)
	}
	r.EsPrincipal = true
	return nil
}

func (m *MockRFCEmisorRepository) EliminarRFCEmisor(id int64, tenantID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rfcs[id]
	if !ok || r.TenantID != tenantID {
		return fmt.Errorf("RFC %d no encontrado para tenant %d", id, tenantID)
	}
	if r.EsPrincipal {
		return fmt.Errorf("no se puede eliminar el RFC principal")
	}
	r.Activo = false
	r.FechaBaja = time.Now().Format("2006-01-02")
	return nil
}

// ============================================================================
// MOCKS PARA SERVICIOS EXTERNOS
// ============================================================================

// MockTelegramService implementa TelegramService para tests
type MockTelegramService struct {
	mu               sync.Mutex
	mensajesEnviados []struct {
		chatID int64
		texto  string
	}
	documentosEnviados []struct {
		chatID    int64
		nombre    string
		contenido []byte
	}
	pollingCalled bool
	webhookCalled bool
	enviarErr     error
	serviciosSet  bool
}

func NewMockTelegramService() *MockTelegramService {
	return &MockTelegramService{}
}

func (m *MockTelegramService) EnviarMensaje(chatID int64, texto string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.enviarErr != nil {
		return m.enviarErr
	}
	m.mensajesEnviados = append(m.mensajesEnviados, struct {
		chatID int64
		texto  string
	}{chatID, texto})
	return nil
}

func (m *MockTelegramService) EnviarDocumento(chatID int64, archivo []byte, nombreArchivo string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.documentosEnviados = append(m.documentosEnviados, struct {
		chatID    int64
		nombre    string
		contenido []byte
	}{chatID, nombreArchivo, archivo})
	return nil
}

func (m *MockTelegramService) IniciarPolling() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pollingCalled = true
	return nil
}

func (m *MockTelegramService) IniciarWebhook(url string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.webhookCalled = true
	return nil
}

func (m *MockTelegramService) SetServicios(facturacionSvc, onboardingSvc interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serviciosSet = true
}

func (m *MockTelegramService) ObtenerMensajesEnviados() []struct {
	chatID int64
	texto  string
} {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]struct {
		chatID int64
		texto  string
	}{}, m.mensajesEnviados...)
}

func (m *MockTelegramService) ContarMensajes() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.mensajesEnviados)
}

// MockDriveService implementa DriveService para tests
type MockDriveService struct {
	mu              sync.Mutex
	archivosSubidos []struct {
		nombre    string
		contenido []byte
		carpetaID string
	}
	carpetasCreadas []struct {
		nombre  string
		padreID string
	}
	autenticado     bool
	subirErr        error
	crearCarpetaErr error
}

func NewMockDriveService(autenticado bool) *MockDriveService {
	return &MockDriveService{autenticado: autenticado}
}

func (m *MockDriveService) SubirArchivo(nombreArchivo string, contenido []byte, carpetaID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.subirErr != nil {
		return "", m.subirErr
	}
	if !m.autenticado {
		return "", fmt.Errorf("no autenticado")
	}
	m.archivosSubidos = append(m.archivosSubidos, struct {
		nombre    string
		contenido []byte
		carpetaID string
	}{nombreArchivo, contenido, carpetaID})
	return fmt.Sprintf("https://drive.google.com/file/d/%s/view", nombreArchivo), nil
}

func (m *MockDriveService) CrearCarpeta(nombre string, carpetaPadreID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.crearCarpetaErr != nil {
		return "", m.crearCarpetaErr
	}
	if !m.autenticado {
		return "", fmt.Errorf("no autenticado")
	}
	m.carpetasCreadas = append(m.carpetasCreadas, struct {
		nombre  string
		padreID string
	}{nombre, carpetaPadreID})
	return "folder_" + nombre, nil
}

// MockSheetsService implementa SheetsService para tests
type MockSheetsService struct {
	mu               sync.Mutex
	filasRegistradas [][]interface{}
	columnas         []string
	autenticado      bool
	registrarErr     error
}

func NewMockSheetsService(autenticado bool) *MockSheetsService {
	return &MockSheetsService{autenticado: autenticado}
}

func (m *MockSheetsService) RegistrarFila(fila []interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.registrarErr != nil {
		return m.registrarErr
	}
	if !m.autenticado {
		return fmt.Errorf("no autenticado")
	}
	m.filasRegistradas = append(m.filasRegistradas, fila)
	return nil
}

func (m *MockSheetsService) ExisteHoja() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.autenticado
}

// MockCorreoService implementa CorreoService para tests
type MockCorreoService struct {
	mu              sync.Mutex
	correosEnviados []struct {
		destinatario string
		asunto       string
		cuerpo       string
		adjuntos     []ports.Adjunto
	}
	solicitudesEnviadas []struct {
		destinatario string
		comercio     string
		rfcEmisor    string
		nombreEmisor string
		monto        float64
		fecha        string
	}
	enviarErr    error
	solicitudErr error
}

func NewMockCorreoService() *MockCorreoService {
	return &MockCorreoService{}
}

func (m *MockCorreoService) Enviar(destinatario string, asunto string, cuerpo string, adjuntos []ports.Adjunto) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.enviarErr != nil {
		return m.enviarErr
	}
	m.correosEnviados = append(m.correosEnviados, struct {
		destinatario string
		asunto       string
		cuerpo       string
		adjuntos     []ports.Adjunto
	}{destinatario, asunto, cuerpo, adjuntos})
	return nil
}

func (m *MockCorreoService) EnviarSolicitudFactura(destinatario string, comercio string, rfcEmisor string, nombreEmisor string, monto float64, fecha string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.solicitudErr != nil {
		return m.solicitudErr
	}
	m.solicitudesEnviadas = append(m.solicitudesEnviadas, struct {
		destinatario string
		comercio     string
		rfcEmisor    string
		nombreEmisor string
		monto        float64
		fecha        string
	}{destinatario, comercio, rfcEmisor, nombreEmisor, monto, fecha})
	return nil
}

// MockPlaywrightService implementa PlaywrightService para tests
type MockPlaywrightService struct {
	mu           sync.Mutex
	navegaciones []struct {
		url    string
		campos map[string]string
	}
	resultadoXML  []byte
	resultadoPDF  []byte
	navegacionErr error
	captchaErr    error
	captchaImagen []byte
	iniciado      bool
	cerrado       bool
}

func NewMockPlaywrightService() *MockPlaywrightService {
	return &MockPlaywrightService{}
}

func (m *MockPlaywrightService) NavegarPortal(url string, campos map[string]string) ([]byte, []byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.navegaciones = append(m.navegaciones, struct {
		url    string
		campos map[string]string
	}{url, campos})
	if m.navegacionErr != nil {
		return nil, nil, m.navegacionErr
	}
	return m.resultadoXML, m.resultadoPDF, nil
}

func (m *MockPlaywrightService) CapturarCaptcha(url string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.captchaErr != nil {
		return nil, m.captchaErr
	}
	return m.captchaImagen, nil
}

func (m *MockPlaywrightService) Iniciar() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.iniciado = true
	return nil
}

func (m *MockPlaywrightService) Cerrar() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cerrado = true
	return nil
}

func (m *MockPlaywrightService) SetResultado(xml []byte, pdf []byte, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resultadoXML = xml
	m.resultadoPDF = pdf
	m.navegacionErr = err
}

// SetCaptcha configura el resultado de CapturarCaptcha para tests
func (m *MockPlaywrightService) SetCaptcha(imagen []byte, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.captchaImagen = imagen
	m.captchaErr = err
}

// MockLLMService implementa LLMService para tests
type MockLLMService struct {
	mu            sync.Mutex
	datosTicket   map[string]interface{}
	datosCarta    map[string]interface{}
	clasificacion map[string]interface{}
	extraerErr    error
	clasificarErr error
	extraerCalled int
}

func NewMockLLMService() *MockLLMService {
	return &MockLLMService{
		datosTicket: map[string]interface{}{
			"comercio":        "Tienda Prueba",
			"rfc_receptor":    "XEXX010101000",
			"nombre_receptor": "Juan Perez",
			"monto":           150.75,
			"fecha":           "2026-12-10",
			"productos":       []interface{}{"Producto A", "Producto B"},
			"requiere_correo": false,
			"correo_comercio": "",
		},
		datosCarta: map[string]interface{}{
			"rfc":            "XEXX010101000",
			"nombre":         "Juan Perez",
			"regimen_fiscal": "601",
			"codigo_postal":  "06500",
			"fecha_alta":     "2020-01-01",
		},
		clasificacion: map[string]interface{}{
			"tipo":      "ticket",
			"confianza": 0.95,
		},
	}
}

func (m *MockLLMService) ExtraerDatosTicket(imagen []byte) (map[string]interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.extraerCalled++
	if m.extraerErr != nil {
		return nil, m.extraerErr
	}
	return m.datosTicket, nil
}

func (m *MockLLMService) ExtraerDatosCartaSituacion(pdf []byte) (map[string]interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.datosCarta, nil
}

func (m *MockLLMService) ClasificarTicket(imagen []byte) (map[string]interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.clasificacion, nil
}

func (m *MockLLMService) SetDatosTicket(datos map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.datosTicket = datos
}

func (m *MockLLMService) SetExtraerErr(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.extraerErr = err
}

func (m *MockComercioRepository) ActualizarPortalComercio(id int64, tenantID int64, portalURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.comercios {
		if c.ID == id && c.TenantID == tenantID {
			c.PortalURL = portalURL
		}
	}
	return nil
}
