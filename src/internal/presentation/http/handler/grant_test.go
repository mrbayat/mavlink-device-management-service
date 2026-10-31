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

	appgrant "mavlink-device-management-service/internal/application/grant"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestGrantsCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	deviceID := uuid.MustParse("0193b000-0000-7000-8000-000000000001")
	gcsID := uuid.MustParse("0193b000-0000-7000-8000-000000000002")
	idents := &memIdentities{byID: map[uuid.UUID]identity.Identity{
		deviceID: {ID: deviceID, Role: identity.RoleDevice, DisplayName: "dev"},
		gcsID:    {ID: gcsID, Role: identity.RoleGCS, DisplayName: "gcs"},
	}}
	grants := &memGrants{byID: map[uuid.UUID]grant.Grant{}}
	h := NewGrants(appgrant.NewService(idents, grants, memTx{}, nil, config.OutboxConfig{}), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.POST("/grants", h.Create)
	body := `{"device_id":"` + deviceID.String() + `","gcs_id":"` + gcsID.String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/grants", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{UserID: actor}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["created_by"] != actor.String() || got["updated_by"] != actor.String() {
		t.Fatalf("body=%v", got)
	}
	if got["created_by"] == identity.SystemActorID.String() {
		t.Fatal("created_by must not be SystemActorID")
	}
}

type memGrants struct {
	byID map[uuid.UUID]grant.Grant
}

func (m *memGrants) Create(_ context.Context, g grant.Grant) error {
	m.byID[g.ID] = g
	return nil
}
func (m *memGrants) Update(_ context.Context, g grant.Grant) error {
	m.byID[g.ID] = g
	return nil
}
func (m *memGrants) Get(_ context.Context, id uuid.UUID) (grant.Grant, error) {
	got, ok := m.byID[id]
	if !ok {
		return grant.Grant{}, domain.ErrGrantNotFound
	}
	return got, nil
}
func (m *memGrants) List(context.Context, grant.ListFilter) ([]grant.Grant, error) {
	return nil, nil
}
func (m *memGrants) ListAll(context.Context) ([]grant.Grant, error) { return nil, nil }
func (m *memGrants) ExistsByIdentity(_ context.Context, identityID uuid.UUID) (bool, error) {
	for _, g := range m.byID {
		if g.DeviceID == identityID || g.GCSID == identityID {
			return true, nil
		}
	}
	return false, nil
}
