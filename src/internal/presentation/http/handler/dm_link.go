package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appdmlink "mavlink-device-management-service/internal/application/dmlink"
	"mavlink-device-management-service/internal/config"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// DMLinks serves the DM Link HTTP routes.
type DMLinks struct {
	app  *appdmlink.Service
	resp response.Responder
	list config.ListConfig
}

// NewDMLinks wires the use case supplied by composition.
func NewDMLinks(app *appdmlink.Service, resp response.Responder, list config.ListConfig) *DMLinks {
	return &DMLinks{app: app, resp: resp, list: list}
}

// Create handles POST /api/management/v1/dm-links.
func (h *DMLinks) Create(c *gin.Context) {
	var req dto.CreateDMLinkRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	link, err := h.app.Create(c.Request.Context(), actor, req.DisplayName, req.Description)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.FromDMLink(link))
}

// Get handles GET /api/management/v1/dm-links/:id.
func (h *DMLinks) Get(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromDMLink(got))
}

// GetMaterial handles GET /api/management/v1/dm-links/:id/material.
func (h *DMLinks) GetMaterial(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromDMLinkMaterial(got))
}

// List handles GET /api/management/v1/dm-links.
func (h *DMLinks) List(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.DMLinkListResponse{
		Items: dto.FromDMLinks(items),
		Limit: q.Limit,
		Page:  q.Page,
	})
}

// Update handles PUT /api/management/v1/dm-links/:id.
func (h *DMLinks) Update(c *gin.Context) {
	var req dto.UpdateDMLinkRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	h.mutate(c, func(ctx context.Context, actor, id uuid.UUID) (domdmlink.Link, error) {
		return h.app.Update(ctx, actor, id, req.DisplayName, req.Description)
	})
}

// Deactivate handles POST /api/management/v1/dm-links/:id/deactivate.
func (h *DMLinks) Deactivate(c *gin.Context) {
	h.mutate(c, h.app.Deactivate)
}

// Activate handles POST /api/management/v1/dm-links/:id/activate.
func (h *DMLinks) Activate(c *gin.Context) {
	h.mutate(c, h.app.Activate)
}

// Delete handles DELETE /api/management/v1/dm-links/:id.
func (h *DMLinks) Delete(c *gin.Context) {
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

func (h *DMLinks) mutate(c *gin.Context, fn func(context.Context, uuid.UUID, uuid.UUID) (domdmlink.Link, error)) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromDMLink(got))
}

func (h *DMLinks) parseListQuery(c *gin.Context) (appdmlink.ListInput, bool) {
	in := appdmlink.ListInput{
		Limit:       h.list.DefaultLimit,
		Page:        h.list.DefaultPage,
		Status:      strings.TrimSpace(c.Query("status")),
		DisplayName: strings.TrimSpace(c.Query("display_name")),
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return appdmlink.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return appdmlink.ListInput{}, false
		}
		in.Page = n
	}
	if raw := strings.TrimSpace(c.Query("identifier_id")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1 {
			return appdmlink.ListInput{}, false
		}
		in.IdentifierID = n
	}
	online, ok := parseOptionalOnline(c.Query("online"))
	if !ok {
		return appdmlink.ListInput{}, false
	}
	in.Online = online
	return in, true
}

func parseOptionalOnline(raw string) (*bool, bool) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return nil, true
	}
	switch raw {
	case "true", "1":
		v := true
		return &v, true
	case "false", "0":
		v := false
		return &v, true
	default:
		return nil, false
	}
}

func (h *DMLinks) fail(c *gin.Context, err error) {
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
