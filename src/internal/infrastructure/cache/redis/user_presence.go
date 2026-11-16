package redis

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

const activityTouchKeyPrefix = "user:activity_touch:"

var incrWithTTL = goredis.NewScript(`
local n = redis.call("INCR", KEYS[1])
redis.call("EXPIRE", KEYS[1], ARGV[1])
return n
`)

var decrFloorZero = goredis.NewScript(`
if redis.call("EXISTS", KEYS[1]) == 0 then
  return 0
end
local n = redis.call("DECR", KEYS[1])
if n <= 0 then
  redis.call("DEL", KEYS[1])
  return 0
end
redis.call("EXPIRE", KEYS[1], ARGV[1])
return n
`)

// UserPresenceStore tracks live operator socket connection counts in Redis.
type UserPresenceStore struct {
	redis               *goredis.Client
	keyPrefix           string
	ttl                 time.Duration
	activityTouchTTL    time.Duration
}

// NewUserPresenceStore builds a store from the process Redis client.
func NewUserPresenceStore(c *Client, keyPrefix string, ttl, activityTouchInterval time.Duration) *UserPresenceStore {
	return &UserPresenceStore{
		redis:            c.GoRedis(),
		keyPrefix:        strings.TrimSpace(keyPrefix),
		ttl:              ttl,
		activityTouchTTL: activityTouchInterval,
	}
}

func (s *UserPresenceStore) key(userID uuid.UUID) string {
	return s.keyPrefix + userID.String()
}

func (s *UserPresenceStore) touchKey(userID uuid.UUID) string {
	return activityTouchKeyPrefix + userID.String()
}

// Incr bumps the live socket count and sets TTL atomically. Returns the new count.
func (s *UserPresenceStore) Incr(ctx context.Context, userID uuid.UUID) (int64, error) {
	if err := s.validate(); err != nil {
		return 0, err
	}
	ttlSec := int64(s.ttl / time.Second)
	if ttlSec < 1 {
		ttlSec = 1
	}
	raw, err := incrWithTTL.Run(ctx, s.redis, []string{s.key(userID)}, ttlSec).Result()
	if err != nil {
		return 0, fmt.Errorf("user presence incr: %w", err)
	}
	switch v := raw.(type) {
	case int64:
		return v, nil
	default:
		n, convErr := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if convErr != nil {
			return 0, fmt.Errorf("user presence incr: unexpected result %T", raw)
		}
		return n, nil
	}
}

// RefreshTTL extends the presence key TTL. Returns false when the key is missing.
func (s *UserPresenceStore) RefreshTTL(ctx context.Context, userID uuid.UUID) (bool, error) {
	if err := s.validate(); err != nil {
		return false, err
	}
	ok, err := s.redis.Expire(ctx, s.key(userID), s.ttl).Result()
	if err != nil {
		return false, fmt.Errorf("user presence refresh: %w", err)
	}
	return ok, nil
}

// Decr decreases the live socket count with a floor of zero. Returns the new count.
func (s *UserPresenceStore) Decr(ctx context.Context, userID uuid.UUID) (int64, error) {
	if err := s.validate(); err != nil {
		return 0, err
	}
	ttlSec := int64(s.ttl / time.Second)
	if ttlSec < 1 {
		ttlSec = 1
	}
	raw, err := decrFloorZero.Run(ctx, s.redis, []string{s.key(userID)}, ttlSec).Result()
	if err != nil {
		return 0, fmt.Errorf("user presence decr: %w", err)
	}
	switch v := raw.(type) {
	case int64:
		return v, nil
	default:
		n, convErr := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if convErr != nil {
			return 0, fmt.Errorf("user presence decr: unexpected result %T", raw)
		}
		return n, nil
	}
}

// Get returns the live socket count (0 if missing).
func (s *UserPresenceStore) Get(ctx context.Context, userID uuid.UUID) (int64, error) {
	if err := s.validate(); err != nil {
		return 0, err
	}
	n, err := s.redis.Get(ctx, s.key(userID)).Int64()
	if err == goredis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("user presence get: %w", err)
	}
	if n < 0 {
		return 0, nil
	}
	return n, nil
}

// AreOnline reports online status for each id (missing/error keys → false in map).
func (s *UserPresenceStore) AreOnline(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := make(map[uuid.UUID]bool, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	if err := s.validate(); err != nil {
		return nil, err
	}
	keys := make([]string, len(userIDs))
	for i, id := range userIDs {
		keys[i] = s.key(id)
		out[id] = false
	}
	vals, err := s.redis.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("user presence mget: %w", err)
	}
	for i, v := range vals {
		if v == nil {
			continue
		}
		n, convErr := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if convErr == nil && n > 0 {
			out[userIDs[i]] = true
		}
	}
	return out, nil
}

// TryMarkActivityTouch sets a short-lived throttle key. true means caller should touch Postgres.
func (s *UserPresenceStore) TryMarkActivityTouch(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s.activityTouchTTL <= 0 {
		return true, nil
	}
	if s.redis == nil {
		return false, fmt.Errorf("user presence: nil redis")
	}
	ok, err := s.redis.SetNX(ctx, s.touchKey(userID), "1", s.activityTouchTTL).Result()
	if err != nil {
		return false, fmt.Errorf("user presence touch throttle: %w", err)
	}
	return ok, nil
}

func (s *UserPresenceStore) validate() error {
	if s == nil || s.redis == nil {
		return fmt.Errorf("user presence: nil store")
	}
	if s.keyPrefix == "" {
		return fmt.Errorf("user presence: empty key prefix")
	}
	if s.ttl <= 0 {
		return fmt.Errorf("user presence: ttl must be positive")
	}
	return nil
}
