package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/golang-migrate/migrate/v4"

	"mavlink-device-management-service/internal/config"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

const (
	superadminMigrationVersion        = 9
	superadminPasswordHashPlaceholder = "{{SUPERADMIN_PASSWORD_HASH}}"
)

const phcBody = `\$argon2id\$v=19\$m=\d+,t=\d+,p=\d+\$[A-Za-z0-9+/]+\$[A-Za-z0-9+/]+`

var (
	phcPattern    = regexp.MustCompile("^" + phcBody + "$")
	phcLogPattern = regexp.MustCompile(phcBody)
)

func migrationSource(source, command, arg, dsn string, cfg *config.Config) (string, func(), error) {
	cleanup := func() {}
	probe, err := migrate.New(source, dsn)
	if err != nil {
		return "", cleanup, fmt.Errorf("probe migrations: %w", err)
	}
	version := currentVersion(probe)
	sourceErr, dbErr := probe.Close()
	if err := errors.Join(sourceErr, dbErr); err != nil {
		return "", cleanup, fmt.Errorf("close migration probe: %w", err)
	}
	if !shouldSeedSuperadmin(command, arg, version) {
		return source, cleanup, nil
	}

	hash, err := hashSuperadminPassword(cfg)
	if err != nil {
		return "", cleanup, err
	}
	dir, err := migrationDir(source)
	if err != nil {
		return "", cleanup, err
	}
	rendered, err := renderMigrations(dir, hash)
	if err != nil {
		return "", cleanup, err
	}
	cleanup = func() { _ = os.RemoveAll(rendered) }
	renderedURL, err := fileURL(rendered)
	if err != nil {
		cleanup()
		return "", func() {}, err
	}
	return renderedURL, cleanup, nil
}

func shouldSeedSuperadmin(command, arg string, version uint) bool {
	if version >= superadminMigrationVersion {
		return false
	}
	switch command {
	case "up":
		return true
	case "goto":
		target, ok := parseInt(arg)
		return ok && target >= superadminMigrationVersion
	default:
		return false
	}
}

func hashSuperadminPassword(cfg *config.Config) (string, error) {
	if strings.TrimSpace(cfg.Secrets.SuperadminPassword) == "" {
		return "", errors.New("SUPERADMIN_PASSWORD is required to apply the superadmin seed")
	}
	cost := cfg.Auth.Password.Argon2
	hasher, err := appcrypto.NewArgon2id(appcrypto.Params{
		MemoryKiB:   uint32(cost.MemoryKiB),
		Iterations:  uint32(cost.Iterations),
		Parallelism: uint8(cost.Parallelism),
		SaltLength:  uint32(cost.SaltLength),
		KeyLength:   uint32(cost.KeyLength),
		MaxPassword: cfg.Auth.Password.MaxLength,
	})
	if err != nil {
		return "", fmt.Errorf("argon2id: %w", err)
	}
	hash, err := hasher.Hash(cfg.Secrets.SuperadminPassword)
	if err != nil {
		return "", fmt.Errorf("hash superadmin password: %w", err)
	}
	if !phcPattern.MatchString(hash) {
		return "", errors.New("superadmin password hash is not an argon2id PHC string")
	}
	return hash, nil
}

func migrationDir(source string) (string, error) {
	const prefix = "file://"
	if !strings.HasPrefix(source, prefix) {
		return "", fmt.Errorf("migration source %q is not a file URL", source)
	}
	dir := strings.TrimPrefix(source, prefix)
	if dir == "" {
		return "", errors.New("migration source directory is empty")
	}
	return dir, nil
}

func fileURL(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	return u.String(), nil
}

func renderMigrations(srcDir, hash string) (dir string, err error) {
	if !phcPattern.MatchString(hash) {
		return "", errors.New("superadmin password hash is not an argon2id PHC string")
	}
	dir, err = os.MkdirTemp("", "management-migrations-")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return "", err
	}
	replaced := false
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".sql") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(srcDir, name))
		if err != nil {
			return "", err
		}
		text := string(body)
		if strings.Contains(text, superadminPasswordHashPlaceholder) {
			if replaced {
				return "", errors.New("superadmin password placeholder appears in more than one migration")
			}
			text = strings.ReplaceAll(text, superadminPasswordHashPlaceholder, hash)
			replaced = true
			if strings.Contains(text, superadminPasswordHashPlaceholder) {
				return "", errors.New("superadmin password placeholder was not fully replaced")
			}
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			return "", err
		}
	}
	if !replaced {
		return "", errors.New("superadmin password placeholder is missing from migrations")
	}
	return dir, nil
}

func redactSecret(text string) string {
	return phcLogPattern.ReplaceAllString(text, "[redacted]")
}

func currentVersion(m *migrate.Migrate) uint {
	v, _, err := m.Version()
	if err != nil {
		return 0
	}
	return v
}
