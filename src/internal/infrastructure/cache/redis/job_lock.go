package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const jobLockKeyPrefix = "job:lock:"

var releaseIfOwner = goredis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0
`)

// JobLock is a Redis-backed implementation of port.Lock.
type JobLock struct {
	redis *goredis.Client
}

func NewJobLock(c *Client) *JobLock {
	return &JobLock{redis: c.inner}
}

func (l *JobLock) Acquire(ctx context.Context, key, owner string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		return false, fmt.Errorf("job lock: ttl must be positive")
	}
	acquired, err := l.redis.SetNX(ctx, jobLockKeyPrefix+key, owner, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("job lock acquire %s: %w", key, err)
	}
	return acquired, nil
}

func (l *JobLock) Release(ctx context.Context, key, owner string) error {
	if err := releaseIfOwner.Run(ctx, l.redis, []string{jobLockKeyPrefix + key}, owner).Err(); err != nil {
		return fmt.Errorf("job lock release %s: %w", key, err)
	}
	return nil
}
