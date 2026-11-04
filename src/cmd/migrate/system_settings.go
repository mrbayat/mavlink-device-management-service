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

	systemSettingsCAEncB64Placeholder     = "{{SYSTEM_SETTINGS_CA_CONFIG_ENC_B64}}"
	systemSettingsServerEncB64Placeholder = "{{SYSTEM_SETTINGS_SERVER_CONFIG_ENC_B64}}"
	systemSettingsCAEncKeyIDPlaceholder   = "{{SYSTEM_SETTINGS_CA_ENC_KEY_ID}}"
	routerAddressPlaceholder              = "{{ROUTER_ADDRESS}}"
	routerPortPlaceholder                 = "{{ROUTER_PORT}}"
)

type systemSettingsSeed struct {
	caEncB64      string
	serverEncB64  string
	caEncKeyID    string
	routerAddress string
	routerPort    string
}

func shouldSeedSystemSettings(command, arg string, version uint) bool {
	return shouldSeedMigration(command, arg, version, systemSettingsMigrationVersion)
}

func buildSystemSettingsSeed(cfg *config.Config) (systemSettingsSeed, error) {
	key := strings.TrimSpace(cfg.Secrets.SystemSettingsEncKey)
	keyID := strings.TrimSpace(cfg.Secrets.SystemSettingsEncKeyID)
	router := strings.TrimSpace(cfg.Secrets.RouterAddress)
	port := strings.TrimSpace(cfg.Secrets.RouterPort)
	switch {
	case key == "":
		return systemSettingsSeed{}, errors.New("SYSTEM_SETTINGS_ENC_KEY is required to apply the system settings seed")
	case keyID == "":
		return systemSettingsSeed{}, errors.New("SYSTEM_SETTINGS_ENC_KEY_ID is required to apply the system settings seed")
	case router == "":
		return systemSettingsSeed{}, errors.New("ROUTER_ADDRESS is required to apply the system settings seed")
	case port == "":
		return systemSettingsSeed{}, errors.New("ROUTER_PORT is required to apply the system settings seed")
	case strings.ContainsAny(keyID, "'"):
		return systemSettingsSeed{}, errors.New("SYSTEM_SETTINGS_ENC_KEY_ID must not contain a single quote")
	}

	issuer := appcert.NewIssuer()
	caIssued, err := issuer.IssueCA()
	if err != nil {
		return systemSettingsSeed{}, fmt.Errorf("issue ca: %w", err)
	}
	serverIssued, err := issuer.IssueServer(caIssued.Certificate, caIssued.PrivateKey, router)
	if err != nil {
		return systemSettingsSeed{}, fmt.Errorf("issue server: %w", err)
	}

	settings, err := systemsettings.New(
		caConfigFromIssued(caIssued),
		serverConfigFromIssued(serverIssued),
		router,
		port,
	)
	if err != nil {
		return systemSettingsSeed{}, err
	}

	cipher, err := appcrypto.NewSettingsCipher(key, keyID)
	if err != nil {
		return systemSettingsSeed{}, err
	}
	caEncB64, err := sealSettingsB64(cipher, settings.CA, appcrypto.SettingsCAAD)
	if err != nil {
		return systemSettingsSeed{}, err
	}
	serverEncB64, err := sealSettingsB64(cipher, settings.Server, appcrypto.SettingsServerAAD)
	if err != nil {
		return systemSettingsSeed{}, err
	}
	return systemSettingsSeed{
		caEncB64:      caEncB64,
		serverEncB64:  serverEncB64,
		caEncKeyID:    cipher.KeyID(),
		routerAddress: settings.RouterAddress,
		routerPort:    settings.RouterPort,
	}, nil
}

type sealJSON interface {
	SealJSON() ([]byte, error)
}

func sealSettingsB64(cipher *appcrypto.SettingsCipher, material sealJSON, aad []byte) (string, error) {
	plain, err := material.SealJSON()
	if err != nil {
		return "", err
	}
	sealed, err := cipher.Encrypt(plain, aad)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func caConfigFromIssued(in appcert.Issued) systemsettings.CAConfig {
	return systemsettings.CAConfig{
		Certificate: in.Certificate,
		PrivateKey:  in.PrivateKey,
		Fingerprint: in.Fingerprint,
		NotBefore:   in.NotBefore,
		NotAfter:    in.NotAfter,
	}
}

func serverConfigFromIssued(in appcert.IssuedServer) systemsettings.ServerConfig {
	return systemsettings.ServerConfig{
		Certificate: in.Certificate,
		PrivateKey:  in.PrivateKey,
		Fingerprint: in.Fingerprint,
		NotBefore:   in.NotBefore,
		NotAfter:    in.NotAfter,
		DNS:         in.DNS,
	}
}

func sqlStringLiteral(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func systemSettingsPlaceholders(seed systemSettingsSeed) []seedPlaceholder {
	return []seedPlaceholder{
		{systemSettingsCAEncB64Placeholder, seed.caEncB64, "system settings ca blob"},
		{systemSettingsServerEncB64Placeholder, seed.serverEncB64, "system settings server blob"},
		{systemSettingsCAEncKeyIDPlaceholder, sqlStringLiteral(seed.caEncKeyID), "system settings key id"},
		{routerAddressPlaceholder, sqlStringLiteral(seed.routerAddress), "router address"},
		{routerPortPlaceholder, sqlStringLiteral(seed.routerPort), "router port"},
	}
}
