package ports

import (
	"errors"
	"strconv"

	"asistente-facturacion/internal/core/domain"
)

// RecetaRepository guarda las recetas de portal (compartidas entre usuarios) y las credenciales
// de portal de cada usuario (cifradas).
type RecetaRepository interface {
	GuardarReceta(r *domain.RecetaPortal) error
	ObtenerRecetaPorDominio(dominio string) (*domain.RecetaPortal, error) // nil, nil si no hay
	ListarRecetas() ([]*domain.RecetaPortal, error)
	GuardarCredencialPortal(tenantID int64, dominio, usuario, contrasenaCifrada string) error
	ObtenerCredencialPortal(tenantID int64, dominio string) (usuario, contrasenaCifrada string, err error)
}

// ElementoPagina es un elemento con el que se puede interactuar, como lo ve el agente.
type ElementoPagina struct {
	Indice   int      `json:"i"`
	Tipo     string   `json:"tipo"` // input, password, select, button, link, captcha
	Etiqueta string   `json:"etiqueta"`
	Selector string   `json:"-"`
	Opciones []string `json:"opciones,omitempty"`
}

// ManejadorEjecucion conecta la ejecución de una receta con el usuario y con la IA.
type ManejadorEjecucion struct {
	// PedirCaptcha manda la imagen al usuario y espera su respuesta.
	PedirCaptcha func(imagen []byte) (string, error)
	// Reparar elige el elemento que reemplaza a un paso que ya no funciona (puede ser nil).
	Reparar func(paso domain.PasoReceta, elementos []ElementoPagina) (selector string, err error)
}

// ResultadoEjecucion es lo que se obtuvo al ejecutar o explorar un portal.
type ResultadoEjecucion struct {
	XML, PDF        []byte
	PasosReparados  map[int]string      // índice del paso -> selector nuevo
	PasosExplorados []domain.PasoReceta // pasos que siguió el agente (modo explorador)
	Mensaje         string              // texto visible al terminar (p. ej. el error del portal)
}

// ErrPasoFallido indica que un paso de la receta no se pudo hacer ni reparar.
type ErrPasoFallido struct {
	Indice  int
	Paso    domain.PasoReceta
	Detalle string
}

func (e *ErrPasoFallido) Error() string {
	return "el paso " + strconv.Itoa(e.Indice+1) + " (" + e.Paso.Descripcion + ") falló: " + e.Detalle
}

// ErrSinNavegadorVisible: el modo «enséñame» necesita abrir una ventana (solo en la máquina local).
var ErrSinNavegadorVisible = errors.New("no se puede abrir un navegador visible en este servidor")

// EjecutorRecetas sigue recetas (y explora portales nuevos) en un navegador.
type EjecutorRecetas interface {
	EjecutarReceta(r *domain.RecetaPortal, vars map[string]string, h ManejadorEjecucion) (*ResultadoEjecucion, error)
	// Explorar deja que el agente navegue el portal desde urlInicio hasta descargar la factura.
	Explorar(urlInicio string, objetivo string, vars map[string]string, agente AgenteNavegador, h ManejadorEjecucion) (*ResultadoEjecucion, error)
}

// EventoGrabado es una acción del usuario capturada en modo «enséñame».
type EventoGrabado struct {
	Tipo          string  `json:"tipo"` // llenar, seleccionar, clic, descarga
	Selector      string  `json:"selector"`
	Valor         string  `json:"valor"`
	TipoCampo     string  `json:"tipo_campo"`
	Etiqueta      string  `json:"etiqueta"`
	ImagenCercana string  `json:"imagen"` // selector de una imagen junto al campo (CAPTCHA)
	URL           string  `json:"url"`
	Momento       float64 `json:"t"` // milisegundos (reloj del navegador) para ordenar los eventos
}

// SesionGrabacion es una ventana abierta donde el usuario factura y el bot graba.
type SesionGrabacion interface {
	Terminada() <-chan struct{} // se cierra cuando el usuario cierra la ventana
	Terminar() ([]EventoGrabado, error)
	Descargas() (xml, pdf []byte)
}

// GrabadorRecetas abre el portal en una ventana visible y graba lo que hace el usuario.
type GrabadorRecetas interface {
	IniciarGrabacion(urlInicio string) (SesionGrabacion, error)
}

// AccionAgente es la decisión del agente explorador en un paso.
type AccionAgente struct {
	Accion   string `json:"accion"`   // llenar, seleccionar, clic, captcha, descargar, terminar
	Elemento int    `json:"elemento"` // índice en la lista de elementos
	Variable string `json:"variable"` // dato a escribir/seleccionar (nombre de variable)
	Razon    string `json:"razon"`
}

// AgenteNavegador decide qué hacer en una página para llegar a la factura (modelo de lenguaje).
type AgenteNavegador interface {
	SiguienteAccion(objetivo string, variables []string, elementos []ElementoPagina, textoPagina string, historial []string) (AccionAgente, error)
	ElegirElemento(descripcion string, elementos []ElementoPagina) (int, error)
}

// Opcion es un botón de respuesta en el chat.
type Opcion struct {
	Texto string
	Dato  string // lo que regresa el botón al pulsarlo (callback)
}

// TelegramConOpciones lo implementa el bot que puede mandar botones. Si el adaptador no lo
// implementa, las opciones se mandan como texto.
type TelegramConOpciones interface {
	EnviarOpciones(chatID int64, texto string, opciones []Opcion) error
}
