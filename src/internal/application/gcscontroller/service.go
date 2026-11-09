package gcscontroller

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	"mavlink-device-management-service/internal/domain"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/domain/port"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

// ListInput is one page of GCS Controllers plus optional search fields.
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

// MaterialCipher seals and opens GCS Controller certificate PEM material.
type MaterialCipher interface {
	KeyID() string
	Encrypt(plaintext, aad []byte) ([]byte, error)
	Decrypt(ciphertext []byte, keyID string, aad []byte) ([]byte, error)
}

// Service runs GCS Controller use cases.
type Service struct {
	repo     port.GCSControllerRepository
	counters port.IdentifierCounterRepository
	settings CASource
	issuer   ClientIssuer
	cipher   MaterialCipher
	tx       port.Tx
}

// NewService wires the repositories and certificate dependencies supplied by composition.
func NewService(
	repo port.GCSControllerRepository,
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

// Create builds an active GCS Controller, allocates identifier_id, issues a client cert, and stores the sealed row.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, displayName, description, ip string, port int) (domgcscontroller.Controller, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	issued, err := s.issueClient(ctx, id)
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	var controller domgcscontroller.Controller
	if err := s.runTx(ctx, func(ctx context.Context) error {
		identifierID, err := s.counters.Next(ctx, domgcscontroller.CounterType)
		if err != nil {
			return err
		}
		controller, err = domgcscontroller.New(
			id,
			displayName,
			description,
			ip,
			port,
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
		materialEnc, err := s.sealMaterial(controller)
		if err != nil {
			return err
		}
		return s.repo.Create(ctx, controller, materialEnc, s.cipher.KeyID())
	}); err != nil {
		return domgcscontroller.Controller{}, err
	}
	return controller, nil
}

// Get returns one GCS Controller by id, or ErrGCSControllerNotFound.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	return s.repo.Get(ctx, id)
}

// GetMaterial returns one GCS Controller with decrypted certificate PEM material.
func (s *Service) GetMaterial(ctx context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	got, materialEnc, encKeyID, err := s.repo.GetMaterial(ctx, id)
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	plain, err := s.cipher.Decrypt(materialEnc, encKeyID, appcrypto.GCSControllerMaterialAAD)
	if err != nil {
		if errors.Is(err, appcrypto.ErrSettingsUnavailable) {
			return domgcscontroller.Controller{}, domain.ErrSystemSettingsUnavailable
		}
		return domgcscontroller.Controller{}, err
	}
	cert, key, err := domgcscontroller.MaterialFromSealJSON(plain)
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	got.Certificate = cert
	got.PrivateKey = key
	return got, nil
}

// List returns one page of GCS Controllers. page is 1-based; the repository still uses a row skip.
func (s *Service) List(ctx context.Context, in ListInput) ([]domgcscontroller.Controller, int, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.List(ctx, filter)
}

// Update replaces display_name, description, and listen address. Certificate material and status are unchanged.
func (s *Service) Update(ctx context.Context, actor, id uuid.UUID, displayName, description, ip string, port int) (domgcscontroller.Controller, error) {
	return s.apply(ctx, id, func(got *domgcscontroller.Controller) error {
		return got.Update(actor, displayName, description, ip, port)
	})
}

// Deactivate marks an existing GCS Controller inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (domgcscontroller.Controller, error) {
	return s.apply(ctx, id, func(got *domgcscontroller.Controller) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing GCS Controller active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (domgcscontroller.Controller, error) {
	return s.apply(ctx, id, func(got *domgcscontroller.Controller) error {
		return got.Activate(actor)
	})
}

// Delete soft-deletes an existing GCS Controller.
func (s *Service) Delete(ctx context.Context, actor, id uuid.UUID) error {
	_, err := s.apply(ctx, id, func(got *domgcscontroller.Controller) error {
		return got.Delete(actor)
	})
	return err
}

func (s *Service) apply(ctx context.Context, id uuid.UUID, fn func(*domgcscontroller.Controller) error) (domgcscontroller.Controller, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	if err := fn(&got); err != nil {
		return domgcscontroller.Controller{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return domgcscontroller.Controller{}, err
	}
	return got, nil
}

func listFilter(in ListInput) (domgcscontroller.ListFilter, error) {
	status := domgcscontroller.Status(strings.TrimSpace(in.Status))
	if status != "" && status != domgcscontroller.StatusActive && status != domgcscontroller.StatusInactive {
		return domgcscontroller.ListFilter{}, domain.ErrInvalidStatus
	}
	return domgcscontroller.ListFilter{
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
		appcert.RoleGCSController,
	)
}

func (s *Service) sealMaterial(controller domgcscontroller.Controller) ([]byte, error) {
	plain, err := controller.MaterialSealJSON()
	if err != nil {
		return nil, err
	}
	return s.cipher.Encrypt(plain, appcrypto.GCSControllerMaterialAAD)
}

func (s *Service) runTx(ctx context.Context, fn func(context.Context) error) error {
	if s.tx != nil {
		return s.tx.WithTx(ctx, fn)
	}
	return fn(ctx)
}
