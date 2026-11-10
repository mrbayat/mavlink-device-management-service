package dmlink

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	"mavlink-device-management-service/internal/domain"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/domain/port"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

// ListInput is one page of DM Links plus optional search fields.
type ListInput struct {
	Limit        int
	Page         int
	Status       string
	DisplayName  string
	IdentifierID int64
	Online       *bool // nil = no presence filter
}

// ClientIssuer mints client certificates signed by the ops CA.
type ClientIssuer interface {
	IssueClient(caCertPEM, caKeyPEM, id, role string) (appcert.IssuedClient, error)
}

// CASource loads decrypted system settings CA material.
type CASource interface {
	GetMaterial(ctx context.Context) (domsettings.Settings, error)
}

// MaterialCipher seals and opens DM Link certificate PEM material.
type MaterialCipher interface {
	KeyID() string
	Encrypt(plaintext, aad []byte) ([]byte, error)
	Decrypt(ciphertext []byte, keyID string, aad []byte) ([]byte, error)
}

// Service runs DM Link use cases.
type Service struct {
	repo              port.DMLinkRepository
	counters          port.IdentifierCounterRepository
	settings          CASource
	issuer            ClientIssuer
	cipher            MaterialCipher
	tx                port.Tx
	defaultClientLink domdmlink.ClientLink
}

// NewService wires the repositories and certificate dependencies supplied by composition.
func NewService(
	repo port.DMLinkRepository,
	counters port.IdentifierCounterRepository,
	settings CASource,
	issuer ClientIssuer,
	cipher MaterialCipher,
	tx port.Tx,
	defaultClientLink domdmlink.ClientLink,
) *Service {
	return &Service{
		repo:              repo,
		counters:          counters,
		settings:          settings,
		issuer:            issuer,
		cipher:            cipher,
		tx:                tx,
		defaultClientLink: defaultClientLink,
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
			s.defaultClientLink,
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
	return s.withConfigBaud(link), nil
}

// Get returns one DM Link by id, or ErrDMLinkNotFound.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (domdmlink.Link, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return domdmlink.Link{}, err
	}
	return s.withConfigBaud(got), nil
}

// GetMaterial returns one DM Link with decrypted certificate PEM material.
func (s *Service) GetMaterial(ctx context.Context, id uuid.UUID) (domdmlink.Link, error) {
	got, materialEnc, encKeyID, err := s.repo.GetMaterial(ctx, id)
	if err != nil {
		return domdmlink.Link{}, err
	}
	plain, err := s.cipher.Decrypt(materialEnc, encKeyID, appcrypto.DMLinkMaterialAAD)
	if err != nil {
		if errors.Is(err, appcrypto.ErrSettingsUnavailable) {
			return domdmlink.Link{}, domain.ErrSystemSettingsUnavailable
		}
		return domdmlink.Link{}, err
	}
	cert, key, err := domdmlink.MaterialFromSealJSON(plain)
	if err != nil {
		return domdmlink.Link{}, err
	}
	got.Certificate = cert
	got.PrivateKey = key
	return s.withConfigBaud(got), nil
}

// List returns one page of DM Links. page is 1-based; the repository still uses a row skip.
func (s *Service) List(ctx context.Context, in ListInput) ([]domdmlink.Link, int, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, 0, err
	}
	items, count, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		items[i] = s.withConfigBaud(items[i])
	}
	return items, count, nil
}

// Update replaces display_name and description. Certificate material and status are unchanged.
func (s *Service) Update(ctx context.Context, actor, id uuid.UUID, displayName, description string) (domdmlink.Link, error) {
	return s.apply(ctx, id, func(got *domdmlink.Link) error {
		return got.Update(actor, displayName, description)
	})
}

// Deactivate marks an existing DM Link inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (domdmlink.Link, error) {
	return s.apply(ctx, id, func(got *domdmlink.Link) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing DM Link active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (domdmlink.Link, error) {
	return s.apply(ctx, id, func(got *domdmlink.Link) error {
		return got.Activate(actor)
	})
}

// Delete soft-deletes an existing DM Link.
func (s *Service) Delete(ctx context.Context, actor, id uuid.UUID) error {
	_, err := s.apply(ctx, id, func(got *domdmlink.Link) error {
		return got.Delete(actor)
	})
	return err
}

func (s *Service) apply(ctx context.Context, id uuid.UUID, fn func(*domdmlink.Link) error) (domdmlink.Link, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return domdmlink.Link{}, err
	}
	if err := fn(&got); err != nil {
		return domdmlink.Link{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return domdmlink.Link{}, err
	}
	return s.withConfigBaud(got), nil
}

// withConfigBaud applies baud from YAML config; baud is never persisted on dm_links.client_link.
func (s *Service) withConfigBaud(link domdmlink.Link) domdmlink.Link {
	link.ClientLink.Baud = s.defaultClientLink.Baud
	return link
}

func listFilter(in ListInput) (domdmlink.ListFilter, error) {
	status := domdmlink.Status(strings.TrimSpace(in.Status))
	if status != "" && status != domdmlink.StatusActive && status != domdmlink.StatusInactive {
		return domdmlink.ListFilter{}, domain.ErrInvalidStatus
	}
	return domdmlink.ListFilter{
		Status:       status,
		DisplayName:  strings.TrimSpace(in.DisplayName),
		IdentifierID: in.IdentifierID,
		Online:       in.Online,
		Limit:        in.Limit,
		Offset:       (in.Page - 1) * in.Limit,
	}, nil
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
