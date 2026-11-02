package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appdronetype "mavlink-device-management-service/internal/application/dronetype"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// DroneTypes serves the drone type catalog HTTP routes.
type DroneTypes struct {
	app  *appdronetype.Service
	resp response.Responder
}

// NewDroneTypes wires the use case supplied by composition.
func NewDroneTypes(app *appdronetype.Service, resp response.Responder) *DroneTypes {
	return &DroneTypes{app: app, resp: resp}
}

// List handles GET /api/management/v1/drone-types.
func (h *DroneTypes) List(c *gin.Context) {
	items, err := h.app.List(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.DroneTypeListResponse{
		Items: dto.FromDroneTypes(items),
	})
}

func (h *DroneTypes) fail(c *gin.Context, err error) {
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
