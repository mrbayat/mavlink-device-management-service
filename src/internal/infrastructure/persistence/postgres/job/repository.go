package job

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	domjob "mavlink-device-management-service/internal/domain/job"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

// Repository reads and reschedules job definitions.
type Repository struct {
	pool *pg.Pool
}

func NewRepository(pool *pg.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ClaimDue(ctx context.Context, now time.Time, limit int) ([]domjob.Job, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, sqlJobClaimDue, now.UTC(), limit)
	if err != nil {
		return nil, fmt.Errorf("jobs claim due: %w", err)
	}
	return scanJobs(rows, "jobs claim due")
}

func (r *Repository) ListUnscheduled(ctx context.Context, limit int) ([]domjob.Job, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, sqlJobListUnscheduled, limit)
	if err != nil {
		return nil, fmt.Errorf("jobs list unscheduled: %w", err)
	}
	return scanJobs(rows, "jobs list unscheduled")
}

func (r *Repository) Reschedule(ctx context.Context, id uuid.UUID, nextRunAt, lastRunAt *time.Time, status domjob.Status) error {
	_, err := r.pool.Exec(ctx, sqlJobReschedule,
		id,
		pg.UTCPtr(nextRunAt),
		pg.UTCPtr(lastRunAt),
		status.String(),
	)
	if err != nil {
		return fmt.Errorf("jobs reschedule %s: %w", id, err)
	}
	return nil
}

func scanJobs(rows pgx.Rows, op string) ([]domjob.Job, error) {
	defer rows.Close()

	var out []domjob.Job
	for rows.Next() {
		var (
			j             domjob.Job
			scheduleType  string
			status        string
			runAt         *time.Time
			cronExpr      string
			targetService string
			targetAction  string
		)
		if err := rows.Scan(
			&j.ID,
			&j.Name,
			&j.Description,
			&targetService,
			&targetAction,
			&scheduleType,
			&cronExpr,
			&runAt,
			&j.Schedule.Timezone,
			&status,
			&j.NextRunAt,
			&j.LastRunAt,
			&j.MaxRetries,
			&j.TimeoutSeconds,
			&j.Payload,
			&j.CreatedAt,
			&j.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s scan: %w", op, err)
		}

		j.Target = domjob.Target{Service: targetService, Action: targetAction}
		j.Status = domjob.Status(status)
		j.Schedule.Type = domjob.ScheduleType(scheduleType)
		j.Schedule.CronExpression = cronExpr
		j.Schedule.RunAt = runAt

		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s rows: %w", op, err)
	}
	return out, nil
}
