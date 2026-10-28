package dto

import (
	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/application/refresh"
)

// LoginRequest is the login body. Extra fields are rejected by binding.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse is the 200 body. It never includes raw JWTs.
type LoginResponse struct {
	SessionID        string `json:"session_id"`
	Role             string `json:"role"`
	AccessExpiresAt  string `json:"access_expires_at"`
	RefreshExpiresAt string `json:"refresh_expires_at"`
}

// ChangePasswordRequest is the change-password body.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// SetPasswordRequest is the set-password body.
type SetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// RefreshResponse is the 200 body for rotation. It never includes raw JWTs.
type RefreshResponse struct {
	SessionID        string `json:"session_id"`
	AccessExpiresAt  string `json:"access_expires_at"`
	RefreshExpiresAt string `json:"refresh_expires_at"`
}

// FromLogin maps a successful login to the HTTP body.
func FromLogin(r auth.Result) LoginResponse {
	return LoginResponse{
		SessionID:        r.SessionID.String(),
		Role:             string(r.Role),
		AccessExpiresAt:  rfc3339UTC(r.AccessExpiresAt),
		RefreshExpiresAt: rfc3339UTC(r.RefreshExpiresAt),
	}
}

// FromRefresh maps a successful rotation to the HTTP body.
func FromRefresh(r refresh.Result) RefreshResponse {
	return RefreshResponse{
		SessionID:        r.SessionID.String(),
		AccessExpiresAt:  rfc3339UTC(r.AccessExpiresAt),
		RefreshExpiresAt: rfc3339UTC(r.RefreshExpiresAt),
	}
}
