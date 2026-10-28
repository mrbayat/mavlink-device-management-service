package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	appauth "mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Auth serves the public login route.
type Auth struct {
	app    *appauth.Service
	resp   response.Responder
	cookie config.AuthCookieConfig
}

// NewAuth wires the use case supplied by composition.
func NewAuth(app *appauth.Service, resp response.Responder, cookie config.AuthCookieConfig) *Auth {
	return &Auth{app: app, resp: resp, cookie: cookie}
}

// Login handles POST /api/management/v1/auth/login.
func (h *Auth) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	got, err := h.app.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.setCookie(c, h.cookie.AccessName, got.AccessToken, h.cookie.AccessPath, got.AccessExpiresAt)
	h.setCookie(c, h.cookie.RefreshName, got.RefreshToken, h.cookie.RefreshPath, got.RefreshExpiresAt)
	slog.Info("http",
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", http.StatusOK,
		"request_id", logging.RequestID(c.Request.Context()),
		"session_id", got.SessionID.String(),
		"role", string(got.Role),
	)
	h.resp.JSON(c, http.StatusOK, dto.FromLogin(got))
}

func (h *Auth) setCookie(c *gin.Context, name, value, path string, expires time.Time) {
	maxAge := int(time.Until(expires).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Domain:   h.cookie.Domain,
		MaxAge:   maxAge,
		Expires:  expires.UTC(),
		Secure:   h.cookie.Secure,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

func (h *Auth) fail(c *gin.Context, err error) {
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
