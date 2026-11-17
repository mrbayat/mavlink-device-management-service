package dto

import "mavlink-device-management-service/internal/domain/user"

// CreateUserRequest is the create-user body. Extra fields are rejected by binding.
type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Fullname string `json:"fullname"`
	Role     string `json:"role"`
}

// UserResponse is one operator on the wire. It never includes the password or hash.
type UserResponse struct {
	ID             string  `json:"id"`
	Username       string  `json:"username"`
	Fullname       string  `json:"fullname"`
	Role           string  `json:"role"`
	Status         string  `json:"status"`
	CreatedAt      string  `json:"created_at"`
	Online         bool    `json:"online"`
	LastActivityAt *string `json:"last_activity_at"`
	LastLogin      *string `json:"last_login"`
	LastLogout     *string `json:"last_logout"`
}

// FromUser maps a domain user to the HTTP body (online from Postgres mirror).
func FromUser(u user.User) UserResponse {
	return UserResponse{
		ID:             u.ID.String(),
		Username:       u.Username,
		Fullname:       u.Fullname,
		Role:           string(u.Role),
		Status:         string(u.Status),
		CreatedAt:      rfc3339UTC(u.CreatedAt),
		Online:         u.Online,
		LastActivityAt: rfc3339UTCPtr(u.LastActivityAt),
		LastLogin:      rfc3339UTCPtr(u.LastLogin),
		LastLogout:     rfc3339UTCPtr(u.LastLogout),
	}
}

// FromUsers maps a page of users to HTTP items. A nil input becomes [].
func FromUsers(items []user.User) []UserResponse {
	out := make([]UserResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromUser(item))
	}
	return out
}
