package smtp

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"asistente-facturacion/internal/core/ports"
)

// Service implementa CorreoService usando SMTP/Gmail API
type Service struct {
	host   string
	port   int
	user   string
	pass   string
	autenticado bool
}

// NewService crea una instancia del servicio de correo
func NewService(host string, port int, user, pass string) *Service {
	return &Service{
		host:   host,
		port:   port,
		user:   user,
		pass:   pass,
	}
}

// Enviar envía un correo electrónico con opcionales adjuntos (XML/PDF de factura)
func (s *Service) Enviar(destinatario string, asunto string, cuerpo string, adjuntos []ports.Adjunto) error {
	if s.user == "" || s.pass == "" {
		return fmt.Errorf("credenciales SMTP no configuradas")
	}

	log.Printf("Enviando correo a %s: %s", destinatario, asunto)
	for _, adj := range adjuntos {
		log.Printf("  Adjunto: %s (%d bytes)", adj.NombreArchivo, len(adj.Contenido))
	}

	// Construir mensaje MIME simple
	mensaje := construirMensaje(destinatario, asunto, cuerpo, adjuntos)

	// Autenticación SMTP
	auth := smtp.PlainAuth("", s.user, s.pass, s.host)

	direccion := fmt.Sprintf("%s:%d", s.host, s.port)
	if err := smtp.SendMail(direccion, auth, s.user, []string{destinatario}, []byte(mensaje)); err != nil {
		return fmt.Errorf("error enviando correo SMTP: %v", err)
	}

	log.Printf("Correo enviado exitosamente a %s", destinatario)
	return nil
}

// EnviarSolicitudFactura envía un correo solicitando factura a un comercio sin portal
func (s *Service) EnviarSolicitudFactura(destinatario string, comercio string, rfcEmisor string, nombreEmisor string, monto float64, fecha string) error {
	asunto := fmt.Sprintf("Solicitud de factura CFDI - %s - %s", comercio, fecha)
	cuerpo := fmt.Sprintf(`
Estimado equipo de %s:

Solicitamos la emisión de factura CFDI con los siguientes datos:

Comercio: %s
RFC Emisor: %s
Nombre Emisor: %s
Monto: $%.2f
Fecha: %s

Adjunto encontrará el ticket de compra para su referencia.

Quedamos a la espera de la factura en XML y PDF.

Gracias.
`, comercio, comercio, rfcEmisor, nombreEmisor, monto, fecha)

	return s.Enviar(destinatario, asunto, cuerpo, nil)
}

// construirMensaje construye un mensaje MIME con adjuntos
func construirMensaje(destinatario string, asunto string, cuerpo string, adjuntos []ports.Adjunto) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("From: %s\r\n", "sistema"))
	builder.WriteString(fmt.Sprintf("To: %s\r\n", destinatario))
	builder.WriteString(fmt.Sprintf("Subject: %s\r\n", asunto))
	builder.WriteString("MIME-Version: 1.0\r\n")
	builder.WriteString("Content-Type: multipart/mixed; boundary=\"----=boundary\"\r\n")
	builder.WriteString("\r\n")

	// Cuerpo del mensaje
	builder.WriteString("------=boundary\r\n")
	builder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	builder.WriteString("\r\n")
	builder.WriteString(cuerpo)
	builder.WriteString("\r\n")

	// Adjuntos
	for _, adj := range adjuntos {
		builder.WriteString("------=boundary\r\n")
		builder.WriteString(fmt.Sprintf("Content-Type: application/octet-stream; name=\"%s\"\r\n", adj.NombreArchivo))
		builder.WriteString("Content-Transfer-Encoding: base64\r\n")
		builder.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n", adj.NombreArchivo))
		builder.WriteString("\r\n")
		builder.WriteString(codificarBase64(adj.Contenido))
		builder.WriteString("\r\n")
	}

	builder.WriteString("------=boundary--\r\n")

	return builder.String()
}

func codificarBase64(datos []byte) string {
	const base64Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var resultado strings.Builder
	for i := 0; i < len(datos); i += 3 {
		b1 := uint32(datos[i])
		var b2, b3 uint32
		if i+1 < len(datos) {
			b2 = uint32(datos[i+1])
		}
		if i+2 < len(datos) {
			b3 = uint32(datos[i+2])
		}
		triple := (b1 << 16) | (b2 << 8) | b3
		resultado.WriteByte(base64Chars[(triple>>18)&0x3F])
		resultado.WriteByte(base64Chars[(triple>>12)&0x3F])
		if i+1 < len(datos) {
			resultado.WriteByte(base64Chars[(triple>>6)&0x3F])
		} else {
			resultado.WriteByte('=')
		}
		if i+2 < len(datos) {
			resultado.WriteByte(base64Chars[triple&0x3F])
		} else {
			resultado.WriteByte('=')
		}
	}
	return resultado.String()
}

var _ ports.CorreoService = (*Service)(nil)
