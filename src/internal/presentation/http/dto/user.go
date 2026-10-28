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
	ID        string `json:"id"`
	Username  string `json:"username"`
	Fullname  string `json:"fullname"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// FromUser maps a domain user to the HTTP body.
func FromUser(u user.User) UserResponse {
	return UserResponse{
		ID:        u.ID.String(),
		Username:  u.Username,
		Fullname:  u.Fullname,
		Role:      string(u.Role),
		Status:    string(u.Status),
		CreatedAt: rfc3339UTC(u.CreatedAt),
	}
}
