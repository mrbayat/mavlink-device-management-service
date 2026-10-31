package crypto

import (
	"errors"
	"testing"
)

func TestSettingsCipherRoundTrip(t *testing.T) {
	t.Parallel()
	key := "MP4cmyP74gdB404VUnp+OZ9KTKnJ6u46h5iJi9fQhII="
	cipher, err := NewSettingsCipher(key, "v1")
	if err != nil {
		t.Fatalf("NewSettingsCipher: %v", err)
	}
	sealed, err := cipher.Encrypt([]byte(`{"certificate":"x"}`), SettingsCAAD)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	got, err := cipher.Decrypt(sealed, "v1", SettingsCAAD)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if string(got) != `{"certificate":"x"}` {
		t.Fatalf("got %q", got)
	}
	if _, err := cipher.Decrypt(sealed, "other", SettingsCAAD); !errors.Is(err, ErrSettingsUnavailable) {
		t.Fatalf("key id: %v", err)
	}
	if _, err := cipher.Decrypt(sealed, "v1", []byte("other")); !errors.Is(err, ErrSettingsUnavailable) {
		t.Fatalf("aad: %v", err)
	}
}
