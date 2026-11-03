package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appconnection "mavlink-device-management-service/internal/application/connection"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Connections serves the connection HTTP routes.
type Connections struct {
	app  *appconnection.Service
	resp response.Responder
}

// NewConnections wires the use case supplied by composition.
func NewConnections(app *appconnection.Service, resp response.Responder) *Connections {
	return &Connections{app: app, resp: resp}
}

// Create handles POST /api/management/v1/connections.
func (h *Connections) Create(c *gin.Context) {
	var req dto.CreateConnectionRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	got, err := h.app.Create(c.Request.Context(), actor, req.Description, req.DroneID, req.DMLinkID, req.GCSControllerID)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.FromConnection(got))
}

func (h *Connections) fail(c *gin.Context, err error) {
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
