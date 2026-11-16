package listusers

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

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
}

// OnlineSource reports live operator socket presence (Redis). Optional.
type OnlineSource interface {
	AreOnline(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error)
}

// Service lists operators. Authorization is the HTTP middleware.
type Service struct {
	users  user.Repository
	online OnlineSource
}

// NewService wires the user repository and optional online source.
func NewService(users user.Repository, online OnlineSource) (*Service, error) {
	if users == nil {
		return nil, errors.New("list users repository is missing")
	}
	return &Service{users: users, online: online}, nil
}

// List returns one page plus online flags. page is 1-based; the repository still uses a row skip.
// Redis failures yield online=false for all items (best-effort).
func (s *Service) List(ctx context.Context, in ListInput) ([]user.User, map[uuid.UUID]bool, int, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, nil, 0, err
	}
	items, total, err := s.users.List(ctx, filter)
	if err != nil {
		return nil, nil, 0, err
	}
	online := make(map[uuid.UUID]bool, len(items))
	ids := make([]uuid.UUID, 0, len(items))
	for _, u := range items {
		online[u.ID] = false
		ids = append(ids, u.ID)
	}
	if s.online == nil || len(ids) == 0 {
		return items, online, total, nil
	}
	got, err := s.online.AreOnline(ctx, ids)
	if err != nil {
		slog.Warn("list users online lookup failed", "err", err)
		return items, online, total, nil
	}
	for id, v := range got {
		online[id] = v
	}
	return items, online, total, nil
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
		Limit:    in.Limit,
		Offset:   (in.Page - 1) * in.Limit,
	}, nil
}
