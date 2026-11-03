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
