package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appsetpassword "mavlink-device-management-service/internal/application/setpassword"
	appuserstatus "mavlink-device-management-service/internal/application/userstatus"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Users serves operator-on-operator routes.
type Users struct {
	set    *appsetpassword.Service
	status *appuserstatus.Service
	resp   response.Responder
}

// NewUsers wires the use cases supplied by composition.
func NewUsers(set *appsetpassword.Service, status *appuserstatus.Service, resp response.Responder) *Users {
	return &Users{set: set, status: status, resp: resp}
}

// SetPassword handles POST /api/management/v1/users/:userId/password.
func (h *Users) SetPassword(c *gin.Context) {
	p, targetID, ok := h.callerAndTarget(c)
	if !ok {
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
	h.logOK(c, targetID)
	h.resp.Empty(c, http.StatusNoContent)
}

// Deactivate handles POST /api/management/v1/users/:userId/deactivate.
func (h *Users) Deactivate(c *gin.Context) {
	h.changeStatus(c, h.status.Deactivate)
}

// Activate handles POST /api/management/v1/users/:userId/activate.
func (h *Users) Activate(c *gin.Context) {
	h.changeStatus(c, h.status.Activate)
}

func (h *Users) changeStatus(
	c *gin.Context,
	fn func(context.Context, uuid.UUID, user.Role, uuid.UUID) error,
) {
	p, targetID, ok := h.callerAndTarget(c)
	if !ok {
		return
	}
	var empty struct{}
	if err := binding.StrictDecodeEmptyOrObject(c.Request.Body, &empty, 8<<10); err != nil {
		h.fail(c, err)
		return
	}
	if err := fn(c.Request.Context(), p.UserID, p.Role, targetID); err != nil {
		h.fail(c, err)
		return
	}
	h.logOK(c, targetID)
	h.resp.Empty(c, http.StatusNoContent)
}

func (h *Users) callerAndTarget(c *gin.Context) (middleware.Principal, uuid.UUID, bool) {
	p, ok := principalFrom(c, h.resp)
	if !ok {
		return middleware.Principal{}, uuid.Nil, false
	}
	targetID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		h.fail(c, domain.ErrInvalidUserID)
		return middleware.Principal{}, uuid.Nil, false
	}
	return p, targetID, true
}

func (h *Users) logOK(c *gin.Context, targetID uuid.UUID) {
	slog.Info("http",
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", http.StatusNoContent,
		"request_id", logging.RequestID(c.Request.Context()),
		"target_user_id", targetID.String(),
	)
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
