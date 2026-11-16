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
	RefreshTTL(ctx context.Context, userID uuid.UUID) error
	Get(ctx context.Context, userID uuid.UUID) (int64, error)
	AreOnline(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error)
	TryMarkActivityTouch(ctx context.Context, userID uuid.UUID) (bool, error)
}

// ActivityToucher persists last_activity_at on users.
type ActivityToucher interface {
	TouchLastActivity(ctx context.Context, id uuid.UUID, at time.Time) error
}

// Service coordinates operator socket presence (best-effort; never panics callers).
type Service struct {
	store  CounterStore
	users  ActivityToucher
	now    func() time.Time
}

// NewService wires Redis presence and Postgres activity touch.
func NewService(store CounterStore, users ActivityToucher) *Service {
	return &Service{
		store: store,
		users: users,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// OnSocketConnected increments the live counter; first socket touches activity.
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
		s.touch(ctx, userID)
		s.markTouchThrottle(ctx, userID)
	}
}

// OnSocketDisconnected decrements the counter; last socket touches activity.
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
		s.touch(ctx, userID)
		s.markTouchThrottle(ctx, userID)
	}
}

// OnSocketHeartbeat refreshes Redis TTL and throttles Postgres activity touch.
func (s *Service) OnSocketHeartbeat(ctx context.Context, userID uuid.UUID) {
	if s == nil || userID == uuid.Nil || s.store == nil {
		return
	}
	if err := s.store.RefreshTTL(ctx, userID); err != nil {
		slog.Warn("user presence heartbeat ttl failed", "user_id", userID.String(), "err", err)
	}
	ok, err := s.store.TryMarkActivityTouch(ctx, userID)
	if err != nil {
		slog.Warn("user presence heartbeat throttle failed", "user_id", userID.String(), "err", err)
		return
	}
	if ok {
		s.touch(ctx, userID)
	}
}

// IsOnline reports whether the user has at least one live socket.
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

// AreOnline returns online flags for each id. Redis failures yield all false + error.
func (s *Service) AreOnline(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := make(map[uuid.UUID]bool, len(userIDs))
	for _, id := range userIDs {
		out[id] = false
	}
	if s == nil || s.store == nil || len(userIDs) == 0 {
		return out, nil
	}
	got, err := s.store.AreOnline(ctx, userIDs)
	if err != nil {
		return out, err
	}
	for id, online := range got {
		out[id] = online
	}
	return out, nil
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
