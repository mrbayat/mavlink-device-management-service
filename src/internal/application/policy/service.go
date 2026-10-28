package policy

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/outbox"
	dompolicy "mavlink-device-management-service/internal/domain/policy"
	"mavlink-device-management-service/internal/domain/port"
)

// ListInput is one page of publications plus optional search fields.
type ListInput struct {
	Limit    int
	Page     int
	Revision int64
	Status   string
}

// Service publishes one router policy revision.
type Service struct {
	identities port.IdentityRepository
	grants     port.GrantRepository
	pubs       port.PolicyRepository
	outbox     port.OutboxRepository
	tx         port.Tx
	cfg        config.OutboxConfig
}

// NewService wires the repositories and optional outbox writer.
func NewService(
	identities port.IdentityRepository,
	grants port.GrantRepository,
	pubs port.PolicyRepository,
	events port.OutboxRepository,
	tx port.Tx,
	cfg config.OutboxConfig,
) *Service {
	return &Service{identities: identities, grants: grants, pubs: pubs, outbox: events, tx: tx, cfg: cfg}
}

// Publish stores one snapshot and a pending outbox row in the same transaction.
func (s *Service) Publish(ctx context.Context, actor uuid.UUID, description string) (dompolicy.Publication, error) {
	desc, err := dompolicy.ParseDescription(description)
	if err != nil {
		return dompolicy.Publication{}, err
	}
	var pub dompolicy.Publication
	err = s.tx.WithRepeatableRead(ctx, func(ctx context.Context) error {
		identities, err := s.identities.ListAll(ctx)
		if err != nil {
			return err
		}
		grants, err := s.grants.ListAll(ctx)
		if err != nil {
			return err
		}
		rev, err := s.pubs.NextRevision(ctx)
		if err != nil {
			return err
		}
		pub, err = dompolicy.NewPublication(rev, desc, time.Now().UTC(), dompolicy.BuildSnapshot(identities, grants), actor)
		if err != nil {
			return err
		}
		if err := s.pubs.Create(ctx, pub); err != nil {
			return err
		}
		if !s.cfg.Enabled || s.outbox == nil {
			return nil
		}
		ev, err := outbox.FromPolicy(s.cfg.EventVersion, pub, actor)
		if err != nil {
			return err
		}
		return s.outbox.Save(ctx, ev)
	})
	if err != nil {
		return dompolicy.Publication{}, err
	}
	slog.Info("router policy", "revision", pub.Revision, "status", pub.Status, "topic", s.cfg.PolicyTopic)
	return pub, nil
}

// Get returns one publication including the stored snapshot bytes.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (dompolicy.Publication, error) {
	return s.pubs.Get(ctx, id)
}

// List returns one page of publications without snapshot. page is 1-based.
func (s *Service) List(ctx context.Context, in ListInput) ([]dompolicy.Publication, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, err
	}
	return s.pubs.List(ctx, filter)
}

func listFilter(in ListInput) (dompolicy.ListFilter, error) {
	status := strings.TrimSpace(in.Status)
	if status != "" && !dompolicy.ValidStatus(status) {
		return dompolicy.ListFilter{}, domain.ErrInvalidStatus
	}
	return dompolicy.ListFilter{
		Revision: in.Revision,
		Status:   status,
		Limit:    in.Limit,
		Offset:   (in.Page - 1) * in.Limit,
	}, nil
}
