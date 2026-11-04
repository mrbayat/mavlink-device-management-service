package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	appsystemsettings "mavlink-device-management-service/internal/application/systemsettings"
	"mavlink-device-management-service/internal/domain"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const handlerSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

func TestSystemSettingsGet_ReturnsPublicFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)
	cipher := mustHandlerSettingsCipher(t)
	h := NewSystemSettings(
		appsystemsettings.NewService(&memSystemSettings{rec: mustSealedRecord(t, cipher, now)}, cipher),
		response.New(),
	)
	r := gin.New()
	r.GET("/system-settings", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/system-settings", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["router_address"] != "mavlink.router.local" {
		t.Fatalf("body=%v", body)
	}
	ca, _ := body["ca_config"].(map[string]any)
	server, _ := body["server_config"].(map[string]any)
	agent, _ := body["agent_cert_config"].(map[string]any)
	if ca["fingerprint"] == nil || ca["not_before"] == nil || ca["not_after"] == nil {
		t.Fatalf("ca=%v", ca)
	}
	if server["dns"] != "mavlink.router.local" || server["fingerprint"] == nil {
		t.Fatalf("server=%v", server)
	}
	if agent["ca_file"] != domsettings.DefaultAgentCAFile ||
		agent["cert_file"] != domsettings.DefaultAgentCertFile ||
		agent["key_file"] != domsettings.DefaultAgentKeyFile {
		t.Fatalf("agent=%v", agent)
	}
	gcs, _ := body["gcs_connector_cert_config"].(map[string]any)
	if gcs["ca_file"] != domsettings.DefaultGCSConnectorCAFile ||
		gcs["cert_file"] != domsettings.DefaultGCSConnectorCertFile ||
		gcs["key_file"] != domsettings.DefaultGCSConnectorKeyFile {
		t.Fatalf("gcs=%v", gcs)
	}
	if _, ok := ca["certificate"]; ok {
		t.Fatalf("certificate leaked: %v", body)
	}
	if _, ok := server["private_key"]; ok {
		t.Fatalf("private_key leaked: %v", body)
	}
}

func TestSystemSettingsGet_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewSystemSettings(appsystemsettings.NewService(&memSystemSettings{
		err: domain.ErrSystemSettingsNotFound,
	}, mustHandlerSettingsCipher(t)), response.New())
	r := gin.New()
	r.GET("/system-settings", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/system-settings", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSystemSettingsGetMaterial_ReturnsPEM(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)
	cipher := mustHandlerSettingsCipher(t)
	h := NewSystemSettings(
		appsystemsettings.NewService(&memSystemSettings{rec: mustSealedRecord(t, cipher, now)}, cipher),
		response.New(),
	)
	r := gin.New()
	r.GET("/system-settings/material", h.GetMaterial)
	req := httptest.NewRequest(http.MethodGet, "/system-settings/material", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	ca, _ := body["ca_config"].(map[string]any)
	server, _ := body["server_config"].(map[string]any)
	if ca["certificate"] == nil || ca["private_key"] == nil {
		t.Fatalf("ca=%v", ca)
	}
	if server["certificate"] == nil || server["private_key"] == nil || server["dns"] != "mavlink.router.local" {
		t.Fatalf("server=%v", server)
	}
	agent, _ := body["agent_cert_config"].(map[string]any)
	if agent["ca_file"] != domsettings.DefaultAgentCAFile {
		t.Fatalf("agent=%v", agent)
	}
	gcs, _ := body["gcs_connector_cert_config"].(map[string]any)
	if gcs["ca_file"] != domsettings.DefaultGCSConnectorCAFile {
		t.Fatalf("gcs=%v", gcs)
	}
}

func mustHandlerSettingsCipher(t *testing.T) *appcrypto.SettingsCipher {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(handlerSettingsKey, "v1")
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

type memSystemSettings struct {
	rec domsettings.Record
	err error
}

func (m *memSystemSettings) Get(context.Context) (domsettings.Record, error) {
	if m.err != nil {
		return domsettings.Record{}, m.err
	}
	return m.rec, nil
}
