package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appgrant "mavlink-device-management-service/internal/application/grant"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Grants serves the grant HTTP routes.
type Grants struct {
	app  *appgrant.Service
	resp response.Responder
	list config.ListConfig
}

// NewGrants wires the use case supplied by composition.
func NewGrants(app *appgrant.Service, resp response.Responder, list config.ListConfig) *Grants {
	return &Grants{app: app, resp: resp, list: list}
}

// Create handles POST /api/management/v1/grants.
func (h *Grants) Create(c *gin.Context) {
	var req dto.CreateGrantRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	g, err := h.app.Create(c.Request.Context(), actor, req.DeviceID, req.GCSID)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.FromGrant(g))
}

// Get handles GET /api/management/v1/grants/:id.
func (h *Grants) Get(c *gin.Context) {
	h.byID(c, h.app.Get)
}

// List handles GET /api/management/v1/grants.
func (h *Grants) List(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.GrantListResponse{
		Items: dto.FromGrants(items),
		Limit: q.Limit,
		Page:  q.Page,
	})
}

// Deactivate handles POST /api/management/v1/grants/:id/deactivate.
func (h *Grants) Deactivate(c *gin.Context) {
	h.mutate(c, h.app.Deactivate)
}

// Activate handles POST /api/management/v1/grants/:id/activate.
func (h *Grants) Activate(c *gin.Context) {
	h.mutate(c, h.app.Activate)
}

func (h *Grants) mutate(c *gin.Context, fn func(context.Context, uuid.UUID, uuid.UUID) (grant.Grant, error)) {
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	h.byID(c, func(ctx context.Context, id uuid.UUID) (grant.Grant, error) {
		return fn(ctx, actor, id)
	})
}

func (h *Grants) byID(c *gin.Context, fn func(context.Context, uuid.UUID) (grant.Grant, error)) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	got, err := fn(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromGrant(got))
}

func (h *Grants) fail(c *gin.Context, err error) {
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

func (h *Grants) parseListQuery(c *gin.Context) (appgrant.ListInput, bool) {
	in := appgrant.ListInput{
		Limit:    h.list.DefaultLimit,
		Page:     h.list.DefaultPage,
		DeviceID: strings.TrimSpace(c.Query("device_id")),
		GCSID:    strings.TrimSpace(c.Query("gcs_id")),
		Status:   strings.TrimSpace(c.Query("status")),
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return appgrant.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return appgrant.ListInput{}, false
		}
		in.Page = n
	}
	return in, true
}
