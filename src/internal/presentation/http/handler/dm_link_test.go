package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	appcert "mavlink-device-management-service/internal/application/cert"
	appdmlink "mavlink-device-management-service/internal/application/dmlink"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const dmLinkTestSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

func TestDMLinksCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	w := postJSON(r, "/dm-links", `{"display_name":"link-1","description":"note"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body dto.DMLinkResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.DisplayName != "link-1" || body.Description != "note" {
		t.Fatalf("body=%+v", body)
	}
	if body.IdentifierID != domdmlink.MinIdentifierID || body.Status != string(domdmlink.StatusActive) {
		t.Fatalf("body=%+v", body)
	}
	if body.Fingerprint == "" || body.CreatedBy != testActor.String() {
		t.Fatalf("body=%+v", body)
	}
	raw := w.Body.String()
	for _, banned := range []string{`"certificate"`, `"private_key"`, `"material_enc"`, `"enc_key_id"`} {
		if strings.Contains(raw, banned) {
			t.Fatalf("must not include %s: %s", banned, raw)
		}
	}
}

func TestDMLinksCreate_RejectsUnknownField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	w := postJSON(r, "/dm-links", `{"display_name":"link-1","identifier_id":1000}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func newDMLinksHandler(t *testing.T) *DMLinks {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(dmLinkTestSettingsKey, "v1")
	if err != nil {
		t.Fatal(err)
	}
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return NewDMLinks(appdmlink.NewService(
		&memDMLinksRepo{},
		&memIdentifierCounters{next: domdmlink.MinIdentifierID},
		&memDMLinkCASource{settings: domsettings.Settings{
			CA: domsettings.CAConfig{
				Certificate: issued.Certificate,
				PrivateKey:  issued.PrivateKey,
				Fingerprint: issued.Fingerprint,
				NotBefore:   issued.NotBefore,
				NotAfter:    issued.NotAfter,
			},
			CreatedAt: now,
			UpdatedAt: now,
		}},
		appcert.NewIssuer(),
		cipher,
		memDMLinkTx{},
	), response.New())
}

type memDMLinksRepo struct{}

func (memDMLinksRepo) Create(context.Context, domdmlink.Link, []byte, string) error { return nil }

type memIdentifierCounters struct {
	next int64
}

func (m *memIdentifierCounters) Next(context.Context, string) (int64, error) {
	return m.next, nil
}

type memDMLinkCASource struct {
	settings domsettings.Settings
}

func (m *memDMLinkCASource) GetMaterial(context.Context) (domsettings.Settings, error) {
	return m.settings, nil
}

type memDMLinkTx struct{}

func (memDMLinkTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memDMLinkTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
