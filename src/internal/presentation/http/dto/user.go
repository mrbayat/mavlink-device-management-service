package dto

import (
	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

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
}

// UserListResponse is a page of operators.
type UserListResponse = PageResponse[UserResponse]

// FromUser maps a domain user to the HTTP body (offline unless online is set).
func FromUser(u user.User) UserResponse {
	return FromUserOnline(u, false)
}

// FromUserOnline maps a domain user with a live online flag from Redis presence.
func FromUserOnline(u user.User, online bool) UserResponse {
	return UserResponse{
		ID:             u.ID.String(),
		Username:       u.Username,
		Fullname:       u.Fullname,
		Role:           string(u.Role),
		Status:         string(u.Status),
		CreatedAt:      rfc3339UTC(u.CreatedAt),
		Online:         online,
		LastActivityAt: rfc3339UTCPtr(u.LastActivityAt),
	}
}

// FromUsers maps a page of users; missing online entries are false.
func FromUsers(items []user.User, online map[uuid.UUID]bool) []UserResponse {
	out := make([]UserResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromUserOnline(item, online[item.ID]))
	}
	return out
}
