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

type migrationReplacements struct {
	superadminHash *string
	systemSettings *systemSettingsSeed
}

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

	needSuperadmin := shouldSeedSuperadmin(command, arg, version)
	needSettings := shouldSeedSystemSettings(command, arg, version)
	if !needSuperadmin && !needSettings {
		return source, cleanup, nil
	}

	reps := migrationReplacements{}
	if needSuperadmin {
		hash, err := hashSuperadminPassword(cfg)
		if err != nil {
			return "", cleanup, err
		}
		reps.superadminHash = &hash
	}
	if needSettings {
		seed, err := buildSystemSettingsSeed(cfg)
		if err != nil {
			return "", cleanup, err
		}
		reps.systemSettings = &seed
	}

	dir, err := migrationDir(source)
	if err != nil {
		return "", cleanup, err
	}
	rendered, err := renderMigrations(dir, reps)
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

func shouldSeedMigration(command, arg string, version, seedVersion uint) bool {
	if version >= seedVersion {
		return false
	}
	switch command {
	case "up":
		return true
	case "goto":
		target, ok := parseInt(arg)
		return ok && target >= int(seedVersion)
	default:
		return false
	}
}

func shouldSeedSuperadmin(command, arg string, version uint) bool {
	return shouldSeedMigration(command, arg, version, superadminMigrationVersion)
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

func renderMigrations(srcDir string, reps migrationReplacements) (dir string, err error) {
	if reps.superadminHash != nil && !phcPattern.MatchString(*reps.superadminHash) {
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
	foundSuperadmin := false
	foundSettingsCA := false
	foundSettingsKeyID := false
	foundRouter := false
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
		if reps.superadminHash != nil {
			text, foundSuperadmin, err = replaceUniquePlaceholder(
				text, superadminPasswordHashPlaceholder, *reps.superadminHash, "superadmin password", foundSuperadmin,
			)
			if err != nil {
				return "", err
			}
		}
		if reps.systemSettings != nil {
			s := reps.systemSettings
			text, foundSettingsCA, err = replaceUniquePlaceholder(
				text, systemSettingsCAEncB64Placeholder, s.caEncB64, "system settings ca blob", foundSettingsCA,
			)
			if err != nil {
				return "", err
			}
			text, foundSettingsKeyID, err = replaceUniquePlaceholder(
				text, systemSettingsCAEncKeyIDPlaceholder, sqlStringLiteral(s.caEncKeyID), "system settings key id", foundSettingsKeyID,
			)
			if err != nil {
				return "", err
			}
			text, foundRouter, err = replaceUniquePlaceholder(
				text, routerAddressPlaceholder, sqlStringLiteral(s.routerAddress), "router address", foundRouter,
			)
			if err != nil {
				return "", err
			}
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			return "", err
		}
	}
	if reps.superadminHash != nil && !foundSuperadmin {
		return "", errors.New("superadmin password placeholder is missing from migrations")
	}
	if reps.systemSettings != nil && (!foundSettingsCA || !foundSettingsKeyID || !foundRouter) {
		return "", errors.New("system settings placeholders are missing from migrations")
	}
	return dir, nil
}

// replaceUniquePlaceholder substitutes placeholder with value in at most one migration file.
func replaceUniquePlaceholder(text, placeholder, value, label string, alreadyFound bool) (string, bool, error) {
	if !strings.Contains(text, placeholder) {
		return text, alreadyFound, nil
	}
	if alreadyFound {
		return "", false, fmt.Errorf("%s placeholder appears in more than one migration", label)
	}
	text = strings.ReplaceAll(text, placeholder, value)
	if strings.Contains(text, placeholder) {
		return "", false, fmt.Errorf("%s placeholder was not fully replaced", label)
	}
	return text, true, nil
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
