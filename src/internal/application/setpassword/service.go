package setpassword

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
)

var (
	// ErrCannotSetOwnPassword means the caller named themselves as the target.
	ErrCannotSetOwnPassword = errors.New("cannot set own password")
	// ErrCannotSetSuperadminPassword means an ADMIN tried to set a SUPERADMIN password.
	ErrCannotSetSuperadminPassword = errors.New("cannot set superadmin password")
)

// Policy is the password length limit supplied by configuration.
type Policy struct {
	MaxPasswordLength int
}

// Service sets another operator's password. The caller is already identified.
type Service struct {
	users    user.Repository
	sessions refreshtoken.FamilyRepository
	tx       port.Tx
	hasher   auth.PasswordHasher
	policy   Policy
	now      func() time.Time
}

// NewService wires set-password dependencies.
func NewService(
	users user.Repository,
	sessions refreshtoken.FamilyRepository,
	tx port.Tx,
	hasher auth.PasswordHasher,
	policy Policy,
) (*Service, error) {
	switch {
	case users == nil || sessions == nil:
		return nil, errors.New("set password repository is missing")
	case tx == nil || hasher == nil:
		return nil, errors.New("set password dependency is missing")
	case policy.MaxPasswordLength < 1 || policy.MaxPasswordLength > 128:
		return nil, errors.New("max password length must be between 1 and 128")
	}
	return &Service{
		users:    users,
		sessions: sessions,
		tx:       tx,
		hasher:   hasher,
		policy:   policy,
		now:      func() time.Time { return time.Now().UTC() },
	}, nil
}

// SetPassword stores a new hash for targetUserID and revokes that user's
// refresh families. An inactive or locked target can still receive a password.
func (s *Service) SetPassword(ctx context.Context, actorID uuid.UUID, actorRole user.Role, targetUserID uuid.UUID, newPassword string) error {
	if actorID == uuid.Nil || targetUserID == uuid.Nil {
		return domain.ErrInvalidUserID
	}
	if err := s.validatePassword(newPassword); err != nil {
		return err
	}
	if actorID == targetUserID {
		return ErrCannotSetOwnPassword
	}

	account, err := s.users.GetByID(ctx, targetUserID)
	if err != nil {
		return err
	}
	if cannotSetSuperadmin(actorRole, account.Role) {
		return ErrCannotSetSuperadminPassword
	}

	pendingHash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		current, err := s.users.GetByIDForUpdate(ctx, targetUserID)
		if err != nil {
			return err
		}
		if cannotSetSuperadmin(actorRole, current.Role) {
			return ErrCannotSetSuperadminPassword
		}
		now := s.now()
		if err := current.SetPasswordHash(pendingHash, actorID, now); err != nil {
			return err
		}
		if err := s.users.Update(ctx, current); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := s.sessions.RevokeAllByUserID(ctx, current.ID, now); err != nil {
			return fmt.Errorf("revoke sessions: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	slog.Info("user password set", "target_user_id", targetUserID.String(), "actor_id", actorID.String())
	return nil
}

func cannotSetSuperadmin(actorRole, targetRole user.Role) bool {
	return targetRole == user.RoleSuperadmin && actorRole != user.RoleSuperadmin
}

func (s *Service) validatePassword(password string) error {
	if password == "" || len(password) > s.policy.MaxPasswordLength {
		return domain.ErrInvalidPassword
	}
	return nil
}
