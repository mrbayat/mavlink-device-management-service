package identifiercounter

import (
	"context"
	"errors"
	"fmt"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"

	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/domain/policy"
)

// IdentifierCounterRepository is the PostgreSQL IdentifierCounterRepository port.
type IdentifierCounterRepository struct {
	pool *pg.Pool
}

var missingCounterErr = map[string]error{
	dmlink.CounterType:        domain.ErrInvalidDMLinkIdentifier,
	gcscontroller.CounterType: domain.ErrInvalidGCSControllerIdentifier,
	policy.CounterType:        domain.ErrInvalidPolicyRevision,
}

// NewIdentifierCounterRepository uses the single existing pool.
func NewIdentifierCounterRepository(pool *pg.Pool) *IdentifierCounterRepository {
	return &IdentifierCounterRepository{pool: pool}
}

// Next locks the counter row and returns the next value.
func (r *IdentifierCounterRepository) Next(ctx context.Context, counterType string) (int64, error) {
	var value int64
	err := r.pool.QueryRow(ctx, sqlIdentifierCounterBump, counterType).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		if mapped, ok := missingCounterErr[counterType]; ok {
			return 0, mapped
		}
		return 0, fmt.Errorf("unknown identifier counter type %q", counterType)
	}
	return value, err
}
