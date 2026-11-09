package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	apppolicy "mavlink-device-management-service/internal/application/policy"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/connection"
	"mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/domain/policy"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestPolicyPublish_SetsPublishedBy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	pubs := &memPolicy{}
	h := NewPolicy(apppolicy.NewService(
		&memPolicyDMLinks{},
		&memPolicyGCSControllers{},
		&memPolicyConnections{},
		pubs,
		&memPolicyCounters{},
		nil,
		memTx{},
		config.OutboxConfig{},
	), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.POST("/publish", h.Publish)
	req := httptest.NewRequest(http.MethodPost, "/publish", nil)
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

type memPolicyCounters struct{}

func (memPolicyCounters) Next(context.Context, string) (int64, error) { return 1, nil }

type memPolicy struct {
	last policy.Publication
}

func (m *memPolicy) Create(_ context.Context, p policy.Publication) error {
	m.last = p
	return nil
}
func (m *memPolicy) Get(context.Context, uuid.UUID) (policy.Publication, error) {
	return policy.Publication{}, nil
}
func (m *memPolicy) List(context.Context, policy.ListFilter) ([]policy.Publication, int, error) {
	return nil, 0, nil
}
func (m *memPolicy) MarkStatus(context.Context, uuid.UUID, string) error { return nil }

type memPolicyDMLinks struct{}

func (memPolicyDMLinks) Create(context.Context, dmlink.Link, []byte, string) error { return nil }
func (memPolicyDMLinks) Update(context.Context, dmlink.Link) error                 { return nil }
func (memPolicyDMLinks) Get(context.Context, uuid.UUID) (dmlink.Link, error) {
	return dmlink.Link{}, nil
}
func (memPolicyDMLinks) GetMaterial(context.Context, uuid.UUID) (dmlink.Link, []byte, string, error) {
	return dmlink.Link{}, nil, "", nil
}
func (memPolicyDMLinks) List(context.Context, dmlink.ListFilter) ([]dmlink.Link, int, error) {
	return nil, 0, nil
}
func (memPolicyDMLinks) ListAll(context.Context) ([]dmlink.Link, error) { return nil, nil }

type memPolicyGCSControllers struct{}

func (memPolicyGCSControllers) Create(context.Context, gcscontroller.Controller, []byte, string) error {
	return nil
}
func (memPolicyGCSControllers) Update(context.Context, gcscontroller.Controller) error {
	return nil
}
func (memPolicyGCSControllers) Get(context.Context, uuid.UUID) (gcscontroller.Controller, error) {
	return gcscontroller.Controller{}, nil
}
func (memPolicyGCSControllers) GetMaterial(context.Context, uuid.UUID) (gcscontroller.Controller, []byte, string, error) {
	return gcscontroller.Controller{}, nil, "", nil
}
func (memPolicyGCSControllers) List(context.Context, gcscontroller.ListFilter) ([]gcscontroller.Controller, int, error) {
	return nil, 0, nil
}
func (memPolicyGCSControllers) ListAll(context.Context) ([]gcscontroller.Controller, error) {
	return nil, nil
}

type memPolicyConnections struct{}

func (memPolicyConnections) Create(context.Context, connection.Connection) error { return nil }
func (memPolicyConnections) Update(context.Context, connection.Connection) error { return nil }
func (memPolicyConnections) Get(context.Context, uuid.UUID) (connection.Connection, error) {
	return connection.Connection{}, nil
}
func (memPolicyConnections) List(context.Context, connection.ListFilter) ([]connection.ListItem, int, error) {
	return nil, 0, nil
}
func (memPolicyConnections) ListAll(context.Context) ([]connection.Connection, error) {
	return nil, nil
}
