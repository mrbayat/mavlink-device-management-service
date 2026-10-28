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

	apppolicy "mavlink-device-management-service/internal/application/policy"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/policy"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestPolicyPublish_SetsPublishedBy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	pubs := &memPolicy{}
	h := NewPolicy(apppolicy.NewService(&memIdentities{byID: map[uuid.UUID]identity.Identity{}}, &memGrants{byID: map[uuid.UUID]grant.Grant{}}, pubs, nil, memTx{}, config.OutboxConfig{}), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.POST("/publish", h.Publish)
	req := httptest.NewRequest(http.MethodPost, "/publish", strings.NewReader(`{"description":"first publish"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{UserID: actor}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if pubs.last.PublishedBy == nil || *pubs.last.PublishedBy != actor {
		t.Fatalf("published_by=%v", pubs.last.PublishedBy)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["id"] == nil {
		t.Fatalf("body=%v", body)
	}
}

type memPolicy struct {
	last policy.Publication
}

func (m *memPolicy) NextRevision(context.Context) (int64, error) { return 1, nil }
func (m *memPolicy) Create(_ context.Context, p policy.Publication) error {
	m.last = p
	return nil
}
func (m *memPolicy) Get(context.Context, uuid.UUID) (policy.Publication, error) {
	return policy.Publication{}, nil
}
func (m *memPolicy) List(context.Context, policy.ListFilter) ([]policy.Publication, error) {
	return nil, nil
}
func (m *memPolicy) MarkStatus(context.Context, uuid.UUID, string) error { return nil }
