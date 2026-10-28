package createuser

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/user"
)

// ErrCannotCreateSuperadmin means an ADMIN tried to create a SUPERADMIN.
var ErrCannotCreateSuperadmin = errors.New("cannot create superadmin")

// Policy is the password length limit supplied by configuration.
type Policy struct {
	MaxPasswordLength int
}

// Service registers a new operator. The caller is already identified.
type Service struct {
	users  user.Repository
	hasher auth.PasswordHasher
	policy Policy
}

// NewService wires create-user dependencies.
func NewService(users user.Repository, hasher auth.PasswordHasher, policy Policy) (*Service, error) {
	switch {
	case users == nil || hasher == nil:
		return nil, errors.New("create user dependency is missing")
	case policy.MaxPasswordLength < 1 || policy.MaxPasswordLength > 128:
		return nil, errors.New("max password length must be between 1 and 128")
	}
	return &Service{users: users, hasher: hasher, policy: policy}, nil
}

// Create hashes the password, builds an ACTIVE user, and inserts it.
func (s *Service) Create(ctx context.Context, actorID uuid.UUID, actorRole user.Role, username, password, fullname string, role user.Role) (user.User, error) {
	if actorID == uuid.Nil {
		return user.User{}, domain.ErrInvalidUserID
	}
	if err := s.validatePassword(password); err != nil {
		return user.User{}, err
	}
	if cannotCreateSuperadmin(actorRole, role) {
		return user.User{}, ErrCannotCreateSuperadmin
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return user.User{}, fmt.Errorf("hash password: %w", err)
	}
	account, err := user.New(username, hash, fullname, role, actorID)
	if err != nil {
		return user.User{}, err
	}
	if err := s.users.Insert(ctx, account); err != nil {
		return user.User{}, err
	}
	slog.Info("user created", "user_id", account.ID.String(), "actor_id", actorID.String())
	return account, nil
}

func cannotCreateSuperadmin(actorRole, newRole user.Role) bool {
	return newRole == user.RoleSuperadmin && actorRole != user.RoleSuperadmin
}

func (s *Service) validatePassword(password string) error {
	if password == "" || len(password) > s.policy.MaxPasswordLength {
		return domain.ErrInvalidPassword
	}
	return nil
}
