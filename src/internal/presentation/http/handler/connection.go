package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appconnection "mavlink-device-management-service/internal/application/connection"
	"mavlink-device-management-service/internal/config"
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
	list config.ListConfig
}

// NewConnections wires the use case supplied by composition.
func NewConnections(app *appconnection.Service, resp response.Responder, list config.ListConfig) *Connections {
	return &Connections{app: app, resp: resp, list: list}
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
	got, err := h.app.Create(c.Request.Context(), actor, req.Description, req.DroneID, req.DMLinkID, req.GCSControllerID, req.PublishPolicy)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.FromConnection(got))
}

// List handles GET /api/management/v1/connections.
func (h *Connections) List(c *gin.Context) {
	q, ok := h.parseListQuery(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	items, count, err := h.app.List(c.Request.Context(), q)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.NewPage(dto.FromConnectionListItems(items), q.Page, q.Limit, count))
}

// Get handles GET /api/management/v1/connections/:id.
func (h *Connections) Get(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromConnection(got))
}

// CreatePackage handles POST /api/management/v1/connections/:id/packages.
func (h *Connections) CreatePackage(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	url, err := h.app.CreatePackage(c.Request.Context(), actor, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusCreated, dto.ConnectionPackageResponse{URL: url})
}

// DownloadPackage handles GET /api/management/v1/connection-packages/:token (unauthenticated).
func (h *Connections) DownloadPackage(c *gin.Context) {
	token, err := uuid.Parse(c.Param("token"))
	if err != nil || token == uuid.Nil {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	pkg, err := h.app.DownloadPackage(c.Request.Context(), token)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.Header("Content-Disposition", contentDispositionAttachment(pkg.Name))
	c.Header("Content-Length", strconv.Itoa(len(pkg.BinaryData)))
	c.Data(http.StatusOK, "application/zip", pkg.BinaryData)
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

func (h *Connections) parseListQuery(c *gin.Context) (appconnection.ListInput, bool) {
	in := appconnection.ListInput{
		Limit: h.list.DefaultLimit,
		Page:  h.list.DefaultPage,
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return appconnection.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return appconnection.ListInput{}, false
		}
		in.Page = n
	}
	if raw := strings.TrimSpace(c.Query("dm_link_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return appconnection.ListInput{}, false
		}
		in.DMLinkID = id
	}
	if raw := strings.TrimSpace(c.Query("gcs_controller_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return appconnection.ListInput{}, false
		}
		in.GCSControllerID = id
	}
	if raw := strings.TrimSpace(c.Query("presence_status")); raw != "" {
		ps, err := domconnection.ParsePresenceStatus(raw)
		if err != nil {
			return appconnection.ListInput{}, false
		}
		in.PresenceStatus = ps
	}
	return in, true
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
