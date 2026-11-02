package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	appdronetype "mavlink-device-management-service/internal/application/dronetype"
	"mavlink-device-management-service/internal/domain/dronetype"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestDroneTypesList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	h := NewDroneTypes(appdronetype.NewService(&memDroneTypes{rows: []dronetype.DroneType{
		{Name: dronetype.NameVTOL, CreatedAt: now, UpdatedAt: now},
		{Name: dronetype.NameFixedWing, CreatedAt: now, UpdatedAt: now},
		{Name: dronetype.NameMultirotor, CreatedAt: now, UpdatedAt: now},
	}}), response.New())
	r := gin.New()
	r.GET("/drone-types", h.List)

	req := httptest.NewRequest(http.MethodGet, "/drone-types", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	var body dto.DroneTypeListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 3 {
		t.Fatalf("items=%v", body.Items)
	}
	if body.Items[0].Name != dronetype.NameVTOL {
		t.Fatalf("first=%+v", body.Items[0])
	}
}

type memDroneTypes struct {
	rows []dronetype.DroneType
}

func (m *memDroneTypes) List(context.Context) ([]dronetype.DroneType, error) {
	out := make([]dronetype.DroneType, len(m.rows))
	copy(out, m.rows)
	return out, nil
}

func (m *memDroneTypes) Exists(_ context.Context, name string) (bool, error) {
	for _, row := range m.rows {
		if row.Name == name {
			return true, nil
		}
	}
	return false, nil
}
