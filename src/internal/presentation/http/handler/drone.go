package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appdrone "mavlink-device-management-service/internal/application/drone"
	"mavlink-device-management-service/internal/config"
	domdrone "mavlink-device-management-service/internal/domain/drone"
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
	list config.ListConfig
}

// NewDrones wires the use case supplied by composition.
func NewDrones(app *appdrone.Service, resp response.Responder, list config.ListConfig) *Drones {
	return &Drones{app: app, resp: resp, list: list}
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

// Get handles GET /api/management/v1/drones/:id.
func (h *Drones) Get(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	got, err := h.app.Get(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromDrone(got))
}

// List handles GET /api/management/v1/drones.
func (h *Drones) List(c *gin.Context) {
	q, ok := h.parseListQuery(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	items, err := h.app.List(c.Request.Context(), q)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.DroneListResponse{
		Items: dto.FromDrones(items),
		Limit: q.Limit,
		Page:  q.Page,
	})
}

// Update handles PUT /api/management/v1/drones/:id.
func (h *Drones) Update(c *gin.Context) {
	var req dto.UpdateDroneRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	h.mutate(c, func(ctx context.Context, actor, id uuid.UUID) (domdrone.Drone, error) {
		return h.app.Update(ctx, actor, id, req.DisplayName, req.Type, req.Description)
	})
}

// Deactivate handles POST /api/management/v1/drones/:id/deactivate.
func (h *Drones) Deactivate(c *gin.Context) {
	h.mutate(c, h.app.Deactivate)
}

// Activate handles POST /api/management/v1/drones/:id/activate.
func (h *Drones) Activate(c *gin.Context) {
	h.mutate(c, h.app.Activate)
}

// Delete handles DELETE /api/management/v1/drones/:id.
func (h *Drones) Delete(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	if err := h.app.Delete(c.Request.Context(), actor, id); err != nil {
		h.fail(c, err)
		return
	}
	h.resp.Empty(c, http.StatusNoContent)
}

func (h *Drones) mutate(c *gin.Context, fn func(context.Context, uuid.UUID, uuid.UUID) (domdrone.Drone, error)) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromDrone(got))
}

func (h *Drones) parseListQuery(c *gin.Context) (appdrone.ListInput, bool) {
	in := appdrone.ListInput{
		Limit:       h.list.DefaultLimit,
		Page:        h.list.DefaultPage,
		Type:        strings.TrimSpace(c.Query("type")),
		Status:      strings.TrimSpace(c.Query("status")),
		DisplayName: strings.TrimSpace(c.Query("display_name")),
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return appdrone.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return appdrone.ListInput{}, false
		}
		in.Page = n
	}
	return in, true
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
