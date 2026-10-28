package dto

import "mavlink-device-management-service/internal/application/auth"

// LoginRequest is the login body. Extra fields are rejected by binding.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse is the 200 body. It never includes raw JWTs.
type LoginResponse struct {
	SessionID         string `json:"session_id"`
	Role              string `json:"role"`
	AccessExpiresAt   string `json:"access_expires_at"`
	RefreshExpiresAt  string `json:"refresh_expires_at"`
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
