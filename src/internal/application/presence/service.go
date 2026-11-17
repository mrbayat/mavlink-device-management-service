package presence

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

// Service applies router presence events into Postgres.
type Service struct {
	inbox  port.PresenceEventInbox
	rows   port.PresenceConnectionRepository
	status port.PresenceEndpointStatusRepository
	tx     port.Tx
	notify *deviceNotifier
}

// NewService wires inbox, connection/status repositories, endpoint lookups, and transactions.
// dmLinks and gcs may be nil; then device broadcasts are skipped (cannot resolve display info).
func NewService(
	inbox port.PresenceEventInbox,
	rows port.PresenceConnectionRepository,
	status port.PresenceEndpointStatusRepository,
	tx port.Tx,
	dmLinks port.DMLinkRepository,
	gcs port.GCSControllerRepository,
) *Service {
	return &Service{
		inbox:  inbox,
		rows:   rows,
		status: status,
		tx:     tx,
		notify: &deviceNotifier{dmLinks: dmLinks, gcs: gcs},
	}
}

// SetDeviceConnectionBroadcaster attaches optional socket broadcast (may be nil).
func (s *Service) SetDeviceConnectionBroadcaster(b DeviceConnectionBroadcaster) {
	if s == nil {
		return
	}
	s.notify.setBroadcaster(b)
}

// HandleKafkaValue parses one Kafka value and applies it. Returns nil when the
// message should be acknowledged (including unknown types and invalid payloads
// that must not be applied). Returns a non-nil error only when apply failed
// after a valid event so the offset is not advanced.
func (s *Service) HandleKafkaValue(ctx context.Context, value []byte) error {
	parsed, err := dompresence.ParseEvent(value)
	if err != nil {
		if errors.Is(err, domain.ErrPresenceEventUnknown) {
			slog.Warn("presence event skipped", "reason", "unknown_event_type")
			return nil
		}
		slog.Error("presence event invalid", "err", err)
		return nil
	}
	switch parsed.EventType {
	case dompresence.EventConnected:
		return s.ApplyConnected(ctx, parsed)
	case dompresence.EventDisconnected:
		return s.ApplyDisconnected(ctx, parsed)
	default:
		slog.Warn("presence event skipped", "reason", "unknown_event_type", "event_type", parsed.EventType)
		return nil
	}
}

// ApplyConnected opens a presence interval, reconciling any prior open row for the endpoint.
func (s *Service) ApplyConnected(ctx context.Context, ev dompresence.Parsed) error {
	var opened bool
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		inserted, err := s.inbox.TryInsert(ctx, ev.EventID, time.Now().UTC())
		if err != nil {
			return err
		}
		if !inserted {
			return nil
		}
		if _, err := s.rows.GetBySessionID(ctx, ev.SessionID); err == nil {
			return nil
		} else if !errors.Is(err, domain.ErrPresenceConnectionNotFound) {
			return err
		}
		open, err := s.rows.GetOpenByEndpoint(ctx, ev.EndpointType, ev.EndpointID)
		if err == nil {
			if err := s.rows.Close(ctx, open.SessionID, ev.At, dompresence.ReasonReconciled, uuid.Nil); err != nil {
				return err
			}
		} else if !errors.Is(err, domain.ErrPresenceConnectionNotFound) {
			return err
		}
		now := time.Now().UTC()
		if err := s.rows.Create(ctx, dompresence.Connection{
			SessionID:        ev.SessionID,
			EndpointType:     ev.EndpointType,
			EndpointID:       ev.EndpointID,
			RouterInstanceID: ev.RouterInstanceID,
			ConnectedAt:      ev.At,
			ConnectedEventID: ev.EventID,
			CreatedAt:        now,
			UpdatedAt:        now,
		}); err != nil {
			return err
		}
		if err := s.status.MarkOnline(ctx, ev.EndpointType, ev.EndpointID, ev.SessionID, ev.RouterInstanceID, ev.At); err != nil {
			return err
		}
		opened = true
		return nil
	})
	if err != nil {
		return err
	}
	if opened {
		s.notify.notify(ctx, ev.EndpointType, ev.EndpointID, DeviceStatusConnected)
	}
	return nil
}

// ApplyDisconnected closes the interval identified by session_id when still open.
func (s *Service) ApplyDisconnected(ctx context.Context, ev dompresence.Parsed) error {
	var notifyType string
	var notifyID uuid.UUID
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		inserted, err := s.inbox.TryInsert(ctx, ev.EventID, time.Now().UTC())
		if err != nil {
			return err
		}
		if !inserted {
			return nil
		}
		got, err := s.rows.GetBySessionID(ctx, ev.SessionID)
		if errors.Is(err, domain.ErrPresenceConnectionNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if got.DisconnectedAt != nil {
			return nil
		}
		if err := s.rows.Close(ctx, ev.SessionID, ev.At, ev.Reason, ev.EventID); err != nil {
			return err
		}
		applied, err := s.status.MarkOfflineIfSession(
			ctx,
			got.EndpointType,
			got.EndpointID,
			ev.SessionID,
			got.RouterInstanceID,
			ev.At,
			ev.Reason,
		)
		if err != nil {
			return err
		}
		if applied {
			notifyType = got.EndpointType
			notifyID = got.EndpointID
		}
		return nil
	})
	if err != nil {
		return err
	}
	if notifyID != uuid.Nil {
		s.notify.notify(ctx, notifyType, notifyID, DeviceStatusDisconnected)
	}
	return nil
}
