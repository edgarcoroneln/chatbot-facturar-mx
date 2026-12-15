// Package ocr lee el texto de la foto de un ticket.
//
//   - Si hay Tesseract instalado (contenedor Docker / Linux) se usa ese, en español.
//   - En macOS sin Tesseract se usa el framework Vision del sistema, mediante un ayudante en
//     Swift que se compila una sola vez y se guarda en la caché del usuario.
//
// Leer el texto con OCR y sacar los datos con reglas es mucho más fiable que pedírselos a un
// modelo de visión pequeño (llava:7b inventaba comercio, total, fecha y portal).
package ocr

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed vision_macos.swift
var fuenteVision []byte

// ErrSinOCR indica que en esta máquina no hay ningún motor de OCR disponible.
var ErrSinOCR = errors.New("no hay motor de OCR disponible (instala tesseract o usa macOS)")

const tiempoMaximo = 60 * time.Second

// Lector implementa ports.OCRService.
type Lector struct {
	motor    string // "tesseract" o "vision"
	binario  string
	compilar sync.Once
	errComp  error
}

// New elige el motor disponible. Regresa ErrSinOCR si no hay ninguno.
func New() (*Lector, error) {
	if ruta, err := exec.LookPath("tesseract"); err == nil {
		return &Lector{motor: "tesseract", binario: ruta}, nil
	}
	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("swiftc"); err == nil {
			return &Lector{motor: "vision"}, nil
		}
	}
	return nil, ErrSinOCR
}

// Motor regresa el nombre del motor en uso (para el log).
func (l *Lector) Motor() string { return l.motor }

// ExtraerTexto regresa el texto de la imagen, renglón por renglón.
func (l *Lector) ExtraerTexto(imagen []byte) (string, error) {
	if len(imagen) == 0 {
		return "", errors.New("imagen vacía")
	}
	ctx, cancel := context.WithTimeout(context.Background(), tiempoMaximo)
	defer cancel()

	switch l.motor {
	case "tesseract":
		// --psm 4: una columna de texto de tamaño variable (el formato típico de un ticket)
		cmd := exec.CommandContext(ctx, l.binario, "stdin", "stdout", "-l", "spa+eng", "--psm", "4")
		cmd.Stdin = bytes.NewReader(imagen)
		return ejecutar(cmd)
	case "vision":
		bin, err := l.ayudanteVision()
		if err != nil {
			return "", err
		}
		tmp, err := os.CreateTemp("", "ticket-*.img")
		if err != nil {
			return "", err
		}
		defer os.Remove(tmp.Name())
		if _, err := tmp.Write(imagen); err != nil {
			tmp.Close()
			return "", err
		}
		tmp.Close()
		return ejecutar(exec.CommandContext(ctx, bin, tmp.Name()))
	}
	return "", ErrSinOCR
}

func ejecutar(cmd *exec.Cmd) (string, error) {
	var salida, errores bytes.Buffer
	cmd.Stdout, cmd.Stderr = &salida, &errores
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("OCR falló: %v: %s", err, strings.TrimSpace(errores.String()))
	}
	return strings.TrimSpace(salida.String()), nil
}

// ayudanteVision compila (una vez) el ayudante de Swift en la caché del usuario.
func (l *Lector) ayudanteVision() (string, error) {
	suma := sha256.Sum256(fuenteVision)
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "asistente-facturacion")
	bin := filepath.Join(dir, "ocr-vision-"+hex.EncodeToString(suma[:6]))
	l.compilar.Do(func() {
		if _, err := os.Stat(bin); err == nil {
			return
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			l.errComp = err
			return
		}
		fuente := filepath.Join(dir, "vision_macos.swift")
		if err := os.WriteFile(fuente, fuenteVision, 0o644); err != nil {
			l.errComp = err
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		out, err := exec.CommandContext(ctx, "swiftc", "-O", fuente, "-o", bin).CombinedOutput()
		if err != nil {
			l.errComp = fmt.Errorf("no se pudo compilar el OCR de macOS: %v: %s", err, out)
		}
	})
	return bin, l.errComp
}

// Preparar compila el ayudante por adelantado para que el primer ticket no tarde de más.
func (l *Lector) Preparar() error {
	if l.motor != "vision" {
		return nil
	}
	_, err := l.ayudanteVision()
	return err
}
