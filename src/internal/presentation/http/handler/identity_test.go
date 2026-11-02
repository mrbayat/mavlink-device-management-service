package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	appidentity "mavlink-device-management-service/internal/application/identity"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/identitycertificate"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const validFP = "311167ae99fb06e79c06ebd255811de17a698bad60993e2dacbfe1cfb7ac5b40"

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestIdentitiesCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newIdentitiesHandler(t)
	r := gin.New()
	r.POST("/identities", h.Create)
	w := postJSON(r, "/identities", `{"role":"DEVICE","display_name":"device-a"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["created_by"] != testActor.String() || body["updated_by"] != testActor.String() {
		t.Fatalf("body=%v", body)
	}
	if body["created_by"] == identity.SystemActorID.String() {
		t.Fatal("created_by must not be SystemActorID")
	}
	if fp, _ := body["fingerprint"].(string); fp == "" {
		t.Fatalf("fingerprint=%v", body["fingerprint"])
	}
}

func TestIdentitiesCreate_RejectsFingerprintField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newIdentitiesHandler(t)
	r := gin.New()
	r.POST("/identities", h.Create)
	w := postJSON(r, "/identities", `{"role":"DEVICE","fingerprint":"`+validFP+`","display_name":"device-a"}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestIdentitiesSetFingerprint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newIdentitiesHandler(t)
	r := gin.New()
	r.POST("/identities", h.Create)
	r.POST("/identities/:id/fingerprint", h.SetFingerprint)
	w := postJSON(r, "/identities", `{"role":"DEVICE","display_name":"device-a"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	w = postJSON(r, "/identities/"+created["id"].(string)+"/fingerprint", `{"fingerprint":"`+validFP+`"}`, testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["fingerprint"] != validFP {
		t.Fatalf("body=%v", body)
	}
}

func TestIdentitiesDelete_NoContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newIdentitiesHandler(t)
	r := gin.New()
	r.POST("/identities", h.Create)
	r.DELETE("/identities/:id", h.Delete)
	w := postJSON(r, "/identities", `{"role":"DEVICE","display_name":"device-a"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	w = deleteJSON(r, "/identities/"+created["id"].(string), testActor)
	if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestIdentitiesDelete_ConflictWhenGrantsExist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, grants := newIdentitiesHandler(t)
	r := gin.New()
	r.POST("/identities", h.Create)
	r.DELETE("/identities/:id", h.Delete)
	w := postJSON(r, "/identities", `{"role":"DEVICE","display_name":"device-a"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	id := uuid.MustParse(created["id"].(string))
	grants.byIdentity[id] = true
	w = deleteJSON(r, "/identities/"+id.String(), testActor)
	if w.Code != http.StatusConflict || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

const handlerIdentitySettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

func newIdentitiesHandler(t *testing.T) (*Identities, *memIdentityGrants) {
	t.Helper()
	grants := &memIdentityGrants{byIdentity: map[uuid.UUID]bool{}}
	return NewIdentities(
		appidentity.NewService(
			&memIdentities{byID: map[uuid.UUID]identity.Identity{}},
			grants,
			memHandlerIdentityCerts{},
			mustHandlerCASource(t),
			appcert.NewIssuer(),
			mustHandlerCipher(t),
			memTx{},
		),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	), grants
}

func mustHandlerCipher(t *testing.T) *appcrypto.SettingsCipher {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(handlerIdentitySettingsKey, "v1")
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

func mustHandlerCASource(t *testing.T) *memHandlerCASource {
	t.Helper()
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return &memHandlerCASource{settings: domsettings.Settings{
		CA: domsettings.CAConfig{
			Certificate: issued.Certificate,
			PrivateKey:  issued.PrivateKey,
			Fingerprint: issued.Fingerprint,
			NotBefore:   issued.NotBefore,
			NotAfter:    issued.NotAfter,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}}
}

type memHandlerCASource struct {
	settings domsettings.Settings
}

func (m *memHandlerCASource) GetMaterial(context.Context) (domsettings.Settings, error) {
	return m.settings, nil
}

type memHandlerIdentityCerts struct{}

func (memHandlerIdentityCerts) Create(context.Context, identitycertificate.Certificate, []byte, string) error {
	return nil
}

func postJSON(r http.Handler, path, body string, actor uuid.UUID) *httptest.ResponseRecorder {
	return jsonRequest(r, http.MethodPost, path, body, actor)
}

func putJSON(r http.Handler, path, body string, actor uuid.UUID) *httptest.ResponseRecorder {
	return jsonRequest(r, http.MethodPut, path, body, actor)
}

func jsonRequest(r http.Handler, method, path, body string, actor uuid.UUID) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{UserID: actor, Role: "ADMIN"}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func deleteJSON(r http.Handler, path string, actor uuid.UUID) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{UserID: actor, Role: "ADMIN"}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

type memIdentities struct {
	byID map[uuid.UUID]identity.Identity
}

func (m *memIdentities) Create(_ context.Context, id identity.Identity) error {
	m.byID[id.ID] = id
	return nil
}
func (m *memIdentities) Update(_ context.Context, id identity.Identity) error {
	m.byID[id.ID] = id
	return nil
}
func (m *memIdentities) Get(_ context.Context, id uuid.UUID) (identity.Identity, error) {
	got, ok := m.byID[id]
	if !ok {
		return identity.Identity{}, domain.ErrIdentityNotFound
	}
	return got, nil
}
func (m *memIdentities) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.byID[id]; !ok {
		return domain.ErrIdentityNotFound
	}
	delete(m.byID, id)
	return nil
}
func (m *memIdentities) List(context.Context, identity.ListFilter) ([]identity.Identity, error) {
	return nil, nil
}
func (m *memIdentities) ListAll(context.Context) ([]identity.Identity, error) { return nil, nil }

type memIdentityGrants struct {
	byIdentity map[uuid.UUID]bool
}

func (m *memIdentityGrants) Create(context.Context, grant.Grant) error { return nil }
func (m *memIdentityGrants) Update(context.Context, grant.Grant) error { return nil }
func (m *memIdentityGrants) Get(context.Context, uuid.UUID) (grant.Grant, error) {
	return grant.Grant{}, domain.ErrGrantNotFound
}
func (m *memIdentityGrants) List(context.Context, grant.ListFilter) ([]grant.Grant, error) {
	return nil, nil
}
func (m *memIdentityGrants) ListAll(context.Context) ([]grant.Grant, error) { return nil, nil }
func (m *memIdentityGrants) ExistsByIdentity(_ context.Context, identityID uuid.UUID) (bool, error) {
	return m.byIdentity[identityID], nil
}

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
