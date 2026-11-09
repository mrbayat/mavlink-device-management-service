package gcscontroller

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	dompresence "mavlink-device-management-service/internal/domain/presence"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

// GCSControllerRepository is the PostgreSQL GCSControllerRepository port.
type GCSControllerRepository struct {
	pool *pg.Pool
}

// NewGCSControllerRepository uses the single existing pool.
func NewGCSControllerRepository(pool *pg.Pool) *GCSControllerRepository {
	return &GCSControllerRepository{pool: pool}
}

// Create inserts one GCS Controller with sealed certificate material.
func (r *GCSControllerRepository) Create(ctx context.Context, controller domgcscontroller.Controller, materialEnc []byte, encKeyID string) error {
	_, err := r.pool.Exec(ctx, sqlGCSControllerInsert,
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
	if pg.IsUniqueViolation(err) {
		return domain.ErrGCSControllerConflict
	}
	return err
}

// Update stores field edits, activate/deactivate, or soft-delete. Sealed material is untouched.
func (r *GCSControllerRepository) Update(ctx context.Context, controller domgcscontroller.Controller) error {
	tag, err := r.pool.Exec(ctx, sqlGCSControllerUpdate,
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
func (r *GCSControllerRepository) Get(ctx context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	got, err := scanGCSController(r.pool.QueryRow(ctx, sqlGCSControllerGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domgcscontroller.Controller{}, domain.ErrGCSControllerNotFound
	}
	return got, err
}

// GetMaterial returns one GCS Controller with sealed material bytes, or ErrGCSControllerNotFound.
func (r *GCSControllerRepository) GetMaterial(ctx context.Context, id uuid.UUID) (domgcscontroller.Controller, []byte, string, error) {
	controller, materialEnc, encKeyID, err := scanGCSControllerMaterial(r.pool.QueryRow(ctx, sqlGCSControllerGetMaterial, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domgcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
	}
	return controller, materialEnc, encKeyID, err
}

// List returns a page with presence status, online-first then created_at/id, and the total matching row count.
func (r *GCSControllerRepository) List(ctx context.Context, filter domgcscontroller.ListFilter) ([]domgcscontroller.Controller, int, error) {
	where, filterArgs := gcsControllerListWhere(filter)
	count, err := pg.QueryCount(ctx, r.pool,
		"SELECT COUNT(*) FROM gcs_controllers LEFT JOIN presence_endpoint_status pes ON pes.endpoint_id = gcs_controllers.id AND pes.endpoint_type = 'gcs_controller' WHERE gcs_controllers.deleted_at IS NULL"+where,
		filterArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	q, args := gcsControllerListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domgcscontroller.Controller, error) {
		return scanGCSControllerWithPresence(row)
	})
	return items, count, err
}

// ListAll returns every non-deleted GCS Controller ordered by id for policy snapshots.
func (r *GCSControllerRepository) ListAll(ctx context.Context) ([]domgcscontroller.Controller, error) {
	rows, err := r.pool.Query(ctx, sqlGCSControllerListAll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domgcscontroller.Controller, error) {
		return scanGCSController(row)
	})
}

func gcsControllerListWhere(filter domgcscontroller.ListFilter) (string, []any) {
	var b strings.Builder
	args := make([]any, 0, 6)
	n := 1
	and := func(cond string, v any) {
		b.WriteString(" AND ")
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.Status != "" {
		and("gcs_controllers.status = $%d", string(filter.Status))
	}
	if filter.DisplayName != "" {
		and(`gcs_controllers.display_name LIKE $%d ESCAPE '\'`, pg.LikeContains(filter.DisplayName))
	}
	if filter.IdentifierID > 0 {
		and("gcs_controllers.identifier_id = $%d", filter.IdentifierID)
	}
	if filter.Online != nil {
		if *filter.Online {
			and("pes.online = $%d", true)
		} else {
			and("COALESCE(pes.online, FALSE) = $%d", false)
		}
	}
	return b.String(), args
}

func gcsControllerListQuery(filter domgcscontroller.ListFilter) (string, []any) {
	where, filterArgs := gcsControllerListWhere(filter)
	n := len(filterArgs)
	q := sqlGCSControllerListWithPresence + where + fmt.Sprintf(
		" ORDER BY COALESCE(pes.online, FALSE) DESC, gcs_controllers.created_at ASC, gcs_controllers.id ASC LIMIT $%d OFFSET $%d",
		n+1, n+2,
	)
	args := append(append([]any{}, filterArgs...), filter.Limit, filter.Offset)
	return q, args
}

func scanGCSController(row pg.RowScanner) (domgcscontroller.Controller, error) {
	var controller domgcscontroller.Controller
	if err := row.Scan(
		&controller.ID, &controller.IdentifierID, &controller.DisplayName, &controller.Description,
		&controller.IP, &controller.Port, &controller.Status,
		&controller.Fingerprint, &controller.NotBefore, &controller.NotAfter,
		&controller.CreatedAt, &controller.UpdatedAt, &controller.DeactivatedAt, &controller.DeletedAt,
		&controller.CreatedBy, &controller.UpdatedBy, &controller.DeactivatedBy, &controller.DeletedBy,
	); err != nil {
		return domgcscontroller.Controller{}, err
	}
	return controller, nil
}

func scanGCSControllerWithPresence(row pg.RowScanner) (domgcscontroller.Controller, error) {
	var (
		controller           domgcscontroller.Controller
		online               bool
		currentSessionID     *uuid.UUID
		routerInstanceID     *uuid.UUID
		lastConnectedAt      *time.Time
		lastDisconnectedAt   *time.Time
		lastDisconnectReason *string
		presenceUpdatedAt    *time.Time
	)
	if err := row.Scan(
		&controller.ID, &controller.IdentifierID, &controller.DisplayName, &controller.Description,
		&controller.IP, &controller.Port, &controller.Status,
		&controller.Fingerprint, &controller.NotBefore, &controller.NotAfter,
		&controller.CreatedAt, &controller.UpdatedAt, &controller.DeactivatedAt, &controller.DeletedAt,
		&controller.CreatedBy, &controller.UpdatedBy, &controller.DeactivatedBy, &controller.DeletedBy,
		&online,
		&currentSessionID,
		&routerInstanceID,
		&lastConnectedAt,
		&lastDisconnectedAt,
		&lastDisconnectReason,
		&presenceUpdatedAt,
	); err != nil {
		return domgcscontroller.Controller{}, err
	}
	st := &dompresence.EndpointStatus{
		EndpointType:         dompresence.TypeGCSController,
		EndpointID:           controller.ID,
		Online:               online,
		CurrentSessionID:     currentSessionID,
		RouterInstanceID:     routerInstanceID,
		LastConnectedAt:      lastConnectedAt,
		LastDisconnectedAt:   lastDisconnectedAt,
		LastDisconnectReason: lastDisconnectReason,
	}
	if presenceUpdatedAt != nil {
		st.UpdatedAt = presenceUpdatedAt.UTC()
	}
	controller.Presence = st
	return controller, nil
}

func scanGCSControllerMaterial(row pg.RowScanner) (domgcscontroller.Controller, []byte, string, error) {
	var controller domgcscontroller.Controller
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
		return domgcscontroller.Controller{}, nil, "", err
	}
	return controller, materialEnc, encKeyID, nil
}
