package changepassword

import (
	"context"
	"crypto/subtle"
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
	// ErrCurrentPasswordInvalid is a wrong old password or a locked account.
	// The text does not say which.
	ErrCurrentPasswordInvalid = errors.New("current password is incorrect")
	// ErrAccountNotActive means an inactive user cannot change their password.
	ErrAccountNotActive = errors.New("account is not active")
)

// Policy is the password and lockout limits supplied by configuration.
type Policy struct {
	MaxPasswordLength int
	FailureThreshold  int
	LockDuration      time.Duration
}

// UserTerminator force-disconnects every socket for one user.
type UserTerminator interface {
	DisconnectUser(ctx context.Context, userID uuid.UUID) error
}

// Service replaces the caller's own password. The caller is already identified.
type Service struct {
	users      user.Repository
	sessions   refreshtoken.FamilyRepository
	tx         port.Tx
	hasher     auth.PasswordHasher
	policy     Policy
	terminator UserTerminator
	now        func() time.Time
}

// NewService wires change-password dependencies.
func NewService(
	users user.Repository,
	sessions refreshtoken.FamilyRepository,
	tx port.Tx,
	hasher auth.PasswordHasher,
	policy Policy,
) (*Service, error) {
	switch {
	case users == nil || sessions == nil:
		return nil, errors.New("password change repository is missing")
	case tx == nil || hasher == nil:
		return nil, errors.New("password change dependency is missing")
	case policy.MaxPasswordLength < 1 || policy.MaxPasswordLength > 128:
		return nil, errors.New("max password length must be between 1 and 128")
	case policy.FailureThreshold < 1:
		return nil, errors.New("failure threshold must be positive")
	case policy.LockDuration <= 0:
		return nil, errors.New("lock duration must be positive")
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

// SetUserTerminator attaches optional socket force-disconnect after password change.
func (s *Service) SetUserTerminator(t UserTerminator) {
	if s != nil {
		s.terminator = t
	}
}

// ChangePassword checks oldPassword, stores a new hash, and revokes every
// refresh family of userID. A wrong old password is committed as a failure.
// While the user is already locked, the counter is not extended.
func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	if userID == uuid.Nil {
		return domain.ErrInvalidUserID
	}
	if err := s.validatePassword(oldPassword); err != nil {
		return err
	}
	if err := s.validatePassword(newPassword); err != nil {
		return err
	}

	account, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	match, err := s.hasher.Compare(account.PasswordHash, oldPassword)
	if err != nil {
		return fmt.Errorf("compare password: %w", err)
	}
	var pendingHash string
	if match && !account.IsLocked(s.now()) {
		pendingHash, err = s.hasher.Hash(newPassword)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
	}

	var outcome error
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		var inner error
		outcome, inner = s.finishChange(ctx, userID, account.PasswordHash, oldPassword, newPassword, pendingHash, match)
		return inner
	})
	if err != nil {
		return err
	}
	if outcome == nil {
		s.disconnectUser(ctx, userID)
	}
	return outcome
}

func (s *Service) disconnectUser(ctx context.Context, userID uuid.UUID) {
	if s.terminator == nil {
		return
	}
	if err := s.terminator.DisconnectUser(ctx, userID); err != nil {
		slog.Warn("socket disconnect after password change failed",
			"user_id", userID.String(),
			"err", err,
		)
	}
}

// finishChange re-reads the user under the row lock. If password_hash changed
// since the unlocked read, the old password is compared again so a concurrent
// password change cannot keep an old match. Domain failures return a committed
// outcome (inner error is nil); infrastructure errors abort the transaction.
func (s *Service) finishChange(ctx context.Context, userID uuid.UUID, seenHash, oldPassword, newPassword, pendingHash string, match bool) (outcome error, err error) {
	current, err := s.users.GetByIDForUpdate(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return err, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lock user: %w", err)
	}
	now := s.now()
	passwordMatches := match
	if current.PasswordHash != seenHash {
		passwordMatches, err = s.hasher.Compare(current.PasswordHash, oldPassword)
		if err != nil {
			return nil, fmt.Errorf("compare password: %w", err)
		}
		pendingHash = ""
	}
	if current.IsLocked(now) {
		return ErrCurrentPasswordInvalid, nil
	}
	if !passwordMatches {
		current.RegisterLoginFailure(now, s.policy.FailureThreshold, s.policy.LockDuration)
		if err := s.users.Update(ctx, current); err != nil {
			return nil, fmt.Errorf("record password failure: %w", err)
		}
		return ErrCurrentPasswordInvalid, nil
	}
	if pendingHash == "" {
		pendingHash, err = s.hasher.Hash(newPassword)
		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}
	}
	if current.Status != user.StatusActive {
		return ErrAccountNotActive, nil
	}
	if samePassword(oldPassword, newPassword) {
		return domain.ErrInvalidPassword, nil
	}
	if err := current.SetPasswordHash(pendingHash, userID, now); err != nil {
		return nil, err
	}
	if err := s.users.Update(ctx, current); err != nil {
		return nil, fmt.Errorf("update password: %w", err)
	}
	if err := s.sessions.RevokeAllByUserID(ctx, current.ID, now); err != nil {
		return nil, fmt.Errorf("revoke sessions: %w", err)
	}
	return nil, nil
}

func (s *Service) validatePassword(password string) error {
	if password == "" || len(password) > s.policy.MaxPasswordLength {
		return domain.ErrInvalidPassword
	}
	return nil
}

func samePassword(oldPassword, newPassword string) bool {
	return subtle.ConstantTimeCompare([]byte(oldPassword), []byte(newPassword)) == 1
}
