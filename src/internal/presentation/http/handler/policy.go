package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	apppolicy "mavlink-device-management-service/internal/application/policy"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Policy serves the router policy publish route.
type Policy struct {
	app  *apppolicy.Service
	resp response.Responder
}

// NewPolicy wires the use case supplied by composition.
func NewPolicy(app *apppolicy.Service, resp response.Responder) *Policy {
	return &Policy{app: app, resp: resp}
}

// Publish handles POST /api/management/v1/router/publish.
func (h *Policy) Publish(c *gin.Context) {
	var req dto.PublishRouterRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	pub, err := h.app.Publish(c.Request.Context(), req.Description)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusAccepted, dto.FromPublication(pub))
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
