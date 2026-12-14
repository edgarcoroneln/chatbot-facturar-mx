package domain

import "time"

// MetricaExito almacena métricas de éxito por comercio y portal (HU-34)
type MetricaExito struct {
	ID             int64
	TenantID       int64
	Comercio       string
	PortalURL      string
	Fecha          time.Time   // fecha de la métrica (dia)
	TotalIntentos  int         // total de intentos de facturación
	Exitosos       int         // intentos exitosos
	Fallidos       int         // intentos fallidos
	TasaExito      float64     // porcentaje de éxito (0-100)
	TiempoPromedioSegundos float64 // tiempo promedio de navegación
	UltimaActualizacion time.Time // última vez que se actualizó
}

// CanarioDiario representa una prueba diaria de navegación contra un portal (HU-34)
type CanarioDiario struct {
	ID             int64
	TenantID       int64
	Comercio       string
	PortalURL      string
	Fecha          time.Time   // fecha del canario
	Exitoso        bool        // si el canario tuvo éxito
	ErrorMensaje   string      // mensaje de error si falló
	TiempoEjecucionSegundos float64 // cuánto tardó en ejecutarse
	DetectoCAPTCHA bool        // si detectó CAPTCHA durante el canario
	CreadoEn       time.Time   // cuándo se creó el registro
}
