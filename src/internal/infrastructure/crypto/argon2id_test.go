package crypto

import (
	"strings"
	"testing"
)

func testHasher(t *testing.T) *Argon2id {
	t.Helper()
	h, err := NewArgon2id(Params{
		MemoryKiB:   minMemoryKiB,
		Iterations:  minIterations,
		Parallelism: minParallelism,
		SaltLength:  minSaltLength,
		KeyLength:   minKeyLength,
		MaxPassword: 128,
	})
	if err != nil {
		t.Fatalf("NewArgon2id: %v", err)
	}
	return h
}

func TestArgon2idHashAndCompare(t *testing.T) {
	h := testHasher(t)
	const password = "correct horse battery"
	encoded, err := h.Hash(password)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if strings.Contains(encoded, password) {
		t.Fatal("encoded hash contains the raw password")
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$") {
		t.Fatalf("hash %q is not argon2id PHC", encoded)
	}
	ok, err := h.Compare(encoded, password)
	if err != nil || !ok {
		t.Fatalf("Compare match: ok=%v err=%v", ok, err)
	}
	ok, err = h.Compare(encoded, "wrong password")
	if err != nil || ok {
		t.Fatalf("Compare mismatch: ok=%v err=%v", ok, err)
	}
}

func TestArgon2idRejectsIllegalPassword(t *testing.T) {
	h := testHasher(t)
	if _, err := h.Hash(""); err != ErrPasswordEmpty {
		t.Fatalf("empty Hash: %v", err)
	}
	long := strings.Repeat("a", 129)
	if _, err := h.Hash(long); err != ErrPasswordTooLong {
		t.Fatalf("long Hash: %v", err)
	}
}
