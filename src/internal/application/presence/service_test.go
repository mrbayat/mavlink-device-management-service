package presence_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	apppresence "mavlink-device-management-service/internal/application/presence"
	"mavlink-device-management-service/internal/domain"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

func TestApplyConnected_OpensRow(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	ev := sampleConnected()
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	got, err := rows.GetBySessionID(context.Background(), ev.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisconnectedAt != nil {
		t.Fatalf("expected open row, got disconnected_at=%v", got.DisconnectedAt)
	}
	if got.ConnectedEventID != ev.EventID {
		t.Fatalf("connected_event_id=%v", got.ConnectedEventID)
	}
	if got.EndpointType != dompresence.TypeDMLink {
		t.Fatalf("endpoint_type=%q", got.EndpointType)
	}
}

func TestApplyDisconnected_ClosesWithReason(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	conn := sampleConnected()
	if err := svc.ApplyConnected(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	disc := sampleDisconnected(conn.SessionID, conn.EndpointID)
	if err := svc.ApplyDisconnected(context.Background(), disc); err != nil {
		t.Fatal(err)
	}
	got, err := rows.GetBySessionID(context.Background(), conn.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisconnectedAt == nil || !got.DisconnectedAt.Equal(disc.At) {
		t.Fatalf("disconnected_at=%v want %v", got.DisconnectedAt, disc.At)
	}
	if got.DisconnectReason == nil || *got.DisconnectReason != dompresence.ReasonDetach {
		t.Fatalf("disconnect_reason=%v", got.DisconnectReason)
	}
	if got.DisconnectedEventID == nil || *got.DisconnectedEventID != disc.EventID {
		t.Fatalf("disconnected_event_id=%v", got.DisconnectedEventID)
	}
}

func TestApplyConnected_DuplicateEventID_NoOp(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	ev := sampleConnected()
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if rows.createCount != 1 {
		t.Fatalf("createCount=%d", rows.createCount)
	}
}

func TestApplyConnected_ReconcilesOpenEndpoint(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	first := sampleConnected()
	if err := svc.ApplyConnected(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	second := sampleConnected()
	second.EndpointID = first.EndpointID
	second.EndpointType = first.EndpointType
	second.At = first.At.Add(time.Minute)
	if err := svc.ApplyConnected(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	closed, err := rows.GetBySessionID(context.Background(), first.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if closed.DisconnectedAt == nil || *closed.DisconnectReason != dompresence.ReasonReconciled {
		t.Fatalf("first=%+v", closed)
	}
	if !closed.DisconnectedAt.Equal(second.At) {
		t.Fatalf("reconciled at=%v want %v", closed.DisconnectedAt, second.At)
	}
	open, err := rows.GetBySessionID(context.Background(), second.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if open.DisconnectedAt != nil {
		t.Fatalf("second should be open: %+v", open)
	}
}

func TestApplyDisconnected_MissingSession_NoOp(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	disc := sampleDisconnected(uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()))
	if err := svc.ApplyDisconnected(context.Background(), disc); err != nil {
		t.Fatal(err)
	}
	if rows.createCount != 0 {
		t.Fatalf("createCount=%d", rows.createCount)
	}
}

func TestApplyDisconnected_AlreadyClosed_NoOp(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	conn := sampleConnected()
	if err := svc.ApplyConnected(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	disc := sampleDisconnected(conn.SessionID, conn.EndpointID)
	if err := svc.ApplyDisconnected(context.Background(), disc); err != nil {
		t.Fatal(err)
	}
	again := sampleDisconnected(conn.SessionID, conn.EndpointID)
	again.EventID = uuid.Must(uuid.NewV7())
	if err := svc.ApplyDisconnected(context.Background(), again); err != nil {
		t.Fatal(err)
	}
	got, err := rows.GetBySessionID(context.Background(), conn.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisconnectedEventID == nil || *got.DisconnectedEventID != disc.EventID {
		t.Fatalf("disconnected_event_id should stay first close: %v", got.DisconnectedEventID)
	}
}

func TestHandleKafkaValue_UnknownType_SkipAck(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	raw, _ := json.Marshal(map[string]any{
		"event_id":           uuid.Must(uuid.NewV7()).String(),
		"event_type":         "endpoint.other",
		"session_id":         uuid.Must(uuid.NewV7()).String(),
		"router_instance_id": uuid.Must(uuid.NewV7()).String(),
		"endpoint_type":      "dm_link",
		"endpoint_id":        uuid.Must(uuid.NewV7()).String(),
		"at":                 time.Now().UTC().Format(time.RFC3339),
	})
	if err := svc.HandleKafkaValue(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	if rows.createCount != 0 {
		t.Fatalf("createCount=%d", rows.createCount)
	}
}

func TestHandleKafkaValue_Invalid_SkipAckNoApply(t *testing.T) {
	t.Parallel()
	inbox, rows := newMem()
	svc := apppresence.NewService(inbox, rows, memTx{})
	if err := svc.HandleKafkaValue(context.Background(), []byte(`{"event_type":"endpoint.connected"}`)); err != nil {
		t.Fatal(err)
	}
	if rows.createCount != 0 {
		t.Fatalf("createCount=%d", rows.createCount)
	}
}

func sampleConnected() dompresence.Parsed {
	return dompresence.Parsed{
		EventID:          uuid.Must(uuid.NewV7()),
		EventType:        dompresence.EventConnected,
		SessionID:        uuid.Must(uuid.NewV7()),
		RouterInstanceID: uuid.Must(uuid.NewV7()),
		EndpointType:     dompresence.TypeDMLink,
		EndpointID:       uuid.Must(uuid.NewV7()),
		At:               time.Date(2026, 11, 4, 8, 0, 0, 0, time.UTC),
	}
}

func sampleDisconnected(sessionID, endpointID uuid.UUID) dompresence.Parsed {
	return dompresence.Parsed{
		EventID:          uuid.Must(uuid.NewV7()),
		EventType:        dompresence.EventDisconnected,
		SessionID:        sessionID,
		RouterInstanceID: uuid.Must(uuid.NewV7()),
		EndpointType:     dompresence.TypeDMLink,
		EndpointID:       endpointID,
		At:               time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC),
		Reason:           dompresence.ReasonDetach,
	}
}

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memInbox struct {
	mu   sync.Mutex
	seen map[uuid.UUID]struct{}
}

type memRows struct {
	mu          sync.Mutex
	bySession   map[uuid.UUID]dompresence.Connection
	createCount int
}

func newMem() (*memInbox, *memRows) {
	return &memInbox{seen: map[uuid.UUID]struct{}{}}, &memRows{bySession: map[uuid.UUID]dompresence.Connection{}}
}

func (m *memInbox) TryInsert(_ context.Context, eventID uuid.UUID, _ time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.seen[eventID]; ok {
		return false, nil
	}
	m.seen[eventID] = struct{}{}
	return true, nil
}

func (m *memRows) Create(_ context.Context, row dompresence.Connection) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.bySession[row.SessionID]; ok {
		return errors.New("duplicate session")
	}
	m.bySession[row.SessionID] = row
	m.createCount++
	return nil
}

func (m *memRows) GetBySessionID(_ context.Context, sessionID uuid.UUID) (dompresence.Connection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	got, ok := m.bySession[sessionID]
	if !ok {
		return dompresence.Connection{}, domain.ErrPresenceConnectionNotFound
	}
	return got, nil
}

func (m *memRows) GetOpenByEndpoint(_ context.Context, endpointType string, endpointID uuid.UUID) (dompresence.Connection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, row := range m.bySession {
		if row.EndpointType == endpointType && row.EndpointID == endpointID && row.DisconnectedAt == nil {
			return row, nil
		}
	}
	return dompresence.Connection{}, domain.ErrPresenceConnectionNotFound
}

func (m *memRows) ListOpenOlderThan(_ context.Context, olderThan time.Time, limit int) ([]dompresence.Connection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []dompresence.Connection
	for _, row := range m.bySession {
		if row.DisconnectedAt != nil {
			continue
		}
		if row.ConnectedAt.After(olderThan) {
			continue
		}
		out = append(out, row)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *memRows) Close(_ context.Context, sessionID uuid.UUID, disconnectedAt time.Time, reason string, disconnectedEventID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	got, ok := m.bySession[sessionID]
	if !ok || got.DisconnectedAt != nil {
		return domain.ErrPresenceConnectionNotFound
	}
	at := disconnectedAt.UTC()
	got.DisconnectedAt = &at
	r := reason
	got.DisconnectReason = &r
	if disconnectedEventID != uuid.Nil {
		id := disconnectedEventID
		got.DisconnectedEventID = &id
	}
	got.UpdatedAt = time.Now().UTC()
	m.bySession[sessionID] = got
	return nil
}
