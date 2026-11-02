package dmlink

import (
	"context"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/domain/port"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

// ClientIssuer mints client certificates signed by the ops CA.
type ClientIssuer interface {
	IssueClient(caCertPEM, caKeyPEM, id, role string) (appcert.IssuedClient, error)
}

// CASource loads decrypted system settings CA material.
type CASource interface {
	GetMaterial(ctx context.Context) (domsettings.Settings, error)
}

// MaterialCipher seals DM Link certificate PEM material.
type MaterialCipher interface {
	KeyID() string
	Encrypt(plaintext, aad []byte) ([]byte, error)
}

// Service runs DM Link use cases.
type Service struct {
	repo     port.DMLinkRepository
	counters port.IdentifierCounterRepository
	settings CASource
	issuer   ClientIssuer
	cipher   MaterialCipher
	tx       port.Tx
}

// NewService wires the repositories and certificate dependencies supplied by composition.
func NewService(
	repo port.DMLinkRepository,
	counters port.IdentifierCounterRepository,
	settings CASource,
	issuer ClientIssuer,
	cipher MaterialCipher,
	tx port.Tx,
) *Service {
	return &Service{
		repo:     repo,
		counters: counters,
		settings: settings,
		issuer:   issuer,
		cipher:   cipher,
		tx:       tx,
	}
}

// Create builds an active DM Link, allocates identifier_id, issues a client cert, and stores the sealed row.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, displayName, description string) (domdmlink.Link, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return domdmlink.Link{}, err
	}
	issued, err := s.issueClient(ctx, id)
	if err != nil {
		return domdmlink.Link{}, err
	}
	var link domdmlink.Link
	if err := s.runTx(ctx, func(ctx context.Context) error {
		identifierID, err := s.counters.Next(ctx, domdmlink.CounterType)
		if err != nil {
			return err
		}
		link, err = domdmlink.New(
			id,
			displayName,
			description,
			identifierID,
			issued.Certificate,
			issued.PrivateKey,
			issued.Fingerprint,
			issued.NotBefore,
			issued.NotAfter,
			actor,
		)
		if err != nil {
			return err
		}
		materialEnc, err := s.sealMaterial(link)
		if err != nil {
			return err
		}
		return s.repo.Create(ctx, link, materialEnc, s.cipher.KeyID())
	}); err != nil {
		return domdmlink.Link{}, err
	}
	return link, nil
}

func (s *Service) issueClient(ctx context.Context, id uuid.UUID) (appcert.IssuedClient, error) {
	settings, err := s.settings.GetMaterial(ctx)
	if err != nil {
		return appcert.IssuedClient{}, err
	}
	return s.issuer.IssueClient(
		settings.CA.Certificate,
		settings.CA.PrivateKey,
		id.String(),
		appcert.RoleDMLink,
	)
}

func (s *Service) sealMaterial(link domdmlink.Link) ([]byte, error) {
	plain, err := link.MaterialSealJSON()
	if err != nil {
		return nil, err
	}
	return s.cipher.Encrypt(plain, appcrypto.DMLinkMaterialAAD)
}

func (s *Service) runTx(ctx context.Context, fn func(context.Context) error) error {
	if s.tx != nil {
		return s.tx.WithTx(ctx, fn)
	}
	return fn(ctx)
}
