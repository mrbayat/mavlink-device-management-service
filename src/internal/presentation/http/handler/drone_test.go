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

	appdrone "mavlink-device-management-service/internal/application/drone"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	"mavlink-device-management-service/internal/domain/dronetype"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestDronesCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	w := postJSON(r, "/drones", `{"display_name":"alpha-1","type":"VTOL","description":"note"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body dto.DroneResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.DisplayName != "alpha-1" || body.Type != dronetype.NameVTOL || body.Status != string(domdrone.StatusActive) {
		t.Fatalf("body=%+v", body)
	}
	if body.CreatedBy != testActor.String() || body.UpdatedBy != testActor.String() {
		t.Fatalf("actors=%+v", body)
	}
}

func TestDronesCreate_RejectsUnknownField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	w := postJSON(r, "/drones", `{"display_name":"alpha-1","type":"VTOL","status":"ACTIVE"}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesCreate_RejectsLongDisplayName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	body := `{"display_name":"` + strings.Repeat("n", 51) + `","type":"VTOL"}`
	w := postJSON(r, "/drones", body, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesList_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &memDronesRepo{rows: []domdrone.Drone{{
		DisplayName: "alpha-1",
		Type:        dronetype.NameVTOL,
		Status:      domdrone.StatusActive,
		CreatedBy:   testActor,
		UpdatedBy:   testActor,
	}}}
	h := NewDrones(
		appdrone.NewService(repo, &memDroneTypeExists{names: map[string]bool{dronetype.NameVTOL: true}}),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/drones?type=VTOL&status=ACTIVE&display_name=alpha&limit=10&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: testActor,
	}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.DroneListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Limit != 10 || got.Page != 1 || got.Count != 1 || len(got.Items) != 1 || got.Items[0].DisplayName != "alpha-1" {
		t.Fatalf("list=%+v", got)
	}
}

func TestDronesList_RejectsBadPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	req := httptest.NewRequest(http.MethodGet, "/drones?page=0", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestDronesGet_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	r.GET("/drones/:id", h.Get)
	id := mustCreateDroneID(t, r)
	req := httptest.NewRequest(http.MethodGet, "/drones/"+id, nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.DroneResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.DisplayName != "alpha-1" || got.Type != dronetype.NameVTOL {
		t.Fatalf("got=%+v", got)
	}
}

func TestDronesGet_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.GET("/drones/:id", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/drones/01900000-0000-7000-8000-0000000000ff", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestDronesDeactivateActivate_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	r.POST("/drones/:id/deactivate", h.Deactivate)
	r.POST("/drones/:id/activate", h.Activate)
	id := mustCreateDroneID(t, r)

	w := postJSON(r, "/drones/"+id+"/deactivate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("deactivate status=%d body=%s", w.Code, w.Body.String())
	}
	var inactive dto.DroneResponse
	if err := json.Unmarshal(w.Body.Bytes(), &inactive); err != nil {
		t.Fatal(err)
	}
	if inactive.Status != string(domdrone.StatusInactive) || inactive.DeactivatedAt == nil || inactive.DeactivatedBy == nil {
		t.Fatalf("inactive=%+v", inactive)
	}

	w = postJSON(r, "/drones/"+id+"/activate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("activate status=%d body=%s", w.Code, w.Body.String())
	}
	var active dto.DroneResponse
	if err := json.Unmarshal(w.Body.Bytes(), &active); err != nil {
		t.Fatal(err)
	}
	if active.Status != string(domdrone.StatusActive) || active.DeactivatedAt != nil || active.DeactivatedBy != nil {
		t.Fatalf("active=%+v", active)
	}
}

func TestDronesActivate_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	r.POST("/drones/:id/activate", h.Activate)
	w := postJSON(r, "/drones/"+mustCreateDroneID(t, r)+"/activate", "", testActor)
	if w.Code != http.StatusConflict || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesDelete_NoContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	r.DELETE("/drones/:id", h.Delete)
	id := mustCreateDroneID(t, r)
	w := deleteJSON(r, "/drones/"+id, testActor)
	if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
	w = deleteJSON(r, "/drones/"+id, testActor)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("second delete status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesUpdate_OK(t *testing.T) {
	r := newDroneUpdateRouter()
	id := mustCreateDroneID(t, r)
	w := putJSON(r, "/drones/"+id, `{"display_name":"beta-2","type":"FIXED_WING","description":"note"}`, testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got dto.DroneResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "beta-2" || got.Type != dronetype.NameFixedWing || got.Description != "note" {
		t.Fatalf("got=%+v", got)
	}
	if got.Status != string(domdrone.StatusActive) {
		t.Fatalf("status=%s", got.Status)
	}
}

func TestDronesUpdate_RejectsUnknownField(t *testing.T) {
	r := newDroneUpdateRouter()
	w := putJSON(r, "/drones/"+mustCreateDroneID(t, r), `{"display_name":"beta-2","type":"VTOL","status":"ACTIVE"}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesUpdate_RejectsLongDisplayName(t *testing.T) {
	r := newDroneUpdateRouter()
	body := `{"display_name":"` + strings.Repeat("n", 51) + `","type":"VTOL"}`
	w := putJSON(r, "/drones/"+mustCreateDroneID(t, r), body, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func newDroneUpdateRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := newDronesHandler()
	r := gin.New()
	r.POST("/drones", h.Create)
	r.PUT("/drones/:id", h.Update)
	return r
}

func mustCreateDroneID(t *testing.T, r http.Handler) string {
	t.Helper()
	created := postJSON(r, "/drones", `{"display_name":"alpha-1","type":"VTOL"}`, testActor)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	var body dto.DroneResponse
	if err := json.Unmarshal(created.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.ID
}

func newDronesHandler() *Drones {
	return NewDrones(
		appdrone.NewService(
			&memDronesRepo{},
			&memDroneTypeExists{names: map[string]bool{dronetype.NameVTOL: true, dronetype.NameFixedWing: true, dronetype.NameMultirotor: true}},
		),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
}

type memDronesRepo struct {
	rows []domdrone.Drone
}

func (m *memDronesRepo) Create(_ context.Context, d domdrone.Drone) error {
	m.rows = append(m.rows, d)
	return nil
}

func (m *memDronesRepo) Update(_ context.Context, d domdrone.Drone) error {
	for i, row := range m.rows {
		if row.ID == d.ID && row.DeletedAt == nil {
			m.rows[i] = d
			return nil
		}
	}
	return domain.ErrDroneNotFound
}

func (m *memDronesRepo) Get(_ context.Context, id uuid.UUID) (domdrone.Drone, error) {
	for _, row := range m.rows {
		if row.ID == id && row.DeletedAt == nil {
			return row, nil
		}
	}
	return domdrone.Drone{}, domain.ErrDroneNotFound
}

func (m *memDronesRepo) List(_ context.Context, filter domdrone.ListFilter) ([]domdrone.Drone, int, error) {
	var out []domdrone.Drone
	for _, row := range m.rows {
		if row.DeletedAt != nil {
			continue
		}
		if filter.Type != "" && row.Type != filter.Type {
			continue
		}
		if filter.Status != "" && row.Status != filter.Status {
			continue
		}
		if filter.DisplayName != "" && !strings.Contains(row.DisplayName, filter.DisplayName) {
			continue
		}
		out = append(out, row)
	}
	return out, len(out), nil
}

type memDroneTypeExists struct {
	names map[string]bool
}

func (m *memDroneTypeExists) List(context.Context) ([]dronetype.DroneType, error) {
	return nil, nil
}

func (m *memDroneTypeExists) Exists(_ context.Context, name string) (bool, error) {
	return m.names[name], nil
}
