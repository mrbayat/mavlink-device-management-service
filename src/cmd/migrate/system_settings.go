package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	appcert "mavlink-device-management-service/internal/application/cert"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

const (
	systemSettingsMigrationVersion = 12

	systemSettingsCAEncB64Placeholder   = "{{SYSTEM_SETTINGS_CA_CONFIG_ENC_B64}}"
	systemSettingsCAEncKeyIDPlaceholder = "{{SYSTEM_SETTINGS_CA_ENC_KEY_ID}}"
	routerAddressPlaceholder            = "{{ROUTER_ADDRESS}}"
)

type systemSettingsSeed struct {
	caEncB64      string
	caEncKeyID    string
	routerAddress string
}

func shouldSeedSystemSettings(command, arg string, version uint) bool {
	return shouldSeedMigration(command, arg, version, systemSettingsMigrationVersion)
}

func buildSystemSettingsSeed(cfg *config.Config) (systemSettingsSeed, error) {
	key := strings.TrimSpace(cfg.Secrets.SystemSettingsEncKey)
	keyID := strings.TrimSpace(cfg.Secrets.SystemSettingsEncKeyID)
	router := strings.TrimSpace(cfg.Secrets.RouterAddress)
	switch {
	case key == "":
		return systemSettingsSeed{}, errors.New("SYSTEM_SETTINGS_ENC_KEY is required to apply the system settings seed")
	case keyID == "":
		return systemSettingsSeed{}, errors.New("SYSTEM_SETTINGS_ENC_KEY_ID is required to apply the system settings seed")
	case router == "":
		return systemSettingsSeed{}, errors.New("ROUTER_ADDRESS is required to apply the system settings seed")
	case strings.ContainsAny(keyID, "'"):
		return systemSettingsSeed{}, errors.New("SYSTEM_SETTINGS_ENC_KEY_ID must not contain a single quote")
	}

	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		return systemSettingsSeed{}, fmt.Errorf("issue ca: %w", err)
	}
	settings, err := systemsettings.New(systemsettings.CAConfig{
		Certificate: issued.Certificate,
		PrivateKey:  issued.PrivateKey,
		Fingerprint: issued.Fingerprint,
		NotBefore:   issued.NotBefore,
		NotAfter:    issued.NotAfter,
	}, router)
	if err != nil {
		return systemSettingsSeed{}, err
	}
	plain, err := settings.CA.SealJSON()
	if err != nil {
		return systemSettingsSeed{}, err
	}
	cipher, err := appcrypto.NewSettingsCipher(key, keyID)
	if err != nil {
		return systemSettingsSeed{}, err
	}
	sealed, err := cipher.Encrypt(plain, appcrypto.SettingsCAAD)
	if err != nil {
		return systemSettingsSeed{}, err
	}
	return systemSettingsSeed{
		caEncB64:      base64.StdEncoding.EncodeToString(sealed),
		caEncKeyID:    cipher.KeyID(),
		routerAddress: settings.RouterAddress,
	}, nil
}

func sqlStringLiteral(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
