package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	appsystemsettings "mavlink-device-management-service/internal/application/systemsettings"
	"mavlink-device-management-service/internal/domain"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestSystemSettingsGet_ReturnsPublicFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)
	h := NewSystemSettings(appsystemsettings.NewService(&memSystemSettings{
		view: domsettings.PublicView{
			RouterAddress: "127.0.0.1:5760",
			CreatedAt:     now,
			UpdatedAt:     now,
		},
	}), response.New())
	r := gin.New()
	r.GET("/system-settings", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/system-settings", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["router_address"] != "127.0.0.1:5760" {
		t.Fatalf("body=%v", body)
	}
	if body["created_at"] != "2026-10-31T12:00:00Z" || body["updated_at"] != "2026-10-31T12:00:00Z" {
		t.Fatalf("body=%v", body)
	}
	if _, ok := body["ca_config"]; ok {
		t.Fatalf("ca leaked: %v", body)
	}
	if _, ok := body["certificate"]; ok {
		t.Fatalf("certificate leaked: %v", body)
	}
}

func TestSystemSettingsGet_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewSystemSettings(appsystemsettings.NewService(&memSystemSettings{
		err: domain.ErrSystemSettingsNotFound,
	}), response.New())
	r := gin.New()
	r.GET("/system-settings", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/system-settings", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

type memSystemSettings struct {
	view domsettings.PublicView
	err  error
}

func (m *memSystemSettings) Get(context.Context) (domsettings.PublicView, error) {
	if m.err != nil {
		return domsettings.PublicView{}, m.err
	}
	return m.view, nil
}
