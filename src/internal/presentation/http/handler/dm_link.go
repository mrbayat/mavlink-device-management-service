package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appdmlink "mavlink-device-management-service/internal/application/dmlink"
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
}

// NewDMLinks wires the use case supplied by composition.
func NewDMLinks(app *appdmlink.Service, resp response.Responder) *DMLinks {
	return &DMLinks{app: app, resp: resp}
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
