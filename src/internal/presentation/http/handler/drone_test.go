package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	appdrone "mavlink-device-management-service/internal/application/drone"
	"mavlink-device-management-service/internal/config"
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
	if got.Limit != 10 || got.Page != 1 || len(got.Items) != 1 || got.Items[0].DisplayName != "alpha-1" {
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

func (m *memDronesRepo) List(_ context.Context, filter domdrone.ListFilter) ([]domdrone.Drone, error) {
	var out []domdrone.Drone
	for _, row := range m.rows {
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
	return out, nil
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
