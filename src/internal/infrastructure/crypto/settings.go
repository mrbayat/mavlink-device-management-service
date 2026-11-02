package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

const settingsKeyBytes = 32

// AEAD additional data binds each sealed blob to its column/purpose.
var (
	SettingsCAAD             = []byte("system_settings.ca_config")
	SettingsServerAAD        = []byte("system_settings.server_config")
	IdentityCertificateAAD   = []byte("identity_certificates.material")
	DMLinkMaterialAAD        = []byte("dm_links.material")
	GCSControllerMaterialAAD = []byte("gcs_controllers.material")
)

// ErrSettingsUnavailable means a sealed settings blob cannot be opened.
// The cause is not wrapped: a GCM failure must not become an oracle.
var ErrSettingsUnavailable = errors.New("system settings ciphertext unavailable")

// SettingsCipher seals system settings material with AES-256-GCM.
// The stored form is nonce || ciphertext.
type SettingsCipher struct {
	aead  cipher.AEAD
	keyID string
}

// NewSettingsCipher expects standard base64 of exactly 32 bytes.
func NewSettingsCipher(encodedKey, keyID string) (*SettingsCipher, error) {
	if keyID == "" {
		return nil, errors.New("settings cipher: key id must not be empty")
	}
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil || len(key) != settingsKeyBytes {
		return nil, errors.New("settings cipher: key must be standard base64 of 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("settings cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("settings cipher: %w", err)
	}
	return &SettingsCipher{aead: aead, keyID: keyID}, nil
}

func (c *SettingsCipher) KeyID() string { return c.keyID }

func (c *SettingsCipher) Encrypt(plaintext, aad []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("settings cipher: nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, plaintext, aad), nil
}

func (c *SettingsCipher) Decrypt(ciphertext []byte, keyID string, aad []byte) ([]byte, error) {
	if keyID != c.keyID {
		return nil, ErrSettingsUnavailable
	}
	nonceSize := c.aead.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrSettingsUnavailable
	}
	plaintext, err := c.aead.Open(nil, ciphertext[:nonceSize], ciphertext[nonceSize:], aad)
	if err != nil {
		return nil, ErrSettingsUnavailable
	}
	return plaintext, nil
}
