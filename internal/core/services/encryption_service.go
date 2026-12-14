package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// EncryptionService implementa cifrado AES-256-GCM para credenciales y tokens (HU-23)
type EncryptionService struct {
	key []byte // clave de 32 bytes para AES-256
}

// NewEncryptionService crea un servicio de cifrado con la clave proporcionada
// La clave debe ser de 32 bytes (256 bits). Se recomienda derivarla de un secreto por tenant.
func NewEncryptionService(key []byte) (*EncryptionService, error) {
	if len(key) != 32 {
		return nil, errors.New("la clave de cifrado debe tener exactamente 32 bytes (256 bits)")
	}
	return &EncryptionService{key: key}, nil
}

// Cifrar cifra un texto plano y retorna el texto cifrado en base64
// Formato: nonce (12 bytes) + ciphertext (variable), todo en base64
func (e *EncryptionService) Cifrar(textoPlano string) (string, error) {
	bloque, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("error creando cifrador AES: %v", err)
	}

	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return "", fmt.Errorf("error creando GCM: %v", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("error generando nonce: %v", err)
	}

	cifrado := gcm.Seal(nonce, nonce, []byte(textoPlano), nil)
	return base64.StdEncoding.EncodeToString(cifrado), nil
}

// Descifrar descifra un texto cifrado en base64 y retorna el texto plano
func (e *EncryptionService) Descifrar(cifradoBase64 string) (string, error) {
	datos, err := base64.StdEncoding.DecodeString(cifradoBase64)
	if err != nil {
		return "", fmt.Errorf("error decodificando base64: %v", err)
	}

	bloque, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("error creando cifrador AES: %v", err)
	}

	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return "", fmt.Errorf("error creando GCM: %v", err)
	}

	tamanoNonce := gcm.NonceSize()
	if len(datos) < tamanoNonce {
		return "", errors.New("texto cifrado demasiado corto")
	}

	nonce, ciphertext := datos[:tamanoNonce], datos[tamanoNonce:]
	plano, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("error descifrando: %v", err)
	}

	return string(plano), nil
}

// DerivarClavePorTenant deriva una clave de cifrado única por tenant usando un secreto maestro y el tenantID
// En producción, esto debería usar una KDF (como Argon2 o PBKDF2) con el secreto maestro y el tenantID como sal
func DerivarClavePorTenant(secretoMaestro []byte, tenantID int64) []byte {
	// Implementación simple: combina el secreto maestro con el tenantID y usa los primeros 32 bytes
	// En producción se recomienda usar crypto/subtus o una librería KDF adecuada
	combinado := append(secretoMaestro, []byte(fmt.Sprintf("%d", tenantID))...)
	clave := make([]byte, 32)
	for i := 0; i < 32; i++ {
		clave[i] = combinado[i%len(combinado)]
	}
	return clave
}
