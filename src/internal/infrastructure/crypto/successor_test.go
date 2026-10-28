package crypto

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func TestSuccessorCipherBindsTheTokenHash(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	cipher, err := NewSuccessorCipher(key, "v1")
	if err != nil {
		t.Fatalf("NewSuccessorCipher: %v", err)
	}
	sealed, err := cipher.Encrypt("next-refresh", []byte("token-hash"))
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	got, err := cipher.Decrypt(sealed, "v1", []byte("token-hash"))
	if err != nil || got != "next-refresh" {
		t.Fatalf("Decrypt = %q %v", got, err)
	}
	if _, err := cipher.Decrypt(sealed, "v1", []byte("other-hash")); !errors.Is(err, ErrSuccessorUnavailable) {
		t.Fatalf("wrong aad error = %v", err)
	}
	if _, err := cipher.Decrypt(sealed, "other", []byte("token-hash")); !errors.Is(err, ErrSuccessorUnavailable) {
		t.Fatalf("wrong key id error = %v", err)
	}
}
