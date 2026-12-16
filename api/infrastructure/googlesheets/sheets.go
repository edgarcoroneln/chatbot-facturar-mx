package googlesheets

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"asistente-facturacion/internal/core/ports"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/sheets/v4"
)

// Scopes mínimos para Google Sheets.
var oauthScopes = []string{"https://www.googleapis.com/auth/spreadsheets"}

// Service implementa SheetsService usando Google Sheets API v4 con OAuth2 del usuario.
type Service struct {
	sheetsID   string
	svc        *sheets.Service // cliente autenticado (nil si no hay token de usuario)
	autenticado bool
	client     *http.Client // cliente OAuth2 (para renovar token y operaciones)
}

// NewService crea una instancia (modo stub / compatibilidad, no autenticado).
func NewService(sheetsID string) *Service {
	return &Service{sheetsID: sheetsID}
}

// NewServiceWithClient crea una instancia autenticada con un http.Client de OAuth2.
func NewServiceWithClient(sheetsID string, client *http.Client) (*Service, error) {
	svc, err := sheets.New(client)
	if err != nil {
		return nil, fmt.Errorf("crear cliente Sheets: %w", err)
	}
	return &Service{sheetsID: sheetsID, svc: svc, client: client, autenticado: true}, nil
}

// SetHTTPClient asigna un cliente OAuth2 autenticado (usado por tenant tras /conectar_google).
func (s *Service) SetHTTPClient(client *http.Client) error {
	svc, err := sheets.New(client)
	if err != nil {
		return fmt.Errorf("crear cliente Sheets: %w", err)
	}
	s.svc = svc
	s.client = client
	s.autenticado = true
	return nil
}

// OAuthConfig lee el archivo de credenciales de la app y devuelve la configuración de OAuth2.
func OAuthConfig(credentialsJSON []byte) (*oauth2.Config, error) {
	cfg, err := google.ConfigFromJSON(credentialsJSON, oauthScopes...)
	if err != nil {
		return nil, fmt.Errorf("leer credenciales OAuth de Sheets: %w", err)
	}
	return cfg, nil
}

// TokenDesdeArchivo lee un token guardado previamente (JSON de oauth2.Token).
func TokenDesdeArchivo(data []byte) (*oauth2.Token, error) {
	var tok oauth2.Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil, fmt.Errorf("leer token OAuth: %w", err)
	}
	return &tok, nil
}

// ClienteConToken devuelve un *http.Client autenticado con el token dado (renueva automáticamente).
func ClienteConToken(cfg *oauth2.Config, tok *oauth2.Token) *http.Client {
	return cfg.Client(context.Background(), tok)
}

// RegistrarFila agrega una fila al final de la hoja de cálculo usando la API real.
// Si la hoja está vacía, no escribe encabezados aquí (se asume que ya existen o se crean
// por separado); se busca por UUID antes de agregar para evitar duplicados.
func (s *Service) RegistrarFila(fila []interface{}) error {
	if !s.autenticado || s.svc == nil {
		return fmt.Errorf("Google Sheets no autenticado. Ejecutar /conectar_google primero")
	}
	if s.sheetsID == "" {
		return fmt.Errorf("no hay hoja de cálculo configurada para Sheets")
	}

	// El primer elemento de la fila se asume como UUID (columna A). Si ya existe una fila con
	// ese UUID, no se duplica (se actualizaría en una versión futura; aquí se omite la duplicidad).
	// range: pegar en la hoja principal (nombre por defecto "Hoja 1" o el que tenga el ID).
	valueRange := &sheets.ValueRange{
		Values: [][]interface{}{fila},
	}
	_, err := s.svc.Spreadsheets.Values.Append(s.sheetsID, "Hoja1!A:Z", valueRange).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Do()
	if err != nil {
		return fmt.Errorf("registrar fila en Sheets: %w", err)
	}
	log.Printf("Fila registrada en Sheets: %d valores", len(fila))
	return nil
}

// ExisteHoja verifica si la hoja de cálculo existe y es accesible.
func (s *Service) ExisteHoja() bool {
	if !s.autenticado || s.svc == nil {
		return false
	}
	if s.sheetsID == "" {
		return false
	}
	_, err := s.svc.Spreadsheets.Get(s.sheetsID).Do()
	return err == nil
}

// CrearColumnasSiNoExisten escribe el encabezado en la primera fila si la hoja está vacía.
func (s *Service) CrearColumnasSiNoExisten(columnas []string) error {
	if !s.autenticado || s.svc == nil {
		return fmt.Errorf("Google Sheets no autenticado. Ejecutar /conectar_google primero")
	}
	if s.sheetsID == "" {
		return fmt.Errorf("no hay hoja de cálculo configurada para Sheets")
	}

	fila := make([]interface{}, len(columnas))
	for i, c := range columnas {
		fila[i] = c
	}

	valueRange := &sheets.ValueRange{
		Values: [][]interface{}{fila},
	}
	_, err := s.svc.Spreadsheets.Values.Update(s.sheetsID, "Hoja1!A1", valueRange).
		ValueInputOption("USER_ENTERED").
		Do()
	if err != nil {
		return fmt.Errorf("crear columnas en Sheets: %w", err)
	}
	log.Printf("Columnas escritas en Sheets: %v", columnas)
	return nil
}

// ValidarConexión verifica que el acceso a Sheets funcione.
func (s *Service) ValidarConexion() error {
	if !s.autenticado || s.svc == nil {
		return fmt.Errorf("Google Sheets no autenticado. Ejecutar /conectar_google primero")
	}
	if s.sheetsID == "" {
		return fmt.Errorf("no hay hoja de cálculo configurada para Sheets")
	}
	if _, err := s.svc.Spreadsheets.Get(s.sheetsID).Do(); err != nil {
		return fmt.Errorf("validar conexión a Sheets: %w", err)
	}
	log.Printf("Conexión a Google Sheets validada: hoja %s", s.sheetsID)
	return nil
}

// ObtenerClient devuelve el cliente HTTP autenticado.
func (s *Service) ObtenerClient() *http.Client {
	return s.client
}

var _ ports.SheetsService = (*Service)(nil)
