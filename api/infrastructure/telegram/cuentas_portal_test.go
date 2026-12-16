package telegram

import (
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// El mensaje con la contraseña se borra del chat (HU-51).
func TestBorrarMensaje_MandaDeleteMessage(t *testing.T) {
	var borrado *tgbotapi.DeleteMessageConfig
	b := &Bot{sendFn: func(c tgbotapi.Chattable) (tgbotapi.Message, error) {
		if d, ok := c.(tgbotapi.DeleteMessageConfig); ok {
			borrado = &d
		}
		return tgbotapi.Message{}, nil
	}}
	b.borrarMensaje(7, 42)
	if borrado == nil || borrado.ChatID != 7 || borrado.MessageID != 42 {
		t.Fatalf("no se pidió borrar el mensaje: %+v", borrado)
	}
}

func TestPareceCredencial(t *testing.T) {
	si := []string{"las credenciales las tengo: yo@correo.mx, Password: Secreta1", "mi contraseña es abc123",
		"CONTRASENA: x9", "pwd=hola", "pass: 1234"}
	no := []string{"ya terminé", "AB12", "G03", "el portal pide contraseña", "olvidé mi password", "LIR2405255F9"}
	for _, t1 := range si {
		if !pareceCredencial(t1) {
			t.Errorf("debió reconocer credencial en %q", t1)
		}
	}
	for _, t2 := range no {
		if pareceCredencial(t2) {
			t.Errorf("no debió reconocer credencial en %q", t2)
		}
	}
}
