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
	dmLinks        port.DMLinkRepository
	gcsControllers port.GCSControllerRepository
	connections    port.ConnectionRepository
	pubs           port.PolicyRepository
	counters       port.IdentifierCounterRepository
	outbox         port.OutboxRepository
	tx             port.Tx
	cfg            config.OutboxConfig
}

// NewService wires the repositories and optional outbox writer.
func NewService(
	dmLinks port.DMLinkRepository,
	gcsControllers port.GCSControllerRepository,
	connections port.ConnectionRepository,
	pubs port.PolicyRepository,
	counters port.IdentifierCounterRepository,
	events port.OutboxRepository,
	tx port.Tx,
	cfg config.OutboxConfig,
) *Service {
	return &Service{
		dmLinks:        dmLinks,
		gcsControllers: gcsControllers,
		connections:    connections,
		pubs:           pubs,
		counters:       counters,
		outbox:         events,
		tx:             tx,
		cfg:            cfg,
	}
}

// Publish stores one snapshot and a pending outbox row in the same transaction.
func (s *Service) Publish(ctx context.Context, actor uuid.UUID) (dompolicy.Publication, error) {
	var pub dompolicy.Publication
	err := s.tx.WithRepeatableRead(ctx, func(ctx context.Context) error {
		links, err := s.dmLinks.ListAll(ctx)
		if err != nil {
			return err
		}
		controllers, err := s.gcsControllers.ListAll(ctx)
		if err != nil {
			return err
		}
		conns, err := s.connections.ListAll(ctx)
		if err != nil {
			return err
		}
		rev, err := s.counters.Next(ctx, dompolicy.CounterType)
		if err != nil {
			return err
		}
		pub, err = dompolicy.NewPublication(
			rev,
			time.Now().UTC(),
			dompolicy.BuildSnapshot(links, controllers, conns),
			actor,
		)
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
func (s *Service) List(ctx context.Context, in ListInput) ([]dompolicy.Publication, int, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, 0, err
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
