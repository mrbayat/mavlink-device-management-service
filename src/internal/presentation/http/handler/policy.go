package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	apppolicy "mavlink-device-management-service/internal/application/policy"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Policy serves the router policy publish and publication read routes.
type Policy struct {
	app  *apppolicy.Service
	resp response.Responder
	list config.ListConfig
}

// NewPolicy wires the use case supplied by composition.
func NewPolicy(app *apppolicy.Service, resp response.Responder, list config.ListConfig) *Policy {
	return &Policy{app: app, resp: resp, list: list}
}

// Publish handles POST /api/management/v1/router/publish.
func (h *Policy) Publish(c *gin.Context) {
	var req dto.PublishRouterRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	pub, err := h.app.Publish(c.Request.Context(), actor, req.Description)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusAccepted, dto.FromPublication(pub))
}

// List handles GET /api/management/v1/router/publications.
func (h *Policy) List(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.RouterPublicationListResponse{
		Items: dto.FromPublicationItems(items),
		Limit: q.Limit,
		Page:  q.Page,
	})
}

// Get handles GET /api/management/v1/router/publications/:id.
func (h *Policy) Get(c *gin.Context) {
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
	h.resp.JSON(c, http.StatusOK, dto.FromPublicationDetail(got))
}

func (h *Policy) fail(c *gin.Context, err error) {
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

func (h *Policy) parseListQuery(c *gin.Context) (apppolicy.ListInput, bool) {
	in := apppolicy.ListInput{
		Limit:  h.list.DefaultLimit,
		Page:   h.list.DefaultPage,
		Status: strings.TrimSpace(c.Query("status")),
	}
	if raw := strings.TrimSpace(c.Query("revision")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1 {
			return apppolicy.ListInput{}, false
		}
		in.Revision = n
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return apppolicy.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return apppolicy.ListInput{}, false
		}
		in.Page = n
	}
	return in, true
}
