package userpresence

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// CounterStore is the Redis-backed live socket counter + throttle.
type CounterStore interface {
	Incr(ctx context.Context, userID uuid.UUID) (int64, error)
	Decr(ctx context.Context, userID uuid.UUID) (int64, error)
	RefreshTTL(ctx context.Context, userID uuid.UUID) (bool, error)
	Get(ctx context.Context, userID uuid.UUID) (int64, error)
	TryMarkActivityTouch(ctx context.Context, userID uuid.UUID) (bool, error)
}

// PresenceWriter persists Postgres presence mirror + activity touch.
type PresenceWriter interface {
	TouchLastActivity(ctx context.Context, id uuid.UUID, at time.Time) error
	SetPresence(ctx context.Context, id uuid.UUID, online bool, at time.Time) error
}

// Service coordinates operator socket presence (best-effort; never panics callers).
type Service struct {
	store CounterStore
	users PresenceWriter
	now   func() time.Time
}

// NewService wires Redis presence and Postgres online/activity writers.
func NewService(store CounterStore, users PresenceWriter) *Service {
	return &Service{
		store: store,
		users: users,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// OnSocketConnected increments the live counter; first socket mirrors online + activity.
func (s *Service) OnSocketConnected(ctx context.Context, userID uuid.UUID) {
	if s == nil || userID == uuid.Nil || s.store == nil {
		return
	}
	n, err := s.store.Incr(ctx, userID)
	if err != nil {
		slog.Warn("user presence connect failed", "user_id", userID.String(), "err", err)
		return
	}
	if n == 1 {
		s.setPresence(ctx, userID, true)
		s.markTouchThrottle(ctx, userID)
	}
}

// OnSocketDisconnected decrements the counter; last socket mirrors offline + activity.
func (s *Service) OnSocketDisconnected(ctx context.Context, userID uuid.UUID) {
	if s == nil || userID == uuid.Nil || s.store == nil {
		return
	}
	n, err := s.store.Decr(ctx, userID)
	if err != nil {
		slog.Warn("user presence disconnect failed", "user_id", userID.String(), "err", err)
		return
	}
	if n == 0 {
		s.setPresence(ctx, userID, false)
		s.markTouchThrottle(ctx, userID)
	}
}

// OnSocketHeartbeat refreshes Redis TTL (repairs missing key) and throttles activity touch.
// Never updates the Postgres online boolean except during local key repair.
func (s *Service) OnSocketHeartbeat(ctx context.Context, userID uuid.UUID) {
	if s == nil || userID == uuid.Nil || s.store == nil {
		return
	}
	ok, err := s.store.RefreshTTL(ctx, userID)
	if err != nil {
		slog.Warn("user presence heartbeat ttl failed", "user_id", userID.String(), "err", err)
	} else if !ok {
		s.repairMissingCounter(ctx, userID)
	}
	marked, err := s.store.TryMarkActivityTouch(ctx, userID)
	if err != nil {
		slog.Warn("user presence heartbeat throttle failed", "user_id", userID.String(), "err", err)
		return
	}
	if marked {
		s.touch(ctx, userID)
	}
}

// IsOnline reports whether the Redis counter is positive (live sockets).
func (s *Service) IsOnline(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s == nil || s.store == nil || userID == uuid.Nil {
		return false, nil
	}
	n, err := s.store.Get(ctx, userID)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Service) repairMissingCounter(ctx context.Context, userID uuid.UUID) {
	n, err := s.store.Incr(ctx, userID)
	if err != nil {
		slog.Warn("user presence heartbeat repair failed", "user_id", userID.String(), "err", err)
		return
	}
	if n == 1 {
		s.setPresence(ctx, userID, true)
		s.markTouchThrottle(ctx, userID)
	}
}

func (s *Service) setPresence(ctx context.Context, userID uuid.UUID, online bool) {
	if s.users == nil {
		return
	}
	if err := s.users.SetPresence(ctx, userID, online, s.now()); err != nil {
		slog.Warn("user presence set failed", "user_id", userID.String(), "online", online, "err", err)
	}
}

func (s *Service) touch(ctx context.Context, userID uuid.UUID) {
	if s.users == nil {
		return
	}
	if err := s.users.TouchLastActivity(ctx, userID, s.now()); err != nil {
		slog.Warn("user presence touch activity failed", "user_id", userID.String(), "err", err)
	}
}

func (s *Service) markTouchThrottle(ctx context.Context, userID uuid.UUID) {
	if _, err := s.store.TryMarkActivityTouch(ctx, userID); err != nil {
		slog.Warn("user presence touch throttle mark failed", "user_id", userID.String(), "err", err)
	}
}
