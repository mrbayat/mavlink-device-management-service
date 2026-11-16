package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/application/listroles"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Roles serves the system role catalog HTTP routes.
type Roles struct {
	app  *listroles.Service
	resp response.Responder
}

// NewRoles wires the use case supplied by composition.
func NewRoles(app *listroles.Service, resp response.Responder) *Roles {
	return &Roles{app: app, resp: resp}
}

// List handles GET /api/management/v1/roles.
func (h *Roles) List(c *gin.Context) {
	items, err := h.app.List(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromRoleCatalog(items))
}

func (h *Roles) fail(c *gin.Context, err error) {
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
