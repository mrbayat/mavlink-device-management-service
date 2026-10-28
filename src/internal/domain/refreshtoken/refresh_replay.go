package refreshtoken

import "github.com/google/uuid"

const (
	// RefreshReplayCachePrefix is the Redis key prefix for the refresh replay
	// cache. The key is this prefix plus the presented token's jti. The cache
	// is a fast path for the next phase and is not the source of truth.
	RefreshReplayCachePrefix = "auth:refresh_token:replay:"
)

// ReplayCacheKey returns the Redis key for one presented jti.
func ReplayCacheKey(jti uuid.UUID) string {
	return RefreshReplayCachePrefix + jti.String()
}
