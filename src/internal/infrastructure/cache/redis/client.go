package redis

import (
	"context"
	"fmt"
	"strconv"

	goredis "github.com/redis/go-redis/v9"

	"mavlink-device-management-service/internal/config"
)

// Client is the Redis connection used by the process.
type Client struct {
	inner *goredis.Client
}

// Open builds a client and pings it. It does not write business keys.
func Open(cfg *config.Config) (*Client, error) {
	db, err := strconv.Atoi(cfg.Secrets.RedisDB)
	if err != nil {
		return nil, fmt.Errorf("REDIS_DB: %w", err)
	}
	opts := &goredis.Options{
		Addr:         cfg.Secrets.RedisHost + ":" + cfg.Secrets.RedisPort,
		Password:     cfg.Secrets.RedisPassword,
		DB:           db,
		DialTimeout:  cfg.Redis.DialTimeout.Duration(),
		ReadTimeout:  cfg.Redis.ReadTimeout.Duration(),
		WriteTimeout: cfg.Redis.WriteTimeout.Duration(),
		PoolSize:     cfg.Redis.PoolSize,
		MaxRetries:   cfg.Redis.MaxRetries,
	}
	c := goredis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Redis.DialTimeout.Duration())
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return &Client{inner: c}, nil
}

// Close drops the client.
func (c *Client) Close() error {
	if c == nil || c.inner == nil {
		return nil
	}
	return c.inner.Close()
}
