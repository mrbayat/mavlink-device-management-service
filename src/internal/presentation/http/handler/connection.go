package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appconnection "mavlink-device-management-service/internal/application/connection"
	domconnection "mavlink-device-management-service/internal/domain/connection"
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

// Deactivate handles POST /api/management/v1/connections/:id/deactivate.
func (h *Connections) Deactivate(c *gin.Context) {
	h.mutate(c, h.app.Deactivate)
}

// Activate handles POST /api/management/v1/connections/:id/activate.
func (h *Connections) Activate(c *gin.Context) {
	h.mutate(c, h.app.Activate)
}

func (h *Connections) mutate(c *gin.Context, fn func(context.Context, uuid.UUID, uuid.UUID) (domconnection.Connection, error)) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	got, err := fn(c.Request.Context(), actor, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromConnection(got))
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
