package identity

import (
	"context"
	"strings"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	ident "mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/identitycertificate"
	"mavlink-device-management-service/internal/domain/outbox"
	"mavlink-device-management-service/internal/domain/port"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

// ListInput is one page of identities plus optional search fields.
type ListInput struct {
	Limit       int
	Page        int
	Role        string
	Status      string
	DisplayName string
}

// ClientIssuer mints client certificates signed by the ops CA.
type ClientIssuer interface {
	IssueClient(caCertPEM, caKeyPEM, id, role string) (appcert.IssuedClient, error)
}

// CASource loads decrypted system settings CA material.
type CASource interface {
	GetMaterial(ctx context.Context) (domsettings.Settings, error)
}

// MaterialCipher seals identity certificate PEM material.
type MaterialCipher interface {
	KeyID() string
	Encrypt(plaintext, aad []byte) ([]byte, error)
}

// Service runs identity use cases against the phase-11 repository port.
type Service struct {
	repo     port.IdentityRepository
	grants   port.GrantRepository
	certs    port.IdentityCertificateRepository
	settings CASource
	issuer   ClientIssuer
	cipher   MaterialCipher
	tx       port.Tx
	outbox   port.OutboxRepository
	cfg      config.OutboxConfig
}

// NewService wires the repositories and optional outbox supplied by composition.
func NewService(
	repo port.IdentityRepository,
	grants port.GrantRepository,
	certs port.IdentityCertificateRepository,
	settings CASource,
	issuer ClientIssuer,
	cipher MaterialCipher,
	tx port.Tx,
	events port.OutboxRepository,
	cfg config.OutboxConfig,
) *Service {
	return &Service{
		repo:     repo,
		grants:   grants,
		certs:    certs,
		settings: settings,
		issuer:   issuer,
		cipher:   cipher,
		tx:       tx,
		outbox:   events,
		cfg:      cfg,
	}
}

// Create builds an active identity, issues a client certificate, and stores both in one transaction.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, role ident.Role, displayName, description string) (ident.Identity, error) {
	id, err := ident.New(role, displayName, description, actor)
	if err != nil {
		return ident.Identity{}, err
	}
	issued, err := s.issueClient(ctx, id)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := id.SetFingerprint(actor, issued.Fingerprint); err != nil {
		return ident.Identity{}, err
	}
	cert, materialEnc, err := s.sealedCertificate(id.ID, issued)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := s.runTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, id); err != nil {
			return err
		}
		if err := s.certs.Create(ctx, cert, materialEnc, s.cipher.KeyID()); err != nil {
			return err
		}
		return s.saveOutbox(ctx, outbox.IdentityCreated, actor, id)
	}); err != nil {
		return ident.Identity{}, err
	}
	return id, nil
}

func (s *Service) issueClient(ctx context.Context, id ident.Identity) (appcert.IssuedClient, error) {
	settings, err := s.settings.GetMaterial(ctx)
	if err != nil {
		return appcert.IssuedClient{}, err
	}
	certRole, err := clientCertRole(id.Role)
	if err != nil {
		return appcert.IssuedClient{}, err
	}
	return s.issuer.IssueClient(
		settings.CA.Certificate,
		settings.CA.PrivateKey,
		id.ID.String(),
		certRole,
	)
}

func (s *Service) sealedCertificate(identityID uuid.UUID, issued appcert.IssuedClient) (identitycertificate.Certificate, []byte, error) {
	cert, err := identitycertificate.New(
		identityID,
		issued.Certificate,
		issued.PrivateKey,
		issued.Fingerprint,
		issued.NotBefore,
		issued.NotAfter,
	)
	if err != nil {
		return identitycertificate.Certificate{}, nil, err
	}
	plain, err := cert.MaterialSealJSON()
	if err != nil {
		return identitycertificate.Certificate{}, nil, err
	}
	materialEnc, err := s.cipher.Encrypt(plain, appcrypto.IdentityCertificateAAD)
	if err != nil {
		return identitycertificate.Certificate{}, nil, err
	}
	return cert, materialEnc, nil
}

func clientCertRole(role ident.Role) (string, error) {
	switch role {
	case ident.RoleDevice:
		return appcert.RoleDevice, nil
	case ident.RoleGCS:
		return appcert.RoleGCS, nil
	default:
		return "", domain.ErrInvalidRole
	}
}

// Get returns one identity by id.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (ident.Identity, error) {
	return s.repo.Get(ctx, id)
}

// List returns one page of identities. page is 1-based; the repository still uses a row skip.
func (s *Service) List(ctx context.Context, in ListInput) ([]ident.Identity, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, filter)
}

func listFilter(in ListInput) (ident.ListFilter, error) {
	role := ident.Role(strings.TrimSpace(in.Role))
	if role != "" && role != ident.RoleDevice && role != ident.RoleGCS {
		return ident.ListFilter{}, domain.ErrInvalidRole
	}
	status := ident.Status(strings.TrimSpace(in.Status))
	if status != "" && status != ident.StatusActive && status != ident.StatusInactive {
		return ident.ListFilter{}, domain.ErrInvalidStatus
	}
	return ident.ListFilter{
		Role:        role,
		Status:      status,
		DisplayName: strings.TrimSpace(in.DisplayName),
		Limit:       in.Limit,
		Offset:      (in.Page - 1) * in.Limit,
	}, nil
}

// Deactivate marks an existing identity inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (ident.Identity, error) {
	return s.apply(ctx, actor, id, outbox.IdentityDeactivated, func(got *ident.Identity) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing identity active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (ident.Identity, error) {
	return s.apply(ctx, actor, id, outbox.IdentityActivated, func(got *ident.Identity) error {
		return got.Activate(actor)
	})
}

// SetFingerprint stores or replaces the identity fingerprint.
func (s *Service) SetFingerprint(ctx context.Context, actor, id uuid.UUID, fingerprint string) (ident.Identity, error) {
	return s.apply(ctx, actor, id, outbox.IdentityFingerprintSet, func(got *ident.Identity) error {
		return got.SetFingerprint(actor, fingerprint)
	})
}

// Delete permanently removes an identity when no grant references it.
func (s *Service) Delete(ctx context.Context, actor, id uuid.UUID) error {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.write(ctx, func(ctx context.Context) error {
		exists, err := s.grants.ExistsByIdentity(ctx, id)
		if err != nil {
			return err
		}
		if exists {
			return domain.ErrIdentityHasGrants
		}
		return s.repo.Delete(ctx, id)
	}, outbox.IdentityDeleted, actor, got)
}

func (s *Service) apply(ctx context.Context, actor, id uuid.UUID, eventType string, fn func(*ident.Identity) error) (ident.Identity, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := fn(&got); err != nil {
		return ident.Identity{}, err
	}
	if err := s.write(ctx, func(ctx context.Context) error {
		return s.repo.Update(ctx, got)
	}, eventType, actor, got); err != nil {
		return ident.Identity{}, err
	}
	return got, nil
}

func (s *Service) write(ctx context.Context, mutate func(context.Context) error, eventType string, actor uuid.UUID, id ident.Identity) error {
	fn := func(ctx context.Context) error {
		if err := mutate(ctx); err != nil {
			return err
		}
		return s.saveOutbox(ctx, eventType, actor, id)
	}
	if s.cfg.Enabled && s.tx != nil {
		return s.tx.WithTx(ctx, fn)
	}
	return fn(ctx)
}

func (s *Service) saveOutbox(ctx context.Context, eventType string, actor uuid.UUID, id ident.Identity) error {
	if !s.cfg.Enabled || s.outbox == nil {
		return nil
	}
	ev, err := outbox.FromIdentity(eventType, s.cfg.EventVersion, id, actor)
	if err != nil {
		return err
	}
	return s.outbox.Save(ctx, ev)
}

func (s *Service) runTx(ctx context.Context, fn func(context.Context) error) error {
	if s.tx != nil {
		return s.tx.WithTx(ctx, fn)
	}
	return fn(ctx)
}
