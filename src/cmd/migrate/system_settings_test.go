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
		RouterAddress:          "127.0.0.1:5760",
	}}
	seed, err := buildSystemSettingsSeed(cfg)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(seed.caEncB64)
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := appcrypto.NewSettingsCipher(cfg.Secrets.SystemSettingsEncKey, cfg.Secrets.SystemSettingsEncKeyID)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := cipher.Decrypt(raw, seed.caEncKeyID, appcrypto.SettingsCAAD)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := systemsettings.CAConfigFromSealJSON(plain)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ca.Certificate, "BEGIN CERTIFICATE") || ca.Fingerprint == "" {
		t.Fatalf("ca=%+v", ca)
	}
	if seed.routerAddress != "127.0.0.1:5760" {
		t.Fatalf("router=%q", seed.routerAddress)
	}
}

func TestRenderMigrations_SystemSettingsOnly(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	body := "decode('" + systemSettingsCAEncB64Placeholder + "', 'base64'),\n" +
		"'" + systemSettingsCAEncKeyIDPlaceholder + "',\n" +
		"'" + routerAddressPlaceholder + "'\n"
	if err := os.WriteFile(filepath.Join(src, "000012_system_settings.up.sql"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	seed := systemSettingsSeed{
		caEncB64:      "Y2lwaGVy",
		caEncKeyID:    "v1",
		routerAddress: "host:1",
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
	if strings.Contains(text, "{{") || !strings.Contains(text, "Y2lwaGVy") || !strings.Contains(text, "host:1") {
		t.Fatalf("rendered=%s", text)
	}
}
