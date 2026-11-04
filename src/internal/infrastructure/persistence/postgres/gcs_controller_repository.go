package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/gcscontroller"
)

// GCSControllerRepository is the PostgreSQL GCSControllerRepository port.
type GCSControllerRepository struct {
	pool *Pool
}

// NewGCSControllerRepository uses the single existing pool.
func NewGCSControllerRepository(pool *Pool) *GCSControllerRepository {
	return &GCSControllerRepository{pool: pool}
}

// Create inserts one GCS Controller with sealed certificate material.
func (r *GCSControllerRepository) Create(ctx context.Context, controller gcscontroller.Controller, materialEnc []byte, encKeyID string) error {
	_, err := r.pool.exec(ctx, sqlGCSControllerInsert,
		controller.ID,
		controller.IdentifierID,
		controller.DisplayName,
		controller.Description,
		controller.IP,
		controller.Port,
		string(controller.Status),
		materialEnc,
		encKeyID,
		controller.Fingerprint,
		controller.NotBefore,
		controller.NotAfter,
		controller.CreatedAt,
		controller.UpdatedAt,
		controller.DeactivatedAt,
		controller.DeletedAt,
		controller.CreatedBy,
		controller.UpdatedBy,
		controller.DeactivatedBy,
		controller.DeletedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrGCSControllerConflict
	}
	return err
}

// Update stores field edits, activate/deactivate, or soft-delete. Sealed material is untouched.
func (r *GCSControllerRepository) Update(ctx context.Context, controller gcscontroller.Controller) error {
	tag, err := r.pool.exec(ctx, sqlGCSControllerUpdate,
		controller.ID,
		controller.DisplayName,
		controller.Description,
		controller.IP,
		controller.Port,
		string(controller.Status),
		controller.UpdatedAt,
		controller.DeactivatedAt,
		controller.DeletedAt,
		controller.UpdatedBy,
		controller.DeactivatedBy,
		controller.DeletedBy,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrGCSControllerNotFound
	}
	return nil
}

// Get returns one GCS Controller without sealed material, or ErrGCSControllerNotFound.
func (r *GCSControllerRepository) Get(ctx context.Context, id uuid.UUID) (gcscontroller.Controller, error) {
	got, err := scanGCSController(r.pool.queryRow(ctx, sqlGCSControllerGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return gcscontroller.Controller{}, domain.ErrGCSControllerNotFound
	}
	return got, err
}

// GetMaterial returns one GCS Controller with sealed material bytes, or ErrGCSControllerNotFound.
func (r *GCSControllerRepository) GetMaterial(ctx context.Context, id uuid.UUID) (gcscontroller.Controller, []byte, string, error) {
	controller, materialEnc, encKeyID, err := scanGCSControllerMaterial(r.pool.queryRow(ctx, sqlGCSControllerGetMaterial, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return gcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
	}
	return controller, materialEnc, encKeyID, err
}

// List returns a page ordered by created_at then id. Sealed material is not loaded.
func (r *GCSControllerRepository) List(ctx context.Context, filter gcscontroller.ListFilter) ([]gcscontroller.Controller, error) {
	q, args := gcsControllerListQuery(filter)
	rows, err := r.pool.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (gcscontroller.Controller, error) {
		return scanGCSController(row)
	})
}

// ListAll returns every non-deleted GCS Controller ordered by id for policy snapshots.
func (r *GCSControllerRepository) ListAll(ctx context.Context) ([]gcscontroller.Controller, error) {
	rows, err := r.pool.query(ctx, sqlGCSControllerListAll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (gcscontroller.Controller, error) {
		return scanGCSController(row)
	})
}

func gcsControllerListQuery(filter gcscontroller.ListFilter) (string, []any) {
	var b strings.Builder
	b.WriteString(sqlGCSControllerList)
	args := make([]any, 0, 5)
	n := 1
	and := func(cond string, v any) {
		b.WriteString(" AND ")
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.Status != "" {
		and("status = $%d", string(filter.Status))
	}
	if filter.DisplayName != "" {
		and(`display_name LIKE $%d ESCAPE '\'`, likeContains(filter.DisplayName))
	}
	if filter.IdentifierID > 0 {
		and("identifier_id = $%d", filter.IdentifierID)
	}
	fmt.Fprintf(&b, " ORDER BY created_at ASC, id ASC LIMIT $%d OFFSET $%d", n, n+1)
	args = append(args, filter.Limit, filter.Offset)
	return b.String(), args
}

func scanGCSController(row rowScanner) (gcscontroller.Controller, error) {
	var controller gcscontroller.Controller
	if err := row.Scan(
		&controller.ID, &controller.IdentifierID, &controller.DisplayName, &controller.Description,
		&controller.IP, &controller.Port, &controller.Status,
		&controller.Fingerprint, &controller.NotBefore, &controller.NotAfter,
		&controller.CreatedAt, &controller.UpdatedAt, &controller.DeactivatedAt, &controller.DeletedAt,
		&controller.CreatedBy, &controller.UpdatedBy, &controller.DeactivatedBy, &controller.DeletedBy,
	); err != nil {
		return gcscontroller.Controller{}, err
	}
	return controller, nil
}

func scanGCSControllerMaterial(row rowScanner) (gcscontroller.Controller, []byte, string, error) {
	var controller gcscontroller.Controller
	var materialEnc []byte
	var encKeyID string
	if err := row.Scan(
		&controller.ID, &controller.IdentifierID, &controller.DisplayName, &controller.Description,
		&controller.IP, &controller.Port, &controller.Status,
		&controller.Fingerprint, &controller.NotBefore, &controller.NotAfter,
		&controller.CreatedAt, &controller.UpdatedAt, &controller.DeactivatedAt, &controller.DeletedAt,
		&controller.CreatedBy, &controller.UpdatedBy, &controller.DeactivatedBy, &controller.DeletedBy,
		&materialEnc, &encKeyID,
	); err != nil {
		return gcscontroller.Controller{}, nil, "", err
	}
	return controller, materialEnc, encKeyID, nil
}
