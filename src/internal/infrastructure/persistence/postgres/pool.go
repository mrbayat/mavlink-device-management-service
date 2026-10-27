package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"mavlink-device-management-service/internal/config"
)

// Pool is a single PostgreSQL connection pool.
type Pool struct {
	inner *pgxpool.Pool
}

// Open builds one pool and pings it. It does not create tables.
func Open(cfg *config.Config) (*Pool, error) {
	pc, err := pgxpool.ParseConfig(fmt.Sprintf(
		"host=%s port=%s dbname=%s sslmode=%s user=%s",
		cfg.Secrets.PostgresHost,
		cfg.Secrets.PostgresPort,
		cfg.Postgres.Database,
		cfg.Postgres.SSLMode,
		cfg.Secrets.PostgresUser,
	))
	if err != nil {
		return nil, err
	}
	pc.ConnConfig.Password = cfg.Secrets.PostgresPassword
	pc.ConnConfig.ConnectTimeout = cfg.Postgres.ConnectTimeout.Duration()
	pc.MaxConns = int32(cfg.Postgres.MaxConns)
	pc.MinConns = int32(cfg.Postgres.MinConns)
	pc.MaxConnLifetime = cfg.Postgres.MaxConnLifetime.Duration()
	pc.MaxConnIdleTime = cfg.Postgres.MaxConnIdleTime.Duration()
	pc.HealthCheckPeriod = cfg.Postgres.HealthCheckPeriod.Duration()
	if pc.ConnConfig.RuntimeParams == nil {
		pc.ConnConfig.RuntimeParams = map[string]string{}
	}
	pc.ConnConfig.RuntimeParams["application_name"] = cfg.Postgres.ApplicationName

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Postgres.ConnectTimeout.Duration())
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Pool{inner: pool}, nil
}

// Ping checks the pool.
func (p *Pool) Ping(ctx context.Context) error {
	if p == nil || p.inner == nil {
		return fmt.Errorf("postgres: pool is closed")
	}
	return p.inner.Ping(ctx)
}

// Close drops the pool.
func (p *Pool) Close() {
	if p != nil && p.inner != nil {
		p.inner.Close()
	}
}

func (p *Pool) exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return p.inner.Exec(ctx, sql, args...)
}

func (p *Pool) query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return p.inner.Query(ctx, sql, args...)
}

func (p *Pool) queryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return p.inner.QueryRow(ctx, sql, args...)
}
