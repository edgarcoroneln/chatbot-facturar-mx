package smtp

import (
	"log"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa CorreoService usando SMTP/Gmail API
type Service struct {
	host   string
	port   int
	user   string
	pass   string
}

// NewService crea una instancia del servicio de correo
func NewService(host string, port int, user, pass string) *Service {
	return &Service{host: host, port: port, user: user, pass: pass}
}

// Enviar envía un correo electrónico con opcionales adjuntos
func (s *Service) Enviar(destinatario string, asunto string, cuerpo string, adjuntos []ports.Adjunto) error {
	log.Printf("Enviando correo a %s: %s", destinatario, asunto)
	for _, adj := range adjuntos {
		log.Printf("  Adjunto: %s (%d bytes)", adj.NombreArchivo, len(adj.Contenido))
	}
	return nil // stub
}
