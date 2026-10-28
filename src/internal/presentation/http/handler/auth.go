package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	appauth "mavlink-device-management-service/internal/application/auth"
	appchangepassword "mavlink-device-management-service/internal/application/changepassword"
	applogout "mavlink-device-management-service/internal/application/logout"
	apprefresh "mavlink-device-management-service/internal/application/refresh"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Auth serves login, refresh, logout, and change-password.
type Auth struct {
	login   *appauth.Service
	refresh *apprefresh.Service
	logout  *applogout.Service
	change  *appchangepassword.Service
	resp    response.Responder
	cookie  config.AuthCookieConfig
}

// NewAuth wires the use cases supplied by composition.
func NewAuth(
	login *appauth.Service,
	refresh *apprefresh.Service,
	logout *applogout.Service,
	change *appchangepassword.Service,
	resp response.Responder,
	cookie config.AuthCookieConfig,
) *Auth {
	return &Auth{
		login:   login,
		refresh: refresh,
		logout:  logout,
		change:  change,
		resp:    resp,
		cookie:  cookie,
	}
}

// Login handles POST /api/management/v1/auth/login.
func (h *Auth) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	got, err := h.login.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.setSessionCookies(c, got.AccessToken, got.RefreshToken, got.AccessExpiresAt, got.RefreshExpiresAt)
	h.logOK(c, http.StatusOK, "session_id", got.SessionID.String(), "role", string(got.Role))
	h.resp.JSON(c, http.StatusOK, dto.FromLogin(got))
}

// Refresh handles POST /api/management/v1/auth/refresh.
func (h *Auth) Refresh(c *gin.Context) {
	var empty struct{}
	if err := binding.StrictDecodeEmptyOrObject(c.Request.Body, &empty, 8<<10); err != nil {
		h.fail(c, err)
		return
	}
	presented, _ := c.Cookie(h.cookie.RefreshName)
	got, err := h.refresh.Refresh(c.Request.Context(), presented)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.setSessionCookies(c, got.AccessToken, got.RefreshToken, got.AccessExpiresAt, got.RefreshExpiresAt)
	h.logOK(c, http.StatusOK, "session_id", got.SessionID.String())
	h.resp.JSON(c, http.StatusOK, dto.FromRefresh(got))
}

// Logout handles POST /api/management/v1/auth/logout.
func (h *Auth) Logout(c *gin.Context) {
	p, ok := principalFrom(c, h.resp)
	if !ok {
		return
	}
	if err := h.logout.Logout(c.Request.Context(), p.UserID, p.SessionID); err != nil {
		h.fail(c, err)
		return
	}
	h.clearSessionCookies(c)
	h.logOK(c, http.StatusNoContent, "session_id", p.SessionID.String())
	h.resp.Empty(c, http.StatusNoContent)
}

// ChangePassword handles POST /api/management/v1/auth/change-password.
func (h *Auth) ChangePassword(c *gin.Context) {
	p, ok := principalFrom(c, h.resp)
	if !ok {
		return
	}
	var req dto.ChangePasswordRequest
	if err := binding.StrictDecode(c.Request.Body, &req); err != nil {
		h.fail(c, err)
		return
	}
	if err := h.change.ChangePassword(c.Request.Context(), p.UserID, req.OldPassword, req.NewPassword); err != nil {
		h.fail(c, err)
		return
	}
	h.clearSessionCookies(c)
	h.logOK(c, http.StatusNoContent, "user_id", p.UserID.String())
	h.resp.Empty(c, http.StatusNoContent)
}

func (h *Auth) setSessionCookies(c *gin.Context, access, refresh string, accessExp, refreshExp time.Time) {
	h.setCookie(c, h.cookie.AccessName, access, h.cookie.AccessPath, accessExp)
	h.setCookie(c, h.cookie.RefreshName, refresh, h.cookie.RefreshPath, refreshExp)
}

func (h *Auth) clearSessionCookies(c *gin.Context) {
	h.clearCookie(c, h.cookie.AccessName, h.cookie.AccessPath)
	h.clearCookie(c, h.cookie.RefreshName, h.cookie.RefreshPath)
}

func (h *Auth) setCookie(c *gin.Context, name, value, path string, expires time.Time) {
	maxAge := int(time.Until(expires).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	http.SetCookie(c.Writer, h.cookieSpec(name, value, path, expires, maxAge))
}

func (h *Auth) clearCookie(c *gin.Context, name, path string) {
	http.SetCookie(c.Writer, h.cookieSpec(name, "", path, time.Unix(0, 0).UTC(), -1))
}

func (h *Auth) cookieSpec(name, value, path string, expires time.Time, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Domain:   h.cookie.Domain,
		MaxAge:   maxAge,
		Expires:  expires.UTC(),
		Secure:   h.cookie.Secure,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

func (h *Auth) logOK(c *gin.Context, status int, extra ...any) {
	args := []any{
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", status,
		"request_id", logging.RequestID(c.Request.Context()),
	}
	slog.Info("http", append(args, extra...)...)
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
