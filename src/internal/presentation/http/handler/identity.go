package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appidentity "mavlink-device-management-service/internal/application/identity"
	"mavlink-device-management-service/internal/config"
	ident "mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Identities serves the identity HTTP routes.
type Identities struct {
	app  *appidentity.Service
	resp response.Responder
	list config.ListConfig
}

// NewIdentities wires the use case supplied by composition.
func NewIdentities(app *appidentity.Service, resp response.Responder, list config.ListConfig) *Identities {
	return &Identities{app: app, resp: resp, list: list}
}

// Create handles POST /api/management/v1/identities.
func (h *Identities) Create(c *gin.Context) {
	var req dto.CreateIdentityRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	id, err := h.app.Create(c.Request.Context(), actor, ident.Role(req.Role), req.DisplayName, req.Description)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.FromIdentity(id))
}

// Get handles GET /api/management/v1/identities/:id.
func (h *Identities) Get(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromIdentity(got))
}

// List handles GET /api/management/v1/identities.
func (h *Identities) List(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.IdentityListResponse{
		Items: dto.FromIdentities(items),
		Limit: q.Limit,
		Page:  q.Page,
	})
}

// Deactivate handles POST /api/management/v1/identities/:id/deactivate.
func (h *Identities) Deactivate(c *gin.Context) {
	h.mutate(c, h.app.Deactivate)
}

// Activate handles POST /api/management/v1/identities/:id/activate.
func (h *Identities) Activate(c *gin.Context) {
	h.mutate(c, h.app.Activate)
}

// SetFingerprint handles POST /api/management/v1/identities/:id/fingerprint.
func (h *Identities) SetFingerprint(c *gin.Context) {
	var req dto.SetFingerprintRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	h.mutate(c, func(ctx context.Context, actor, id uuid.UUID) (ident.Identity, error) {
		return h.app.SetFingerprint(ctx, actor, id, req.Fingerprint)
	})
}

// Delete handles DELETE /api/management/v1/identities/:id.
func (h *Identities) Delete(c *gin.Context) {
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

func (h *Identities) mutate(c *gin.Context, fn func(context.Context, uuid.UUID, uuid.UUID) (ident.Identity, error)) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromIdentity(got))
}

func (h *Identities) fail(c *gin.Context, err error) {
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

func parsePathID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func (h *Identities) parseListQuery(c *gin.Context) (appidentity.ListInput, bool) {
	in := appidentity.ListInput{
		Limit:       h.list.DefaultLimit,
		Page:        h.list.DefaultPage,
		Role:        strings.TrimSpace(c.Query("role")),
		Status:      strings.TrimSpace(c.Query("status")),
		DisplayName: strings.TrimSpace(c.Query("display_name")),
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return appidentity.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return appidentity.ListInput{}, false
		}
		in.Page = n
	}
	return in, true
}
