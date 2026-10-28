package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	minMemoryKiB   = 8192
	maxMemoryKiB   = 1 << 20
	minIterations  = 2
	maxIterations  = 10
	minParallelism = 1
	maxParallelism = 16
	minSaltLength  = 16
	maxSaltLength  = 64
	minKeyLength   = 16
	maxKeyLength   = 64
	maxPasswordCap = 128
)

var (
	ErrPasswordEmpty   = errors.New("password must not be empty")
	ErrPasswordTooLong = errors.New("password exceeds the maximum length")
	ErrInvalidHash     = errors.New("invalid password hash")
)

// Params is the Argon2id cost for new hashes. Compare reads the cost from the
// stored PHC string and still rejects a cost outside these bounds.
type Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
	MaxPassword int
}

// Argon2id hashes passwords with Argon2id and encodes them as PHC strings.
type Argon2id struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLength  uint32
	keyLength   uint32
	maxPassword int
}

// NewArgon2id builds a hasher. The raw password is never part of a returned error.
func NewArgon2id(p Params) (*Argon2id, error) {
	if err := inRange("memory_kib", int(p.MemoryKiB), minMemoryKiB, maxMemoryKiB); err != nil {
		return nil, err
	}
	if err := inRange("iterations", int(p.Iterations), minIterations, maxIterations); err != nil {
		return nil, err
	}
	if err := inRange("parallelism", int(p.Parallelism), minParallelism, maxParallelism); err != nil {
		return nil, err
	}
	if err := inRange("salt_length", int(p.SaltLength), minSaltLength, maxSaltLength); err != nil {
		return nil, err
	}
	if err := inRange("key_length", int(p.KeyLength), minKeyLength, maxKeyLength); err != nil {
		return nil, err
	}
	if err := inRange("max password length", p.MaxPassword, 1, maxPasswordCap); err != nil {
		return nil, err
	}
	return &Argon2id{
		memory:      p.MemoryKiB,
		iterations:  p.Iterations,
		parallelism: p.Parallelism,
		saltLength:  p.SaltLength,
		keyLength:   p.KeyLength,
		maxPassword: p.MaxPassword,
	}, nil
}

// Hash returns $argon2id$v=19$m=...,t=...,p=...$salt$hash.
func (h *Argon2id) Hash(password string) (string, error) {
	if err := h.checkPassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, h.saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("argon2id salt: %w", err)
	}
	sum := argon2.IDKey([]byte(password), salt, h.iterations, h.memory, h.parallelism, h.keyLength)
	return encodePHC(h.memory, h.iterations, h.parallelism, salt, sum), nil
}

// Compare checks password against a PHC hash. A mismatch is (false, nil).
func (h *Argon2id) Compare(encodedHash, password string) (bool, error) {
	if err := h.checkPassword(password); err != nil {
		return false, err
	}
	decoded, err := decodePHC(encodedHash)
	if err != nil {
		return false, ErrInvalidHash
	}
	sum := argon2.IDKey([]byte(password), decoded.salt, decoded.iterations, decoded.memory, decoded.parallelism, uint32(len(decoded.key)))
	return subtle.ConstantTimeCompare(sum, decoded.key) == 1, nil
}

func (h *Argon2id) checkPassword(password string) error {
	if password == "" {
		return ErrPasswordEmpty
	}
	if len(password) > h.maxPassword {
		return ErrPasswordTooLong
	}
	return nil
}

func inRange(name string, v, lo, hi int) error {
	if v < lo || v > hi {
		return fmt.Errorf("argon2id %s must be between %d and %d", name, lo, hi)
	}
	return nil
}

type phcHash struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	salt        []byte
	key         []byte
}

func encodePHC(memory, iterations uint32, parallelism uint8, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		iterations,
		parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

func decodePHC(encoded string) (phcHash, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return phcHash{}, ErrInvalidHash
	}
	version, err := strconv.Atoi(strings.TrimPrefix(parts[2], "v="))
	if err != nil || !strings.HasPrefix(parts[2], "v=") || version != argon2.Version {
		return phcHash{}, ErrInvalidHash
	}
	var memory, iterations, parallelism int
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return phcHash{}, ErrInvalidHash
	}
	if fmt.Sprintf("m=%d,t=%d,p=%d", memory, iterations, parallelism) != parts[3] {
		return phcHash{}, ErrInvalidHash
	}
	if memory < minMemoryKiB || memory > maxMemoryKiB ||
		iterations < minIterations || iterations > maxIterations ||
		parallelism < minParallelism || parallelism > maxParallelism {
		return phcHash{}, ErrInvalidHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < minSaltLength || len(salt) > maxSaltLength {
		return phcHash{}, ErrInvalidHash
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) < minKeyLength || len(key) > maxKeyLength {
		return phcHash{}, ErrInvalidHash
	}
	return phcHash{
		memory:      uint32(memory),
		iterations:  uint32(iterations),
		parallelism: uint8(parallelism),
		salt:        salt,
		key:         key,
	}, nil
}
