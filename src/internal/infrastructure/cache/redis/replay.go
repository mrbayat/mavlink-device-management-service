package redis

import (
	"context"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	"mavlink-device-management-service/internal/domain/refreshtoken"
)

// ReplayCache is the fast path for a successor refresh JWT. The superseded
// Postgres row remains the source of truth, so a cache miss is not fatal.
type ReplayCache struct {
	redis *goredis.Client
}

// NewReplayCache uses the process Redis client. The stored value is the compact JWT.
func NewReplayCache(client *Client) *ReplayCache {
	return &ReplayCache{redis: client.inner}
}

func (c *ReplayCache) Save(ctx context.Context, jti uuid.UUID, refreshToken string, ttl time.Duration) error {
	return c.redis.Set(ctx, refreshtoken.ReplayCacheKey(jti), refreshToken, ttl).Err()
}

// Get reads without deleting. Consuming the key would break the retries this
// cache exists to absorb.
func (c *ReplayCache) Get(ctx context.Context, jti uuid.UUID) (string, bool, error) {
	raw, err := c.redis.Get(ctx, refreshtoken.ReplayCacheKey(jti)).Result()
	if err == goredis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if raw == "" {
		return "", false, nil
	}
	return raw, true, nil
}
