package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/identitycertificate"
)

// IdentityCertificateRepository stores sealed client certificates for identities.
type IdentityCertificateRepository interface {
	Create(ctx context.Context, cert identitycertificate.Certificate, materialEnc []byte, encKeyID string) error
}
