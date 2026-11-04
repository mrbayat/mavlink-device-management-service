package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

func TestBuildSystemSettingsSeed_RoundTrip(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{Secrets: config.Secrets{
		SystemSettingsEncKey:   "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw=",
		SystemSettingsEncKeyID: "v1",
		RouterAddress:          "mavlink.router.local",
		RouterPort:             "8086",
	}}
	seed, err := buildSystemSettingsSeed(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := appcrypto.NewSettingsCipher(cfg.Secrets.SystemSettingsEncKey, cfg.Secrets.SystemSettingsEncKeyID)
	if err != nil {
		t.Fatal(err)
	}

	caRaw, err := base64.StdEncoding.DecodeString(seed.caEncB64)
	if err != nil {
		t.Fatal(err)
	}
	caPlain, err := cipher.Decrypt(caRaw, seed.caEncKeyID, appcrypto.SettingsCAAD)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := systemsettings.CAConfigFromSealJSON(caPlain)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ca.Certificate, "BEGIN CERTIFICATE") || ca.Fingerprint == "" {
		t.Fatalf("ca=%+v", ca)
	}

	serverRaw, err := base64.StdEncoding.DecodeString(seed.serverEncB64)
	if err != nil {
		t.Fatal(err)
	}
	serverPlain, err := cipher.Decrypt(serverRaw, seed.caEncKeyID, appcrypto.SettingsServerAAD)
	if err != nil {
		t.Fatal(err)
	}
	server, err := systemsettings.ServerConfigFromSealJSON(serverPlain)
	if err != nil {
		t.Fatal(err)
	}
	if server.DNS != "mavlink.router.local" {
		t.Fatalf("dns=%q", server.DNS)
	}
	if seed.routerAddress != "mavlink.router.local" {
		t.Fatalf("router=%q", seed.routerAddress)
	}
	if seed.routerPort != "8086" {
		t.Fatalf("port=%q", seed.routerPort)
	}
}

func TestRenderMigrations_SystemSettingsOnly(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	body := "decode('" + systemSettingsCAEncB64Placeholder + "', 'base64'),\n" +
		"decode('" + systemSettingsServerEncB64Placeholder + "', 'base64'),\n" +
		"'" + systemSettingsCAEncKeyIDPlaceholder + "',\n" +
		"'" + routerAddressPlaceholder + "',\n" +
		"'" + routerPortPlaceholder + "'\n"
	if err := os.WriteFile(filepath.Join(src, "000012_system_settings.up.sql"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	seed := systemSettingsSeed{
		caEncB64:      "Y2lwaGVy",
		serverEncB64:  "c2VydmVy",
		caEncKeyID:    "v1",
		routerAddress: "host.example",
		routerPort:    "8086",
	}
	dir, err := renderMigrations(src, migrationReplacements{systemSettings: &seed})
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	got, err := os.ReadFile(filepath.Join(dir, "000012_system_settings.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if strings.Contains(text, "{{") || !strings.Contains(text, "Y2lwaGVy") || !strings.Contains(text, "c2VydmVy") || !strings.Contains(text, "host.example") || !strings.Contains(text, "8086") {
		t.Fatalf("rendered=%s", text)
	}
}
