package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
)

// IdentifierCounterRepository is the PostgreSQL IdentifierCounterRepository port.
type IdentifierCounterRepository struct {
	pool *Pool
}

// NewIdentifierCounterRepository uses the single existing pool.
func NewIdentifierCounterRepository(pool *Pool) *IdentifierCounterRepository {
	return &IdentifierCounterRepository{pool: pool}
}

// Next locks the counter row and returns the next value.
func (r *IdentifierCounterRepository) Next(ctx context.Context, counterType string) (int64, error) {
	var value int64
	err := r.pool.queryRow(ctx, sqlIdentifierCounterBump, counterType).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.ErrInvalidDMLinkIdentifier
	}
	return value, err
}
