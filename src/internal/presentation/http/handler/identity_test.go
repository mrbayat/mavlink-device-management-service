package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appidentity "mavlink-device-management-service/internal/application/identity"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const validFP = "311167ae99fb06e79c06ebd255811de17a698bad60993e2dacbfe1cfb7ac5b40"

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestIdentitiesCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/identities", newIdentitiesHandler().Create)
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
	if body["fingerprint"] != nil {
		t.Fatalf("fingerprint=%v", body["fingerprint"])
	}
}

func TestIdentitiesCreate_RejectsFingerprintField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/identities", newIdentitiesHandler().Create)
	w := postJSON(r, "/identities", `{"role":"DEVICE","fingerprint":"`+validFP+`","display_name":"device-a"}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestIdentitiesSetFingerprint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newIdentitiesHandler()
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

func newIdentitiesHandler() *Identities {
	return NewIdentities(
		appidentity.NewService(&memIdentities{byID: map[uuid.UUID]identity.Identity{}}, memTx{}, nil, config.OutboxConfig{}),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
}

func postJSON(r http.Handler, path, body string, actor uuid.UUID) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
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
func (m *memIdentities) List(context.Context, identity.ListFilter) ([]identity.Identity, error) {
	return nil, nil
}
func (m *memIdentities) ListAll(context.Context) ([]identity.Identity, error) { return nil, nil }

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
