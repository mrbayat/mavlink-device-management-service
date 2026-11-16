package logout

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
)

// ErrSessionNotFound means this caller has no refresh family for the session.
// An already revoked family is not this error: logout can be repeated.
var ErrSessionNotFound = errors.New("session not found")

// SessionTerminator force-disconnects sockets for one auth session.
type SessionTerminator interface {
	DisconnectSession(ctx context.Context, userID, sessionID uuid.UUID) error
}

// Service logs one session out. The caller is already identified.
type Service struct {
	sessions   refreshtoken.FamilyRepository
	tx         port.Tx
	terminator SessionTerminator
	now        func() time.Time
}

// NewService wires one-session logout.
func NewService(sessions refreshtoken.FamilyRepository, tx port.Tx) (*Service, error) {
	if sessions == nil || tx == nil {
		return nil, errors.New("logout dependency is missing")
	}
	return &Service{sessions: sessions, tx: tx, now: func() time.Time { return time.Now().UTC() }}, nil
}

// SetSessionTerminator attaches optional socket force-disconnect after logout.
func (s *Service) SetSessionTerminator(t SessionTerminator) {
	if s != nil {
		s.terminator = t
	}
}

// Logout retires the caller's session. A session that was already logged out
// succeeds again. A session this user never had returns ErrSessionNotFound.
func (s *Service) Logout(ctx context.Context, userID, sessionID uuid.UUID) error {
	if userID == uuid.Nil {
		return domain.ErrInvalidUserID
	}
	if sessionID == uuid.Nil {
		return domain.ErrInvalidSessionID
	}

	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		exists, err := s.sessions.ExistsByUserAndSession(ctx, userID, sessionID)
		if err != nil {
			return fmt.Errorf("read session: %w", err)
		}
		if !exists {
			return ErrSessionNotFound
		}
		if err := s.sessions.RevokeByUserAndSession(ctx, userID, sessionID, s.now()); err != nil {
			return fmt.Errorf("revoke session: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	slog.Info("session logged out", "user_id", userID.String(), "session_id", sessionID.String())
	s.disconnectSession(ctx, userID, sessionID)
	return nil
}

func (s *Service) disconnectSession(ctx context.Context, userID, sessionID uuid.UUID) {
	if s.terminator == nil {
		return
	}
	if err := s.terminator.DisconnectSession(ctx, userID, sessionID); err != nil {
		slog.Warn("socket disconnect after logout failed",
			"user_id", userID.String(),
			"session_id", sessionID.String(),
			"err", err,
		)
	}
}
