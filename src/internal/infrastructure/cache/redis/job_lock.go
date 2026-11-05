package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

var releaseIfOwner = goredis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0
`)

// JobLock is a Redis-backed implementation of port.Lock.
type JobLock struct {
	redis     *goredis.Client
	keyPrefix string
}

// NewJobLock uses the process Redis client and configured lock key prefix.
func NewJobLock(c *Client, keyPrefix string) *JobLock {
	return &JobLock{
		redis:     c.inner,
		keyPrefix: strings.TrimSpace(keyPrefix),
	}
}

func (l *JobLock) Acquire(ctx context.Context, key, owner string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		return false, fmt.Errorf("job lock: ttl must be positive")
	}
	if l.keyPrefix == "" {
		return false, fmt.Errorf("job lock: empty key prefix")
	}
	acquired, err := l.redis.SetNX(ctx, l.keyPrefix+key, owner, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("job lock acquire %s: %w", key, err)
	}
	return acquired, nil
}

func (l *JobLock) Release(ctx context.Context, key, owner string) error {
	if l.keyPrefix == "" {
		return fmt.Errorf("job lock: empty key prefix")
	}
	if err := releaseIfOwner.Run(ctx, l.redis, []string{l.keyPrefix + key}, owner).Err(); err != nil {
		return fmt.Errorf("job lock release %s: %w", key, err)
	}
	return nil
}
