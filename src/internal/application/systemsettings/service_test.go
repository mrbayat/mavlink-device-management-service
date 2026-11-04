package systemsettings_test

import (
	"context"
	"testing"
	"time"

	appsystemsettings "mavlink-device-management-service/internal/application/systemsettings"
	"mavlink-device-management-service/internal/domain"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

const testSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

func TestGet_ReturnsPublicMetadata(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC().Truncate(time.Second)
	cipher := mustSettingsCipher(t)
	rec := mustSealedRecord(t, cipher, now)
	svc := appsystemsettings.NewService(&memSettings{rec: rec}, cipher)

	got, err := svc.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.RouterAddress != "mavlink.router.local" {
		t.Fatalf("router=%q", got.RouterAddress)
	}
	if got.CA.Fingerprint != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("ca=%+v", got.CA)
	}
	if got.Server.Fingerprint != "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" {
		t.Fatalf("server=%+v", got.Server)
	}
	if got.Server.DNS != "mavlink.router.local" {
		t.Fatalf("dns=%q", got.Server.DNS)
	}
	if got.CA.NotBefore.IsZero() || got.Server.NotAfter.IsZero() {
		t.Fatalf("times=%+v", got)
	}
	wantAgent := domsettings.DefaultAgentCertConfig()
	if got.AgentCertConfig != wantAgent {
		t.Fatalf("agentCert=%+v want=%+v", got.AgentCertConfig, wantAgent)
	}
	wantGCS := domsettings.DefaultGCSConnectorCertConfig()
	if got.GCSConnectorCertConfig != wantGCS {
		t.Fatalf("gcsCert=%+v want=%+v", got.GCSConnectorCertConfig, wantGCS)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()
	svc := appsystemsettings.NewService(&memSettings{err: domain.ErrSystemSettingsNotFound}, mustSettingsCipher(t))
	if _, err := svc.Get(context.Background()); err != domain.ErrSystemSettingsNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestGet_CorruptCiphertext(t *testing.T) {
	t.Parallel()
	svc := appsystemsettings.NewService(&memSettings{rec: domsettings.Record{
		CAConfigEnc:     []byte("nope"),
		ServerConfigEnc: []byte("nope"),
		EncKeyID:        "v1",
		RouterAddress:   "mavlink.router.local",
	}}, mustSettingsCipher(t))
	if _, err := svc.Get(context.Background()); err != domain.ErrSystemSettingsUnavailable {
		t.Fatalf("got %v", err)
	}
}

func TestGetMaterial_ReturnsPEM(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC().Truncate(time.Second)
	cipher := mustSettingsCipher(t)
	svc := appsystemsettings.NewService(&memSettings{rec: mustSealedRecord(t, cipher, now)}, cipher)
	got, err := svc.GetMaterial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.CA.Certificate == "" || got.CA.PrivateKey == "" {
		t.Fatalf("ca=%+v", got.CA)
	}
	if got.Server.Certificate == "" || got.Server.PrivateKey == "" || got.Server.DNS != "mavlink.router.local" {
		t.Fatalf("server=%+v", got.Server)
	}
	wantAgent := domsettings.DefaultAgentCertConfig()
	if got.AgentCertConfig != wantAgent {
		t.Fatalf("agentCert=%+v want=%+v", got.AgentCertConfig, wantAgent)
	}
	wantGCS := domsettings.DefaultGCSConnectorCertConfig()
	if got.GCSConnectorCertConfig != wantGCS {
		t.Fatalf("gcsCert=%+v want=%+v", got.GCSConnectorCertConfig, wantGCS)
	}
}

func mustSettingsCipher(t *testing.T) *appcrypto.SettingsCipher {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(testSettingsKey, "v1")
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

func mustSealedRecord(t *testing.T, cipher *appcrypto.SettingsCipher, now time.Time) domsettings.Record {
	t.Helper()
	ca := domsettings.CAConfig{
		Certificate: "-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----",
		PrivateKey:  "-----BEGIN PRIVATE KEY-----\nCA\n-----END PRIVATE KEY-----",
		Fingerprint: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		NotBefore:   now.Add(-time.Minute),
		NotAfter:    now.AddDate(1, 0, 0),
	}
	server := domsettings.ServerConfig{
		Certificate: "-----BEGIN CERTIFICATE-----\nSRV\n-----END CERTIFICATE-----",
		PrivateKey:  "-----BEGIN PRIVATE KEY-----\nSRV\n-----END PRIVATE KEY-----",
		Fingerprint: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		NotBefore:   now.Add(-time.Minute),
		NotAfter:    now.AddDate(1, 0, 0),
		DNS:         "mavlink.router.local",
	}
	caPlain, err := ca.SealJSON()
	if err != nil {
		t.Fatal(err)
	}
	serverPlain, err := server.SealJSON()
	if err != nil {
		t.Fatal(err)
	}
	caEnc, err := cipher.Encrypt(caPlain, appcrypto.SettingsCAAD)
	if err != nil {
		t.Fatal(err)
	}
	serverEnc, err := cipher.Encrypt(serverPlain, appcrypto.SettingsServerAAD)
	if err != nil {
		t.Fatal(err)
	}
	return domsettings.Record{
		CAConfigEnc:     caEnc,
		ServerConfigEnc: serverEnc,
		EncKeyID:        cipher.KeyID(),
		RouterAddress:          "mavlink.router.local",
		AgentCertConfig:        domsettings.DefaultAgentCertConfig(),
		GCSConnectorCertConfig: domsettings.DefaultGCSConnectorCertConfig(),
		CreatedAt:              now,
		UpdatedAt:              now,
	}
}

type memSettings struct {
	rec domsettings.Record
	err error
}

func (m *memSettings) Get(context.Context) (domsettings.Record, error) {
	if m.err != nil {
		return domsettings.Record{}, m.err
	}
	return m.rec, nil
}
