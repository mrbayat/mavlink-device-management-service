package systemsettings_test

import (
	"strings"
	"testing"
	"time"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/systemsettings"
)

func TestNew_RoundTripSeal(t *testing.T) {
	t.Parallel()
	ca := validCA()
	server := validServer("router.example")
	got, err := systemsettings.New(ca, server, "router.example")
	if err != nil {
		t.Fatal(err)
	}
	if got.RouterAddress != "router.example" || got.Server.DNS != "router.example" {
		t.Fatalf("got=%+v", got)
	}
	wantAgent := systemsettings.DefaultAgentCertConfig()
	if got.AgentCertConfig != wantAgent {
		t.Fatalf("agentCert=%+v want=%+v", got.AgentCertConfig, wantAgent)
	}
	wantGCS := systemsettings.DefaultGCSConnectorCertConfig()
	if got.GCSConnectorCertConfig != wantGCS {
		t.Fatalf("gcsCert=%+v want=%+v", got.GCSConnectorCertConfig, wantGCS)
	}
	raw, err := got.CA.SealJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "PRIVATE KEY") {
		t.Fatalf("seal missing key material: %s", raw)
	}
	restored, err := systemsettings.CAConfigFromSealJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ca.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if restored.Certificate != want.Certificate || restored.PrivateKey != want.PrivateKey || restored.Fingerprint != want.Fingerprint {
		t.Fatalf("restored=%+v want=%+v", restored, want)
	}
	if !restored.NotBefore.Equal(want.NotBefore) || !restored.NotAfter.Equal(want.NotAfter) {
		t.Fatalf("times restored=%v/%v want=%v/%v", restored.NotBefore, restored.NotAfter, want.NotBefore, want.NotAfter)
	}

	serverRaw, err := got.Server.SealJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(serverRaw), `"dns":"router.example"`) {
		t.Fatalf("server seal=%s", serverRaw)
	}
	restoredServer, err := systemsettings.ServerConfigFromSealJSON(serverRaw)
	if err != nil {
		t.Fatal(err)
	}
	if restoredServer.DNS != "router.example" || restoredServer.Fingerprint != got.Server.Fingerprint {
		t.Fatalf("restoredServer=%+v", restoredServer)
	}
}

func TestNew_RejectsEmptyRouter(t *testing.T) {
	t.Parallel()
	if _, err := systemsettings.New(validCA(), validServer("x"), "  "); err != domain.ErrInvalidSystemSettingsRouterAddress {
		t.Fatalf("got %v", err)
	}
}

func TestNew_RejectsDNSMismatch(t *testing.T) {
	t.Parallel()
	if _, err := systemsettings.New(validCA(), validServer("a.example"), "b.example"); err != domain.ErrInvalidSystemSettingsServer {
		t.Fatalf("got %v", err)
	}
}

func TestCAConfig_RejectsBadFingerprint(t *testing.T) {
	t.Parallel()
	ca := validCA()
	ca.Fingerprint = "not-hex"
	if _, err := ca.Normalize(); err != domain.ErrInvalidSystemSettingsCA {
		t.Fatalf("got %v", err)
	}
}

func TestAgentCertConfig_RejectsEmptyPath(t *testing.T) {
	t.Parallel()
	cfg := systemsettings.DefaultAgentCertConfig()
	cfg.KeyFile = "  "
	if _, err := cfg.Normalize(domain.ErrInvalidSystemSettingsAgentCertConfig); err != domain.ErrInvalidSystemSettingsAgentCertConfig {
		t.Fatalf("got %v", err)
	}
}

func TestGCSConnectorCertConfig_RejectsEmptyPath(t *testing.T) {
	t.Parallel()
	cfg := systemsettings.DefaultGCSConnectorCertConfig()
	cfg.CAFile = ""
	if _, err := cfg.Normalize(domain.ErrInvalidSystemSettingsGCSConnectorCertConfig); err != domain.ErrInvalidSystemSettingsGCSConnectorCertConfig {
		t.Fatalf("got %v", err)
	}
}

func validCA() systemsettings.CAConfig {
	now := time.Now().UTC()
	return systemsettings.CAConfig{
		Certificate: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n",
		PrivateKey:  "-----BEGIN PRIVATE KEY-----\nMIGH\n-----END PRIVATE KEY-----\n",
		Fingerprint: strings.Repeat("ab", 32),
		NotBefore:   now.Add(-time.Minute),
		NotAfter:    now.AddDate(1, 0, 0),
	}
}

func validServer(dns string) systemsettings.ServerConfig {
	now := time.Now().UTC()
	return systemsettings.ServerConfig{
		Certificate: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n",
		PrivateKey:  "-----BEGIN PRIVATE KEY-----\nMIGH\n-----END PRIVATE KEY-----\n",
		Fingerprint: strings.Repeat("cd", 32),
		NotBefore:   now.Add(-time.Minute),
		NotAfter:    now.AddDate(1, 0, 0),
		DNS:         dns,
	}
}
