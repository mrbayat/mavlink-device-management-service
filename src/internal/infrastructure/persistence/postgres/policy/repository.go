package policy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	dompolicy "mavlink-device-management-service/internal/domain/policy"
)

// PolicyRepository persists router_policy_publications on the pool or current transaction.
type PolicyRepository struct {
	pool *pg.Pool
}

// NewPolicyRepository uses the single existing pool.
func NewPolicyRepository(pool *pg.Pool) *PolicyRepository {
	return &PolicyRepository{pool: pool}
}

// Create inserts one pending publication, including published_by when set.
func (r *PolicyRepository) Create(ctx context.Context, p dompolicy.Publication) error {
	snap, err := json.Marshal(p.Message)
	if err != nil {
		return fmt.Errorf("policy snapshot: %w", err)
	}
	_, err = r.pool.Exec(ctx, sqlPolicyInsert,
		p.ID,
		p.Revision,
		p.PublishedBy,
		p.PublishedAt.UTC(),
		snap,
		p.Status,
		p.CreatedAt.UTC(),
		p.UpdatedAt.UTC(),
	)
	return err
}

// Get returns one row including the stored snapshot JSON, or ErrPublicationNotFound.
func (r *PolicyRepository) Get(ctx context.Context, id uuid.UUID) (dompolicy.Publication, error) {
	got, err := scanPublicationDetail(r.pool.QueryRow(ctx, sqlPolicyGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return dompolicy.Publication{}, domain.ErrPublicationNotFound
	}
	return got, err
}

// List returns a page ordered by revision then id, both descending, and the total matching row count.
// It does not read snapshot.
func (r *PolicyRepository) List(ctx context.Context, filter dompolicy.ListFilter) ([]dompolicy.Publication, int, error) {
	where, filterArgs := policyListWhere(filter)
	count, err := pg.QueryCount(ctx, r.pool, "SELECT COUNT(*) FROM router_policy_publications"+where, filterArgs...)
	if err != nil {
		return nil, 0, err
	}
	q, args := policyListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dompolicy.Publication, error) {
		return scanPublication(row)
	})
	return items, count, err
}

func policyListWhere(filter dompolicy.ListFilter) (string, []any) {
	conds := make([]string, 0, 2)
	args := make([]any, 0, 4)
	eq := func(col string, v any) {
		args = append(args, v)
		conds = append(conds, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if filter.Revision > 0 {
		eq("revision", filter.Revision)
	}
	if filter.Status != "" {
		eq("status", filter.Status)
	}
	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func policyListQuery(filter dompolicy.ListFilter) (string, []any) {
	where, filterArgs := policyListWhere(filter)
	n := len(filterArgs)
	q := sqlPolicyList + where + fmt.Sprintf(" ORDER BY revision DESC, id DESC LIMIT $%d OFFSET $%d", n+1, n+2)
	args := append(append([]any{}, filterArgs...), filter.Limit, filter.Offset)
	return q, args
}

func scanPublication(row pg.RowScanner) (dompolicy.Publication, error) {
	var p dompolicy.Publication
	if err := row.Scan(
		&p.ID, &p.Revision, &p.PublishedBy, &p.PublishedAt,
		&p.Status, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return dompolicy.Publication{}, err
	}
	return utcPublication(p), nil
}

func scanPublicationDetail(row pg.RowScanner) (dompolicy.Publication, error) {
	var p dompolicy.Publication
	if err := row.Scan(
		&p.ID, &p.Revision, &p.PublishedBy, &p.PublishedAt,
		&p.SnapshotJSON, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return dompolicy.Publication{}, err
	}
	return utcPublication(p), nil
}

func utcPublication(p dompolicy.Publication) dompolicy.Publication {
	p.PublishedAt = p.PublishedAt.UTC()
	p.CreatedAt = p.CreatedAt.UTC()
	p.UpdatedAt = p.UpdatedAt.UTC()
	return p
}

// MarkStatus updates only status. The trigger refreshes updated_at.
func (r *PolicyRepository) MarkStatus(ctx context.Context, id uuid.UUID, status string) error {
	tag, err := r.pool.Exec(ctx, sqlPolicyMarkStatus, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("policy: no rows updated")
	}
	return nil
}
