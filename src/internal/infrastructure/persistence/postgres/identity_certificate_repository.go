package postgres

import (
	"context"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identitycertificate"
)

// IdentityCertificateRepository persists sealed identity certificates.
type IdentityCertificateRepository struct {
	pool *Pool
}

// NewIdentityCertificateRepository uses the shared pool.
func NewIdentityCertificateRepository(pool *Pool) *IdentityCertificateRepository {
	return &IdentityCertificateRepository{pool: pool}
}

// Create inserts one sealed identity certificate row.
func (r *IdentityCertificateRepository) Create(ctx context.Context, cert identitycertificate.Certificate, materialEnc []byte, encKeyID string) error {
	_, err := r.pool.exec(ctx, sqlIdentityCertificateInsert,
		cert.ID,
		cert.IdentityID,
		materialEnc,
		encKeyID,
		cert.Fingerprint,
		cert.NotBefore,
		cert.NotAfter,
		cert.CreatedAt,
		cert.UpdatedAt,
	)
	if isUniqueViolation(err) {
		return domain.ErrIdentityCertificateConflict
	}
	return err
}
