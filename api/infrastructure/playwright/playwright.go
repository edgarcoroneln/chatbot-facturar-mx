package playwright

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"asistente-facturacion/internal/core/ports"

	"github.com/mxschmitt/playwright-go"
)

// Service implementa PlaywrightService para navegación autónoma de portales
type Service struct {
	browser    playwright.Browser
	playwright *playwright.Playwright
	headless   bool
	chromePath string
	// grabacionSinVentana: solo pruebas; el modo «enséñame» normalmente abre una ventana visible
	grabacionSinVentana bool
}

// esEscritorio indica si el bot corre en un equipo con pantalla (macOS/Windows), donde el modo
// «enséñame» puede abrir una ventana.
func esEscritorio() bool {
	return runtime.GOOS == "darwin" || runtime.GOOS == "windows"
}

// NewService crea una instancia del servicio de navegación con Playwright
func NewService(headless bool, chromePath string) *Service {
	return &Service{
		headless:   headless,
		chromePath: chromePath,
	}
}

// Iniciar lanza Playwright y Chromium
func (s *Service) Iniciar() error {
	// PLAYWRIGHT_BROWSERS_PATH debe leerse ANTES de playwright.Run()
	if s.chromePath != "" {
		if err := os.Setenv("PLAYWRIGHT_BROWSERS_PATH", s.chromePath); err != nil {
			return fmt.Errorf("no se pudo configurar PLAYWRIGHT_BROWSERS_PATH: %v", err)
		}
	}

	var err error
	s.playwright, err = playwright.Run()
	if err != nil {
		return fmt.Errorf("no se pudo iniciar Playwright: %v", err)
	}

	launchOpts := playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(s.headless),
		Args: []string{
			"--no-sandbox",
			"--disable-setuid-sandbox",
			"--disable-dev-shm-usage",
			"--disable-accelerated-2d-canvas",
			"--no-first-run",
			"--disable-gpu",
			// Sin "--single-process" ni "--no-zygote": con ellos Chromium corre en un solo proceso
			// y al cerrar la primera página se cae todo el navegador ("target closed").
		},
	}

	s.browser, err = s.playwright.Chromium.Launch(launchOpts)
	if err != nil {
		return fmt.Errorf("no se pudo lanzar Chromium: %v", err)
	}

	log.Printf("Playwright/Chromium iniciado (headless=%v)", s.headless)
	return nil
}

// Cerrar cierra el navegador y Playwright
func (s *Service) Cerrar() error {
	if s.browser != nil {
		if err := s.browser.Close(); err != nil {
			log.Printf("Error cerrando navegador: %v", err)
		}
	}
	if s.playwright != nil {
		if err := s.playwright.Stop(); err != nil {
			log.Printf("Error parando Playwright: %v", err)
		}
	}
	return nil
}

// nuevaPagina abre una pestaña; si el navegador se cerró o se cayó, lo vuelve a lanzar una vez.
func (s *Service) nuevaPagina() (playwright.Page, error) {
	if s.browser != nil && s.browser.IsConnected() {
		if p, err := s.browser.NewPage(); err == nil {
			return p, nil
		} else {
			log.Printf("No se pudo abrir pestaña (%v); relanzando Chromium", err)
		}
	} else {
		log.Printf("Chromium no está conectado; relanzando")
	}
	s.Cerrar()
	s.browser, s.playwright = nil, nil
	if err := s.Iniciar(); err != nil {
		return nil, err
	}
	return s.browser.NewPage()
}

// NavegarPortal navega el portal del comercio, llena el formulario y descarga XML/PDF
func (s *Service) NavegarPortal(url string, campos map[string]string) (xml []byte, pdf []byte, err error) {
	if s.browser == nil {
		if err := s.Iniciar(); err != nil {
			return nil, nil, err
		}
		defer s.Cerrar()
	}

	pagina, err := s.nuevaPagina()
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo crear página: %v", err)
	}
	defer pagina.Close()

	// Navegar al portal del comercio
	log.Printf("Navegando a: %s", url)
	if _, err := pagina.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
		Timeout:   playwright.Float(30000),
	}); err != nil {
		return nil, nil, fmt.Errorf("error navegando a %s: %v", url, err)
	}

	// Llenar campos del formulario de facturación
	for nombre, valor := range campos {
		if valor == "" {
			continue
		}
		selector := fmt.Sprintf("input[name='%s'], input[id='%s'], input[placeholder*='%s']", nombre, nombre, nombre)
		if err := pagina.Fill(selector, valor, playwright.PageFillOptions{
			Timeout: playwright.Float(5000),
		}); err != nil {
			log.Printf("No se pudo llenar campo %s (selector %s): %v", nombre, selector, err)
			continue
		}
		log.Printf("Campo %s llenado con valor", nombre)
	}

	// Buscar y hacer clic en el botón de generar factura
	botones := []string{
		"button[type='submit']",
		"input[type='submit']",
		"button:has-text('Facturar')",
		"button:has-text('Generar')",
		"button:has-text('Solicitar')",
		"button:has-text('Continuar')",
	}

	botonEncontrado := false
	for _, selector := range botones {
		if cuenta, _ := pagina.Locator(selector).Count(); cuenta > 0 {
			if err := pagina.Click(selector, playwright.PageClickOptions{
				Timeout: playwright.Float(5000),
			}); err != nil {
				log.Printf("Error clickeando botón %s: %v", selector, err)
				continue
			}
			botonEncontrado = true
			log.Printf("Botón encontrado y clickeado: %s", selector)
			break
		}
	}

	if !botonEncontrado {
		return nil, nil, fmt.Errorf("no se encontró botón de facturación en el portal")
	}

	// Esperar a que se genere la factura y aparezcan los enlaces de descarga
	resultadoXML, err := pagina.Evaluate(`() => {
		const enlace = document.querySelector("a[href*='.xml'], a:has-text('XML'), a:has-text('xml')");
		return enlace ? enlace.href : null;
	}`, nil)
	if err == nil && resultadoXML != nil {
		if str, ok := resultadoXML.(string); ok && str != "" {
			xml, err = descargarArchivo(pagina, str)
			if err != nil {
				log.Printf("Error descargando XML: %v", err)
			}
		}
	}

	resultadoPDF, err := pagina.Evaluate(`() => {
		const enlace = document.querySelector("a[href*='.pdf'], a:has-text('PDF'), a:has-text('pdf')");
		return enlace ? enlace.href : null;
	}`, nil)
	if err == nil && resultadoPDF != nil {
		if str, ok := resultadoPDF.(string); ok && str != "" {
			pdf, err = descargarArchivo(pagina, str)
			if err != nil {
				log.Printf("Error descargando PDF: %v", err)
			}
		}
	}

	// Si no se pudieron descargar automáticamente, retornar señal de que se necesita intervención
	if xml == nil && pdf == nil {
		return nil, nil, fmt.Errorf("no se pudieron descargar XML y PDF del portal. Es posible que requiera intervención manual")
	}

	log.Printf("Factura generada: XML=%d bytes, PDF=%d bytes", len(xml), len(pdf))
	return xml, pdf, nil
}

// descargarArchivo descarga un archivo desde una URL usando el contexto de la página
func descargarArchivo(pagina playwright.Page, url string) ([]byte, error) {
	const script = `async (url) => {
		const respuesta = await fetch(url);
		const buffer = await respuesta.arrayBuffer();
		return Array.from(new Uint8Array(buffer));
	}`
	resultado, err := pagina.Evaluate(script, url)
	if err != nil {
		return nil, err
	}
	if arr, ok := resultado.([]interface{}); ok {
		bytes := make([]byte, len(arr))
		for i, v := range arr {
			if f, ok := v.(float64); ok {
				bytes[i] = byte(f)
			}
		}
		return bytes, nil
	}
	return nil, fmt.Errorf("formato inesperado en descarga")
}

// CapturarCaptcha toma una captura de pantalla de la página actual para enviarla al usuario (HU-26)
func (s *Service) CapturarCaptcha(url string) ([]byte, error) {
	if s.browser == nil {
		if err := s.Iniciar(); err != nil {
			return nil, err
		}
		defer s.Cerrar()
	}

	pagina, err := s.browser.NewPage()
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear página para capturar CAPTCHA: %v", err)
	}
	defer pagina.Close()

	if _, err := pagina.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
		Timeout:   playwright.Float(30000),
	}); err != nil {
		return nil, fmt.Errorf("error navegando a %s para CAPTCHA: %v", url, err)
	}

	imagen, err := pagina.Screenshot(playwright.PageScreenshotOptions{
		FullPage: playwright.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("no se pudo capturar pantalla del CAPTCHA: %v", err)
	}

	return imagen, nil
}

var _ ports.PlaywrightService = (*Service)(nil)
