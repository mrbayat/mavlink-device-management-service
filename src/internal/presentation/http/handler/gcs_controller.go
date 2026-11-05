package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appgcscontroller "mavlink-device-management-service/internal/application/gcscontroller"
	"mavlink-device-management-service/internal/config"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// GCSControllers serves the GCS Controller HTTP routes.
type GCSControllers struct {
	app  *appgcscontroller.Service
	resp response.Responder
	list config.ListConfig
}

// NewGCSControllers wires the use case supplied by composition.
func NewGCSControllers(app *appgcscontroller.Service, resp response.Responder, list config.ListConfig) *GCSControllers {
	return &GCSControllers{app: app, resp: resp, list: list}
}

// Create handles POST /api/management/v1/gcs-controllers.
func (h *GCSControllers) Create(c *gin.Context) {
	var req dto.CreateGCSControllerRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	controller, err := h.app.Create(c.Request.Context(), actor, req.DisplayName, req.Description, req.IP, req.Port)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.FromGCSController(controller))
}

// Get handles GET /api/management/v1/gcs-controllers/:id.
func (h *GCSControllers) Get(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromGCSController(got))
}

// GetMaterial handles GET /api/management/v1/gcs-controllers/:id/material.
func (h *GCSControllers) GetMaterial(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	got, err := h.app.GetMaterial(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromGCSControllerMaterial(got))
}

// List handles GET /api/management/v1/gcs-controllers.
func (h *GCSControllers) List(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.GCSControllerListResponse{
		Items: dto.FromGCSControllers(items),
		Limit: q.Limit,
		Page:  q.Page,
	})
}

// Update handles PUT /api/management/v1/gcs-controllers/:id.
func (h *GCSControllers) Update(c *gin.Context) {
	var req dto.UpdateGCSControllerRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	h.mutate(c, func(ctx context.Context, actor, id uuid.UUID) (domgcscontroller.Controller, error) {
		return h.app.Update(ctx, actor, id, req.DisplayName, req.Description, req.IP, req.Port)
	})
}

// Deactivate handles POST /api/management/v1/gcs-controllers/:id/deactivate.
func (h *GCSControllers) Deactivate(c *gin.Context) {
	h.mutate(c, h.app.Deactivate)
}

// Activate handles POST /api/management/v1/gcs-controllers/:id/activate.
func (h *GCSControllers) Activate(c *gin.Context) {
	h.mutate(c, h.app.Activate)
}

// Delete handles DELETE /api/management/v1/gcs-controllers/:id.
func (h *GCSControllers) Delete(c *gin.Context) {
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

func (h *GCSControllers) mutate(c *gin.Context, fn func(context.Context, uuid.UUID, uuid.UUID) (domgcscontroller.Controller, error)) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromGCSController(got))
}

func (h *GCSControllers) parseListQuery(c *gin.Context) (appgcscontroller.ListInput, bool) {
	in := appgcscontroller.ListInput{
		Limit:       h.list.DefaultLimit,
		Page:        h.list.DefaultPage,
		Status:      strings.TrimSpace(c.Query("status")),
		DisplayName: strings.TrimSpace(c.Query("display_name")),
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return appgcscontroller.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return appgcscontroller.ListInput{}, false
		}
		in.Page = n
	}
	if raw := strings.TrimSpace(c.Query("identifier_id")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1 {
			return appgcscontroller.ListInput{}, false
		}
		in.IdentifierID = n
	}
	online, ok := parseOptionalOnline(c.Query("online"))
	if !ok {
		return appgcscontroller.ListInput{}, false
	}
	in.Online = online
	return in, true
}

func (h *GCSControllers) fail(c *gin.Context, err error) {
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
