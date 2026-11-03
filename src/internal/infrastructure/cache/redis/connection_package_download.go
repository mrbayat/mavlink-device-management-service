package redis

import (
	"context"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionPackageDownloadCache maps a short-lived download token to a package id.
type ConnectionPackageDownloadCache struct {
	redis *goredis.Client
}

// NewConnectionPackageDownloadCache uses the process Redis client.
func NewConnectionPackageDownloadCache(client *Client) *ConnectionPackageDownloadCache {
	return &ConnectionPackageDownloadCache{redis: client.inner}
}

// Save stores token → packageID with the configured TTL.
func (c *ConnectionPackageDownloadCache) Save(ctx context.Context, token, packageID uuid.UUID, ttl time.Duration) error {
	return c.redis.Set(ctx, connection.DownloadTokenCacheKey(token), packageID.String(), ttl).Err()
}

// Get reads the package id for a download token without deleting the key.
func (c *ConnectionPackageDownloadCache) Get(ctx context.Context, token uuid.UUID) (uuid.UUID, bool, error) {
	raw, err := c.redis.Get(ctx, connection.DownloadTokenCacheKey(token)).Result()
	if err == goredis.Nil {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	if raw == "" {
		return uuid.Nil, false, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, false, nil
	}
	return id, true, nil
}
