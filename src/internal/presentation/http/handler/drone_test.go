package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	appdrone "mavlink-device-management-service/internal/application/drone"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	"mavlink-device-management-service/internal/domain/dronetype"
	"mavlink-device-management-service/internal/presentation/http/dto"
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

func newDronesHandler() *Drones {
	return NewDrones(
		appdrone.NewService(
			&memDronesRepo{},
			&memDroneTypeExists{names: map[string]bool{dronetype.NameVTOL: true, dronetype.NameFixedWing: true, dronetype.NameMultirotor: true}},
		),
		response.New(),
	)
}

type memDronesRepo struct{}

func (memDronesRepo) Create(context.Context, domdrone.Drone) error { return nil }

type memDroneTypeExists struct {
	names map[string]bool
}

func (m *memDroneTypeExists) List(context.Context) ([]dronetype.DroneType, error) {
	return nil, nil
}

func (m *memDroneTypeExists) Exists(_ context.Context, name string) (bool, error) {
	return m.names[name], nil
}
