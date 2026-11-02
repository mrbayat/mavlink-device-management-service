package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appdrone "mavlink-device-management-service/internal/application/drone"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Drones serves the drone HTTP routes.
type Drones struct {
	app  *appdrone.Service
	resp response.Responder
}

// NewDrones wires the use case supplied by composition.
func NewDrones(app *appdrone.Service, resp response.Responder) *Drones {
	return &Drones{app: app, resp: resp}
}

// Create handles POST /api/management/v1/drones.
func (h *Drones) Create(c *gin.Context) {
	var req dto.CreateDroneRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	d, err := h.app.Create(c.Request.Context(), actor, req.DisplayName, req.Type, req.Description)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.FromDrone(d))
}

func (h *Drones) fail(c *gin.Context, err error) {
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
