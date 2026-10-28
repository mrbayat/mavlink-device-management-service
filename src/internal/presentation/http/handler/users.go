package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appsetpassword "mavlink-device-management-service/internal/application/setpassword"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Users serves operator-on-operator routes.
type Users struct {
	set  *appsetpassword.Service
	resp response.Responder
}

// NewUsers wires the use case supplied by composition.
func NewUsers(set *appsetpassword.Service, resp response.Responder) *Users {
	return &Users{set: set, resp: resp}
}

// SetPassword handles POST /api/management/v1/users/:userId/password.
func (h *Users) SetPassword(c *gin.Context) {
	p, ok := principalFrom(c, h.resp)
	if !ok {
		return
	}
	targetID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		h.fail(c, domain.ErrInvalidUserID)
		return
	}
	var req dto.SetPasswordRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.set.SetPassword(c.Request.Context(), p.UserID, p.Role, targetID, req.NewPassword); err != nil {
		h.fail(c, err)
		return
	}
	slog.Info("http",
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", http.StatusNoContent,
		"request_id", logging.RequestID(c.Request.Context()),
		"target_user_id", targetID.String(),
	)
	h.resp.Empty(c, http.StatusNoContent)
}

func (h *Users) fail(c *gin.Context, err error) {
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
