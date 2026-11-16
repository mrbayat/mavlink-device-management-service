package listusers

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/user"
)

const (
	maxUsernameSearch = 64
	maxFullnameSearch = 128
)

// ListInput is one page of operators plus optional search fields.
type ListInput struct {
	Limit    int
	Page     int
	Role     string
	Status   string
	Username string
	Fullname string
	Online   *bool
}

// Service lists operators. Authorization is the HTTP middleware.
type Service struct {
	users user.Repository
}

// NewService wires the user repository.
func NewService(users user.Repository) (*Service, error) {
	if users == nil {
		return nil, errors.New("list users repository is missing")
	}
	return &Service{users: users}, nil
}

// List returns one page. page is 1-based; the repository still uses a row skip.
// Online comes from Postgres (users.online), not Redis.
func (s *Service) List(ctx context.Context, in ListInput) ([]user.User, int, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, 0, err
	}
	return s.users.List(ctx, filter)
}

func listFilter(in ListInput) (user.ListFilter, error) {
	role := user.Role(strings.TrimSpace(in.Role))
	if role != "" && role != user.RoleAdmin && role != user.RoleSuperadmin {
		return user.ListFilter{}, domain.ErrInvalidUserRole
	}
	status := user.Status(strings.TrimSpace(in.Status))
	if status != "" && status != user.StatusActive && status != user.StatusInactive {
		return user.ListFilter{}, domain.ErrInvalidStatus
	}
	username := strings.ToLower(strings.TrimSpace(in.Username))
	if utf8.RuneCountInString(username) > maxUsernameSearch {
		return user.ListFilter{}, domain.ErrInvalidUsername
	}
	fullname := strings.TrimSpace(in.Fullname)
	if utf8.RuneCountInString(fullname) > maxFullnameSearch {
		return user.ListFilter{}, domain.ErrInvalidFullname
	}
	return user.ListFilter{
		Role:     role,
		Status:   status,
		Username: username,
		Fullname: fullname,
		Online:   in.Online,
		Limit:    in.Limit,
		Offset:   (in.Page - 1) * in.Limit,
	}, nil
}
