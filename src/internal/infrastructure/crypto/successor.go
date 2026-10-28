package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

const successorKeyBytes = 32

// ErrSuccessorUnavailable means the sealed refresh token cannot be opened.
// The cause is not wrapped: a GCM failure must not become an oracle.
var ErrSuccessorUnavailable = errors.New("successor token unavailable")

// SuccessorCipher seals a successor refresh token with AES-256-GCM.
// The stored form is nonce || ciphertext. AAD binds the seal to the
// superseded row's token hash.
type SuccessorCipher struct {
	aead  cipher.AEAD
	keyID string
}

// NewSuccessorCipher expects standard base64 of exactly 32 bytes.
func NewSuccessorCipher(encodedKey, keyID string) (*SuccessorCipher, error) {
	if keyID == "" {
		return nil, errors.New("successor cipher: key id must not be empty")
	}
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil || len(key) != successorKeyBytes {
		return nil, errors.New("successor cipher: key must be standard base64 of 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("successor cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("successor cipher: %w", err)
	}
	return &SuccessorCipher{aead: aead, keyID: keyID}, nil
}

func (c *SuccessorCipher) KeyID() string { return c.keyID }

func (c *SuccessorCipher) Encrypt(plaintext string, aad []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("successor cipher: nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, []byte(plaintext), aad), nil
}

func (c *SuccessorCipher) Decrypt(ciphertext []byte, keyID string, aad []byte) (string, error) {
	if keyID != c.keyID {
		return "", ErrSuccessorUnavailable
	}
	nonceSize := c.aead.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", ErrSuccessorUnavailable
	}
	plaintext, err := c.aead.Open(nil, ciphertext[:nonceSize], ciphertext[nonceSize:], aad)
	if err != nil {
		return "", ErrSuccessorUnavailable
	}
	return string(plaintext), nil
}
