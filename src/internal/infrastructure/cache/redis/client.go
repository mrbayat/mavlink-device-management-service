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
	opts, err := Options(cfg)
	if err != nil {
		return nil, err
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

// Options builds go-redis options from service config (same host/port/password/DB).
func Options(cfg *config.Config) (*goredis.Options, error) {
	db, err := strconv.Atoi(cfg.Secrets.RedisDB)
	if err != nil {
		return nil, fmt.Errorf("REDIS_DB: %w", err)
	}
	return &goredis.Options{
		Addr:         cfg.Secrets.RedisHost + ":" + cfg.Secrets.RedisPort,
		Password:     cfg.Secrets.RedisPassword,
		DB:           db,
		DialTimeout:  cfg.Redis.DialTimeout.Duration(),
		ReadTimeout:  cfg.Redis.ReadTimeout.Duration(),
		WriteTimeout: cfg.Redis.WriteTimeout.Duration(),
		PoolSize:     cfg.Redis.PoolSize,
		MaxRetries:   cfg.Redis.MaxRetries,
	}, nil
}

// GoRedis returns the underlying go-redis client for adapters that need it.
func (c *Client) GoRedis() *goredis.Client {
	if c == nil {
		return nil
	}
	return c.inner
}

// Close drops the client.
func (c *Client) Close() error {
	if c == nil || c.inner == nil {
		return nil
	}
	return c.inner.Close()
}
