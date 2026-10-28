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
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const validFP = "311167ae99fb06e79c06ebd255811de17a698bad60993e2dacbfe1cfb7ac5b40"

func TestIdentitiesCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memIdentities{byID: map[uuid.UUID]identity.Identity{}}
	h := NewIdentities(appidentity.NewService(repo, memTx{}, nil, config.OutboxConfig{}), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.POST("/identities", h.Create)
	req := httptest.NewRequest(http.MethodPost, "/identities", strings.NewReader(`{"role":"DEVICE","fingerprint":"`+validFP+`","display_name":"device-a"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{
		UserID: actor,
		Role:   "ADMIN",
	}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["created_by"] != actor.String() || body["updated_by"] != actor.String() {
		t.Fatalf("body=%v", body)
	}
	if body["created_by"] == identity.SystemActorID.String() {
		t.Fatal("created_by must not be SystemActorID")
	}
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
	return m.byID[id], nil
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
