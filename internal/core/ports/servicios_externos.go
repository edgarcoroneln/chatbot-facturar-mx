package ports

import (
)

// TelegramService define el contrato para enviar/recibir por Telegram
type TelegramService interface {
	EnviarMensaje(chatID int64, texto string) error
	EnviarDocumento(chatID int64, archivo []byte, nombreArchivo string) error
	IniciarPolling() error
	IniciarWebhook(url string) error
}

// DriveService define el contrato para Google Drive
type DriveService interface {
	SubirArchivo(nombreArchivo string, contenido []byte, carpetaID string) (string, error)
	CrearCarpeta(nombre string, carpetaPadreID string) (string, error)
}

// SheetsService define el contrato para Google Sheets
type SheetsService interface {
	RegistrarFila(fila []interface{}) error
	ExisteHoja() bool
}

// CorreoService define el contrato para enviar correo electrónico (comercios sin portal)
type CorreoService interface {
	Enviar(destinatario string, asunto string, cuerpo string, adjuntos []Adjunto) error
	EnviarSolicitudFactura(destinatario string, comercio string, rfcEmisor string, nombreEmisor string, monto float64, fecha string) error
}

// Adjunto representa un archivo adjunto para correo
type Adjunto struct {
	NombreArchivo string
	Contenido     []byte
}

// PlaywrightService define el contrato para navegación autónoma de portales
type PlaywrightService interface {
	NavegarPortal(url string, campos map[string]string) (xml []byte, pdf []byte, err error)
	CapturarCaptcha(url string) (imagen []byte, err error)
}

// ExtractorTextoPDF obtiene el texto de un PDF con texto embebido, como la Constancia de
// Situación Fiscal del SAT (HU-17).
type ExtractorTextoPDF interface {
	ExtraerTexto(pdf []byte) (string, error)
}

// LLMService define el contrato para el modelo de lenguaje (múltiple, paramétrico)
type LLMService interface {
	ExtraerDatosTicket(imagen []byte) (map[string]interface{}, error)
	ExtraerDatosCartaSituacion(pdf []byte) (map[string]interface{}, error)
	ClasificarTicket(imagen []byte) (map[string]interface{}, error)
}
