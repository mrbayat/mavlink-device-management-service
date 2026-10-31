package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appsystemsettings "mavlink-device-management-service/internal/application/systemsettings"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// SystemSettings serves the system settings HTTP routes.
type SystemSettings struct {
	app  *appsystemsettings.Service
	resp response.Responder
}

// NewSystemSettings wires the use case supplied by composition.
func NewSystemSettings(app *appsystemsettings.Service, resp response.Responder) *SystemSettings {
	return &SystemSettings{app: app, resp: resp}
}

// Get handles GET /api/management/v1/system-settings.
func (h *SystemSettings) Get(c *gin.Context) {
	got, err := h.app.Get(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromSystemSettings(got))
}

// GetMaterial handles GET /api/management/v1/system-settings/material.
func (h *SystemSettings) GetMaterial(c *gin.Context) {
	got, err := h.app.GetMaterial(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromSystemSettingsMaterial(got))
}

func (h *SystemSettings) fail(c *gin.Context, err error) {
	status := errmap.Status(err)
	if status >= http.StatusInternalServerError {
		slog.Error("http",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", status,
			"request_id", logging.RequestID(c.Request.Context()),
		)
	}
	h.resp.Empty(c, status)
}
