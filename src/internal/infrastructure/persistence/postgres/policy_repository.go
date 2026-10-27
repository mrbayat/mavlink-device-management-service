package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/policy"
)

// PolicyRepository persists router_policy_publications on the pool or current transaction.
type PolicyRepository struct {
	pool *Pool
}

// NewPolicyRepository uses the single existing pool.
func NewPolicyRepository(pool *Pool) *PolicyRepository {
	return &PolicyRepository{pool: pool}
}

// NextRevision locks the counter row and returns the next number.
func (r *PolicyRepository) NextRevision(ctx context.Context) (int64, error) {
	var rev int64
	if err := r.pool.queryRow(ctx, sqlPolicyBumpRevision).Scan(&rev); err != nil {
		return 0, err
	}
	return rev, nil
}

// Create inserts one pending publication. published_by is stored as NULL.
func (r *PolicyRepository) Create(ctx context.Context, p policy.Publication) error {
	snap, err := json.Marshal(p.Message)
	if err != nil {
		return fmt.Errorf("policy snapshot: %w", err)
	}
	_, err = r.pool.exec(ctx, sqlPolicyInsert,
		p.ID,
		p.Revision,
		p.Description,
		p.PublishedAt.UTC(),
		snap,
		p.Status,
		p.CreatedAt.UTC(),
		p.UpdatedAt.UTC(),
	)
	return err
}

// MarkStatus updates only status. The trigger refreshes updated_at.
func (r *PolicyRepository) MarkStatus(ctx context.Context, id uuid.UUID, status string) error {
	tag, err := r.pool.exec(ctx, sqlPolicyMarkStatus, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("policy: no rows updated")
	}
	return nil
}
