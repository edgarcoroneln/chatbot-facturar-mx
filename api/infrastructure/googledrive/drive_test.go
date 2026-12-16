package googledrive

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// transporteDePrueba reescribe https://www.googleapis.com hacia el servidor de prueba.
type transporteDePrueba struct {
	base *url.URL
	next http.RoundTripper
}

func (t *transporteDePrueba) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = t.base.Scheme
	req.URL.Host = t.base.Host
	return t.next.RoundTrip(req)
}

func nuevoClienteDePrueba(srv *httptest.Server) *http.Client {
	base, _ := url.Parse(srv.URL)
	return &http.Client{
		Transport: &transporteDePrueba{base: base, next: http.DefaultTransport},
	}
}

// ----- handlers de simulación de la API de Drive -----

func handlerDrive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	path := r.URL.Path

	// Google Drive usa /upload/drive/v3/files para subidas de media y /drive/v3/files para metadata
	isUpload := strings.HasPrefix(path, "/upload/drive/v3/files")
	isMeta := strings.HasPrefix(path, "/drive/v3/files")

	switch {
	case (isUpload || isMeta) && r.Method == http.MethodPost:
		// Crear archivo o carpeta
		body, _ := io.ReadAll(r.Body)
		var m map[string]interface{}
		json.Unmarshal(body, &m)
		name, _ := m["name"].(string)
		mime, _ := m["mimeType"].(string)
		if mime == "application/vnd.google-apps.folder" {
			// carpeta nueva (o existente simulada)
			id := "folder_" + strings.ReplaceAll(name, " ", "_")
			id = strings.ReplaceAll(id, "/", "_")
			if strings.Contains(name, "Existente") {
				id = "folder_existente_123"
			}
			json.NewEncoder(w).Encode(map[string]interface{}{"id": id})
			return
		}
		// archivo subido
		fileID := "file_" + strings.ReplaceAll(name, " ", "_")
		fileID = strings.ReplaceAll(fileID, "/", "_")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":         fileID,
			"webViewLink": "https://drive.google.com/file/d/" + fileID + "/view",
		})
	case (isUpload || isMeta) && r.Method == http.MethodGet:
		// Listar (buscar carpeta existente) o Get (validar conexión)
		q := r.URL.Query()
		if q.Get("q") != "" {
			// búsqueda de carpeta existente
			if strings.Contains(q.Get("q"), "Existente") {
				json.NewEncoder(w).Encode(map[string]interface{}{
					"files": []map[string]interface{}{{"id": "folder_existente_123", "name": "Carpeta Existente"}},
				})
				return
			}
			json.NewEncoder(w).Encode(map[string]interface{}{"files": []interface{}{}})
			return
		}
		if fileID := q.Get("fileId"); fileID != "" || strings.Contains(path, "/files/") {
			// files.get
			id := strings.TrimPrefix(path, "/drive/v3/files/")
			json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "name": "Carpeta Raíz", "mimeType": "application/vnd.google-apps.folder"})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"files": []interface{}{}})
	default:
		http.NotFound(w, r)
	}
}

func TestDriveAutenticadoYSubirArchivo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handlerDrive))
	defer srv.Close()
	client := nuevoClienteDePrueba(srv)

	svc, err := NewServiceWithClient("carpeta_raiz_123", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}
	if !svc.autenticado {
		t.Fatal("esperaba autenticado=true")
	}
	if svc.carpetaID != "carpeta_raiz_123" {
		t.Fatalf("carpetaID inesperado: %s", svc.carpetaID)
	}

	link, err := svc.SubirArchivo("Comprobante_Factura.pdf", []byte("contenido de prueba"), "carpeta_destino_456")
	if err != nil {
		t.Fatalf("SubirArchivo falló: %v", err)
	}
	if !strings.Contains(link, "drive.google.com/file/d/") {
		t.Fatalf("webViewLink inesperado: %s", link)
	}
	t.Logf("Link obtenido: %s", link)
}

func TestDriveCrearCarpetaEvitaDuplicados(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handlerDrive))
	defer srv.Close()
	client := nuevoClienteDePrueba(srv)

	svc, err := NewServiceWithClient("carpeta_raiz_123", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}

	// Primera creación: carpeta nueva
	id1, err := svc.CrearCarpeta("2026_12_Diciembre", "carpeta_raiz_123")
	if err != nil {
		t.Fatalf("CrearCarpeta falló: %v", err)
	}
	if id1 != "folder_2026_12_Diciembre" {
		t.Fatalf("ID de carpeta inesperado: %s", id1)
	}

	// Segunda creación con nombre "Existente": debe devolver el existente
	id2, err := svc.CrearCarpeta("Carpeta Existente", "carpeta_raiz_123")
	if err != nil {
		t.Fatalf("CrearCarpeta (existente) falló: %v", err)
	}
	if id2 != "folder_existente_123" {
		t.Fatalf("esperaba reusar carpeta existente, obtuvo: %s", id2)
	}
}

func TestDriveValidarConexion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handlerDrive))
	defer srv.Close()
	client := nuevoClienteDePrueba(srv)

	svc, err := NewServiceWithClient("carpeta_raiz_123", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}

	if err := svc.ValidarConexion(); err != nil {
		t.Fatalf("ValidarConexion falló: %v", err)
	}
}

func TestDriveNoAutenticadoDevuelveError(t *testing.T) {
	svc := NewService("carpeta_raiz_123") // sin client, modo stub

	if _, err := svc.SubirArchivo("a.pdf", []byte("x"), "carpeta"); err == nil {
		t.Fatal("esperaba error por no estar autenticado")
	}
	if _, err := svc.CrearCarpeta("x", "padre"); err == nil {
		t.Fatal("esperaba error por no estar autenticado")
	}
	if err := svc.ValidarConexion(); err == nil {
		t.Fatal("esperaba error por no estar autenticado")
	}
}

func TestDriveOAuthConfigYToken(t *testing.T) {
	creds := []byte(`{
		"installed": {
			"client_id": "123.apps.googleusercontent.com",
			"client_secret": "abcdef",
			"redirect_uris": ["http://127.0.0.1:18080"],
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
	_ = context.Background()
}

// Test que el httptest server realmente recibe las requests (prueba integral del transporte).
func TestDriveTransporteApuntaAServidorDePrueba(t *testing.T) {
	var recibida string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recibida = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"id": "file_recibido", "webViewLink": "https://drive.google.com/file/d/file_recibido/view"})
	}))
	defer srv.Close()

	client := nuevoClienteDePrueba(srv)
	svc, err := NewServiceWithClient("root", client)
	if err != nil {
		t.Fatalf("NewServiceWithClient falló: %v", err)
	}

	link, err := svc.SubirArchivo("test.pdf", []byte("datos"), "folder_1")
	if err != nil {
		t.Fatalf("SubirArchivo falló: %v", err)
	}
	if recibida != "/upload/drive/v3/files" && recibida != "/drive/v3/files" {
		t.Fatalf("la request no llegó al servidor de prueba, path=%s", recibida)
	}
	if !strings.Contains(link, "file_recibido") {
		t.Fatalf("link no refleja respuesta del servidor de prueba: %s", link)
	}
}
