package connection

import "github.com/google/uuid"

const (
	// DownloadTokenCachePrefix is the Redis key prefix for short-lived package download tokens.
	DownloadTokenCachePrefix = "connection:package:download:"
)

// DownloadTokenCacheKey returns the Redis key for one download token.
func DownloadTokenCacheKey(token uuid.UUID) string {
	return DownloadTokenCachePrefix + token.String()
}
