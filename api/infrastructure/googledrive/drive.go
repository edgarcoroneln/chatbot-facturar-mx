package googledrive

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"asistente-facturacion/internal/core/ports"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
)

// Scopes mínimos. Se usa drive.DriveScope (no solo drive.file) porque la app debe poder
// escribir en la carpeta que el usuario eligió en su "Mi unidad"; drive.file solo cubre
// archivos creados por la app y no garantiza acceso a carpetas preexistentes del usuario.
// Si se prefiere drive.file por principio de mínimo privilegio, cambiar el alcance y
// documentar que la carpeta destino debe haber sido creada por la propia app.
var oauthScopes = []string{drive.DriveScope}

// Service implementa DriveService usando Google Drive API v3 con OAuth2 del usuario.
type Service struct {
	carpetaID   string
	svc         *drive.Service // cliente autenticado (nil si no hay token de usuario)
	autenticado bool
	client      *http.Client // cliente OAuth2 (para renovar token y operaciones)
}

// NewService crea una instancia (modo stub / compatibilidad, no autenticado).
// Se mantiene para no romper el código existente; SubirArchivo/CrearCarpeta devolverán
// error "no autenticado" hasta que se llame a SetHTTPClient o se construya con NewServiceWithClient.
func NewService(carpetaID string) *Service {
	return &Service{carpetaID: carpetaID}
}

// NewServiceWithClient crea una instancia autenticada con un http.Client de OAuth2.
func NewServiceWithClient(carpetaID string, client *http.Client) (*Service, error) {
	svc, err := drive.New(client)
	if err != nil {
		return nil, fmt.Errorf("crear cliente Drive: %w", err)
	}
	return &Service{carpetaID: carpetaID, svc: svc, client: client, autenticado: true}, nil
}

// SetHTTPClient asigna un cliente OAuth2 autenticado (usado por tenant tras /conectar_google).
func (s *Service) SetHTTPClient(client *http.Client) error {
	svc, err := drive.New(client)
	if err != nil {
		return fmt.Errorf("crear cliente Drive: %w", err)
	}
	s.svc = svc
	s.client = client
	s.autenticado = true
	return nil
}

// OAuthConfig lee el archivo de credenciales de la app (cliente OAuth de escritorio) y
// devuelve la configuración de OAuth2. El flujo de autorización (servidor loopback,
// intercambio de código, guardado de refresh token) se maneja en la capa de Telegram
// mediante el comando /conectar_google.
func OAuthConfig(credentialsJSON []byte) (*oauth2.Config, error) {
	cfg, err := google.ConfigFromJSON(credentialsJSON, oauthScopes...)
	if err != nil {
		return nil, fmt.Errorf("leer credenciales OAuth de Drive: %w", err)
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

// Autenticar flujo de escritorio: inicia un servidor local en loopback, abre el navegador
// (o imprime la URL) y espera el callback de Google. Devuelve el *http.Client autenticado.
// Se invoca desde /conectar_google en la capa de Telegram.
func Autenticar(cfg *oauth2.Config, redirectURL string) (*oauth2.Token, *http.Server, error) {
	// Código de estado y token recibidos por el callback
	tokenChan := make(chan *oauth2.Token, 1)
	errChan := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errChan <- fmt.Errorf("Google no devolvió código de autorización")
			http.Error(w, "Autorización cancelada o fallida", http.StatusBadRequest)
			return
		}
		tok, err := cfg.Exchange(context.Background(), code)
		if err != nil {
			errChan <- fmt.Errorf("intercambiar código por token: %w", err)
			http.Error(w, "Error intercambiando código de autorización", http.StatusInternalServerError)
			return
		}
		tokenChan <- tok
		fmt.Fprintf(w, "<html><body><h2>Autorización completada</h2><p>Puedes cerrar esta ventana y volver a Telegram.</p></body></html>")
	})

	srv := &http.Server{Addr: redirectURL, Handler: mux}

	// Generar URL de autorización (acceso offline para obtener refresh token)
	authURL := cfg.AuthCodeURL("estado-aleatorio-de-venta", oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	go func() {
		log.Printf("Abre esta URL en tu navegador para autorizar Google Drive:\n%s\n", authURL)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("servidor OAuth: %w", err)
		}
	}()

	select {
	case tok := <-tokenChan:
		go srv.Shutdown(context.Background())
		return tok, srv, nil
	case err := <-errChan:
		srv.Close()
		return nil, srv, err
	}
}

// SubirArchivo sube un archivo a Google Drive usando la API real y retorna el webViewLink.
func (s *Service) SubirArchivo(nombreArchivo string, contenido []byte, carpetaID string) (string, error) {
	if !s.autenticado || s.svc == nil {
		return "", fmt.Errorf("Google Drive no autenticado. Ejecutar /conectar_google primero")
	}
	targetFolder := carpetaID
	if targetFolder == "" {
		targetFolder = s.carpetaID
	}
	if targetFolder == "" {
		return "", fmt.Errorf("no hay carpeta de destino configurada para Drive")
	}

	ext := strings.ToLower(filepath.Ext(nombreArchivo))
	mt := mime.TypeByExtension(ext)
	if mt == "" {
		mt = "application/octet-stream"
	}

	file := &drive.File{
		Name:     nombreArchivo,
		Parents:  []string{targetFolder},
		MimeType: mt,
	}

	resp, err := s.svc.Files.Create(file).
		Media(strings.NewReader(string(contenido))).
		Fields("id, webViewLink").
		Do()
	if err != nil {
		return "", fmt.Errorf("subir archivo a Drive %s: %w", nombreArchivo, err)
	}
	return resp.WebViewLink, nil
}

// CrearCarpeta crea una carpeta en Google Drive y retorna su ID.
func (s *Service) CrearCarpeta(nombre string, carpetaPadreID string) (string, error) {
	if !s.autenticado || s.svc == nil {
		return "", fmt.Errorf("Google Drive no autenticado. Ejecutar /conectar_google primero")
	}

	// Buscar si ya existe una carpeta con ese nombre bajo el padre (evitar duplicados)
	q := fmt.Sprintf("name = '%s' and mimeType = 'application/vnd.google-apps.folder' and '%s' in parents and trashed = false",
		strings.ReplaceAll(nombre, "'", "\\'"), carpetaPadreID)
	list, err := s.svc.Files.List().Q(q).Fields("files(id, name)").Do()
	if err != nil {
		return "", fmt.Errorf("buscar carpeta existente en Drive: %w", err)
	}
	if len(list.Files) > 0 {
		return list.Files[0].Id, nil
	}

	folder := &drive.File{
		Name:     nombre,
		MimeType: "application/vnd.google-apps.folder",
		Parents:  []string{carpetaPadreID},
	}
	resp, err := s.svc.Files.Create(folder).Fields("id").Do()
	if err != nil {
		return "", fmt.Errorf("crear carpeta en Drive %s: %w", nombre, err)
	}
	return resp.Id, nil
}

// CrearEstructuraCarpetasMes crea Año/MM_Mes/RFC/ si no existen y retorna el ID de la carpeta final.
func (s *Service) CrearEstructuraCarpetasMes(anio, mes, rfc string) (string, error) {
	if !s.autenticado || s.svc == nil {
		return "", fmt.Errorf("Google Drive no autenticado. Ejecutar /conectar_google primero")
	}
	if s.carpetaID == "" {
		return "", fmt.Errorf("no hay carpeta raíz de Drive configurada")
	}

	yearID, err := s.CrearCarpeta(anio, s.carpetaID)
	if err != nil {
		return "", err
	}
	mesID, err := s.CrearCarpeta(mes, yearID)
	if err != nil {
		return "", err
	}
	rfcID, err := s.CrearCarpeta(rfc, mesID)
	if err != nil {
		return "", err
	}
	return rfcID, nil
}

// ValidarConexión verifica que el acceso a Drive funcione (usa files.get sobre la carpeta raíz).
func (s *Service) ValidarConexion() error {
	if !s.autenticado || s.svc == nil {
		return fmt.Errorf("Google Drive no autenticado. Ejecutar /conectar_google primero")
	}
	if s.carpetaID == "" {
		return fmt.Errorf("no hay carpeta de destino configurada para Drive")
	}
	_, err := s.svc.Files.Get(s.carpetaID).Fields("id, name, mimeType").Do()
	if err != nil {
		return fmt.Errorf("validar conexión a Drive: %w", err)
	}
	log.Printf("Conexión a Google Drive validada: carpeta %s", s.carpetaID)
	return nil
}

// ObtenerClient devuelve el cliente HTTP autenticado (útil para renovar tokens o reusar).
func (s *Service) ObtenerClient() *http.Client {
	return s.client
}

var _ ports.DriveService = (*Service)(nil)
