package userstatus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
)

var (
	// ErrCannotChangeOwnStatus means the caller named themselves as the target.
	ErrCannotChangeOwnStatus = errors.New("cannot change own status")
	// ErrCannotChangeSuperadminStatus means an ADMIN tried to change a SUPERADMIN.
	ErrCannotChangeSuperadminStatus = errors.New("cannot change superadmin status")
)

// Service activates and deactivates another operator. The caller is identified.
type Service struct {
	users    user.Repository
	sessions refreshtoken.FamilyRepository
	tx       port.Tx
	now      func() time.Time
}

// NewService wires status-change dependencies.
func NewService(users user.Repository, sessions refreshtoken.FamilyRepository, tx port.Tx) (*Service, error) {
	if users == nil || sessions == nil || tx == nil {
		return nil, errors.New("user status dependency is missing")
	}
	return &Service{
		users:    users,
		sessions: sessions,
		tx:       tx,
		now:      func() time.Time { return time.Now().UTC() },
	}, nil
}

// Deactivate marks the target INACTIVE and retires every refresh family with
// reason account_disabled. The caller cannot target themselves.
func (s *Service) Deactivate(ctx context.Context, actorID uuid.UUID, actorRole user.Role, targetUserID uuid.UUID) error {
	return s.change(ctx, actorID, actorRole, targetUserID, func(account *user.User, now time.Time) error {
		return account.Deactivate(actorID, now)
	}, s.revokeDisabled)
}

// Activate marks the target ACTIVE. Previously revoked families stay revoked.
func (s *Service) Activate(ctx context.Context, actorID uuid.UUID, actorRole user.Role, targetUserID uuid.UUID) error {
	return s.change(ctx, actorID, actorRole, targetUserID, func(account *user.User, now time.Time) error {
		return account.Activate(actorID, now)
	}, nil)
}

func (s *Service) change(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole user.Role,
	targetUserID uuid.UUID,
	mutate func(*user.User, time.Time) error,
	afterUpdate func(context.Context, uuid.UUID, time.Time) error,
) error {
	if actorID == uuid.Nil || targetUserID == uuid.Nil {
		return domain.ErrInvalidUserID
	}
	if actorID == targetUserID {
		return ErrCannotChangeOwnStatus
	}

	if err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		current, err := s.users.GetByIDForUpdate(ctx, targetUserID)
		if err != nil {
			return err
		}
		if cannotChangeSuperadmin(actorRole, current.Role) {
			return ErrCannotChangeSuperadminStatus
		}
		now := s.now()
		if err := mutate(&current, now); err != nil {
			return err
		}
		if err := s.users.Update(ctx, current); err != nil {
			return fmt.Errorf("update user status: %w", err)
		}
		if afterUpdate == nil {
			return nil
		}
		return afterUpdate(ctx, current.ID, now)
	}); err != nil {
		return err
	}
	slog.Info("user status changed", "target_user_id", targetUserID.String(), "actor_id", actorID.String())
	return nil
}

func (s *Service) revokeDisabled(ctx context.Context, userID uuid.UUID, now time.Time) error {
	if err := s.sessions.RevokeAllForDisabledAccount(ctx, userID, now); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}
	return nil
}

func cannotChangeSuperadmin(actorRole, targetRole user.Role) bool {
	return targetRole == user.RoleSuperadmin && actorRole != user.RoleSuperadmin
}
