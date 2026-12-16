package googlesheets

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type transporteSheets struct {
	base *url.URL
	next http.RoundTripper
}

func (t *transporteSheets) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = t.base.Scheme
	req.URL.Host = t.base.Host
	return t.next.RoundTrip(req)
}

func nuevoClienteDePruebaSheets(srv *httptest.Server) *http.Client {
	base, _ := url.Parse(srv.URL)
	return &http.Client{
		Transport: &transporteSheets{base: base, next: http.DefaultTransport},
	}
}

var peticionesAppend int

func handlerSheets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	path := r.URL.Path

	switch {
	case strings.HasPrefix(path, "/v4/spreadsheets/") && strings.Contains(path, "/values/") && r.Method == http.MethodPost:
		// values.append
		peticionesAppend++
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"updates": {"updatedRows": 1}}`))
	case strings.HasPrefix(path, "/v4/spreadsheets/") && strings.Contains(path, "/values/") && r.Method == http.MethodPut:
		// values.update (crear columnas)
		w.Write([]byte(`{"updatedCells": 5}`))
	case strings.HasPrefix(path, "/v4/spreadsheets/") && r.Method == http.MethodGet:
		// spreadsheets.get (existe hoja / validar conexión)
		w.Write([]byte(`{"spreadsheetId": "hoja_123", "properties": {"title": "Facturas"}}`))
	default:
		http.NotFound(w, r)
	}
}

func TestSheetsAutenticadoYRegistrarFila(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handlerSheets))
	defer srv.Close()
	client := nuevoClienteDePruebaSheets(srv)

	svc, err := NewServiceWithClient("hoja_123", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}
	if !svc.autenticado {
		t.Fatal("esperaba autenticado=true")
	}

	peticionesAppend = 0
	fila := []interface{}{"uuid-123", "2026-12-16", "Walmart", "XEXX010101000", 300.50, "COMPLETADA", "vigente", "PPD", "PPD", "G03", "link_xml", "link_pdf", "link_foto"}
	if err := svc.RegistrarFila(fila); err != nil {
		t.Fatalf("RegistrarFila falló: %v", err)
	}
	if peticionesAppend != 1 {
		t.Fatalf("esperaba 1 petición append a Sheets, obtuvo %d", peticionesAppend)
	}
}

func TestSheetsExisteHoja(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handlerSheets))
	defer srv.Close()
	client := nuevoClienteDePruebaSheets(srv)

	svc, err := NewServiceWithClient("hoja_123", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}

	if !svc.ExisteHoja() {
		t.Fatal("esperaba ExisteHoja=true")
	}
}

func TestSheetsCrearColumnasSiNoExisten(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handlerSheets))
	defer srv.Close()
	client := nuevoClienteDePruebaSheets(srv)

	svc, err := NewServiceWithClient("hoja_123", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}

	columnas := []string{"UUID", "fecha", "comercio", "RFC receptor", "monto", "estatus"}
	if err := svc.CrearColumnasSiNoExisten(columnas); err != nil {
		t.Fatalf("CrearColumnasSiNoExisten falló: %v", err)
	}
}

func TestSheetsValidarConexion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handlerSheets))
	defer srv.Close()
	client := nuevoClienteDePruebaSheets(srv)

	svc, err := NewServiceWithClient("hoja_123", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}

	if err := svc.ValidarConexion(); err != nil {
		t.Fatalf("ValidarConexion falló: %v", err)
	}
}

func TestSheetsNoAutenticadoDevuelveError(t *testing.T) {
	svc := NewService("hoja_123") // sin client, modo stub

	if err := svc.RegistrarFila([]interface{}{"x"}); err == nil {
		t.Fatal("esperaba error por no estar autenticado")
	}
	if svc.ExisteHoja() {
		t.Fatal("esperaba ExisteHoja=false sin autenticar")
	}
	if err := svc.CrearColumnasSiNoExisten([]string{"a"}); err == nil {
		t.Fatal("esperaba error por no estar autenticado")
	}
	if err := svc.ValidarConexion(); err == nil {
		t.Fatal("esperaba error por no estar autenticado")
	}
}

func TestSheetsOAuthConfigYToken(t *testing.T) {
	creds := []byte(`{
		"installed": {
			"client_id": "123.apps.googleusercontent.com",
			"client_secret": "abcdef",
			"redirect_uris": ["http://127.0.0.1:18081"],
			"auth_uri": "https://accounts.google.com/o/oauth2/auth",
			"token_uri": "https://oauth2.googleapis.com/token"
		}
	}`)
	cfg, err := OAuthConfig(creds)
	if err != nil {
		t.Fatalf("OAuthConfig falló: %v", err)
	}
	if cfg == nil || cfg.ClientID != "123.apps.googleusercontent.com" {
		t.Fatal("configuración OAuth inválida")
	}

	tokJSON := []byte(`{"access_token":"ya29.xxx","refresh_token":"1//yyy","expiry":"2026-12-17T00:00:00Z"}`)
	tok, err := TokenDesdeArchivo(tokJSON)
	if err != nil {
		t.Fatalf("TokenDesdeArchivo falló: %v", err)
	}
	if tok.AccessToken != "ya29.xxx" || tok.RefreshToken != "1//yyy" {
		t.Fatal("token parseado incorrectamente")
	}

	c := ClienteConToken(cfg, tok)
	if c == nil {
		t.Fatal("ClienteConToken devolvió nil")
	}
}
