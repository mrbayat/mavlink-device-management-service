package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

type RowScanner interface {
	Scan(dest ...any) error
}

func LikeContains(s string) string {
	var b strings.Builder
	b.WriteByte('%')
	for _, r := range s {
		if r == '\\' || r == '%' || r == '_' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('%')
	return b.String()
}

func UTCPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func IsUniqueViolation(err error) bool {
	return isPgCode(err, uniqueViolation)
}

func IsForeignKeyViolation(err error) bool {
	return isPgCode(err, foreignKeyViolation)
}

func isPgCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func NullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// QueryCount runs a scalar COUNT query and returns the total.
func QueryCount(ctx context.Context, pool *Pool, q string, args ...any) (int, error) {
	var n int
	err := pool.QueryRow(ctx, q, args...).Scan(&n)
	return n, err
}
