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
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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
	st := status.mustGet(t, ev.EndpointType, ev.EndpointID)
	if !st.Online || st.CurrentSessionID == nil || *st.CurrentSessionID != ev.SessionID {
		t.Fatalf("status=%+v", st)
	}
}

func TestApplyDisconnected_ClosesWithReason(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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
	st := status.mustGet(t, conn.EndpointType, conn.EndpointID)
	if st.Online || st.CurrentSessionID != nil {
		t.Fatalf("status=%+v", st)
	}
	if st.LastDisconnectReason == nil || *st.LastDisconnectReason != dompresence.ReasonDetach {
		t.Fatalf("status reason=%v", st.LastDisconnectReason)
	}
}

func TestApplyConnected_DuplicateEventID_NoOp(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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
	if status.markOnlineCount != 1 {
		t.Fatalf("markOnlineCount=%d", status.markOnlineCount)
	}
}

func TestApplyConnected_ReconcilesOpenEndpoint(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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
	st := status.mustGet(t, first.EndpointType, first.EndpointID)
	if !st.Online || st.CurrentSessionID == nil || *st.CurrentSessionID != second.SessionID {
		t.Fatalf("status after reconcile=%+v", st)
	}
}

func TestApplyDisconnected_OldSessionDoesNotClobberNew(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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
	// Late disconnect for the reconciled (already closed) first session — no-op on connection.
	late := sampleDisconnected(first.SessionID, first.EndpointID)
	late.At = second.At.Add(time.Second)
	if err := svc.ApplyDisconnected(context.Background(), late); err != nil {
		t.Fatal(err)
	}
	st := status.mustGet(t, first.EndpointType, first.EndpointID)
	if !st.Online || st.CurrentSessionID == nil || *st.CurrentSessionID != second.SessionID {
		t.Fatalf("status clobbered by late disconnect: %+v", st)
	}
	// Direct offline for the old session must also leave status on the new session.
	applied, err := status.MarkOfflineIfSession(
		context.Background(),
		first.EndpointType,
		first.EndpointID,
		first.SessionID,
		first.RouterInstanceID,
		late.At,
		dompresence.ReasonDetach,
	)
	if err != nil {
		t.Fatal(err)
	}
	if applied {
		t.Fatal("MarkOfflineIfSession must no-op for old session")
	}
	st = status.mustGet(t, first.EndpointType, first.EndpointID)
	if !st.Online || st.CurrentSessionID == nil || *st.CurrentSessionID != second.SessionID {
		t.Fatalf("status clobbered by MarkOfflineIfSession: %+v", st)
	}
}

func TestApplyDisconnected_MissingSession_NoOp(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
	disc := sampleDisconnected(uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()))
	if err := svc.ApplyDisconnected(context.Background(), disc); err != nil {
		t.Fatal(err)
	}
	if rows.createCount != 0 {
		t.Fatalf("createCount=%d", rows.createCount)
	}
	if status.markOfflineCount != 0 {
		t.Fatalf("markOfflineCount=%d", status.markOfflineCount)
	}
}

func TestApplyDisconnected_AlreadyClosed_NoOp(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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
	if status.markOfflineCount != 1 {
		t.Fatalf("markOfflineCount=%d", status.markOfflineCount)
	}
}

func TestHandleKafkaValue_UnknownType_SkipAck(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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
	inbox, rows, status := newMem()
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, nil)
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

type statusKey struct {
	typ string
	id  uuid.UUID
}

type memStatus struct {
	mu               sync.Mutex
	byKey            map[statusKey]dompresence.EndpointStatus
	markOnlineCount  int
	markOfflineCount int
}

func newMem() (*memInbox, *memRows, *memStatus) {
	return &memInbox{seen: map[uuid.UUID]struct{}{}},
		&memRows{bySession: map[uuid.UUID]dompresence.Connection{}},
		&memStatus{byKey: map[statusKey]dompresence.EndpointStatus{}}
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

func (m *memStatus) MarkOnline(
	_ context.Context,
	endpointType string,
	endpointID, sessionID, routerInstanceID uuid.UUID,
	connectedAt time.Time,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	key := statusKey{typ: endpointType, id: endpointID}
	prev := m.byKey[key]
	sid := sessionID
	rid := routerInstanceID
	at := connectedAt.UTC()
	st := dompresence.EndpointStatus{
		EndpointType:         endpointType,
		EndpointID:           endpointID,
		Online:               true,
		CurrentSessionID:     &sid,
		RouterInstanceID:     &rid,
		LastConnectedAt:      &at,
		LastDisconnectedAt:   prev.LastDisconnectedAt,
		LastDisconnectReason: prev.LastDisconnectReason,
		CreatedAt:            prev.CreatedAt,
		UpdatedAt:            now,
	}
	if st.CreatedAt.IsZero() {
		st.CreatedAt = now
	}
	if err := st.Validate(); err != nil {
		return err
	}
	m.byKey[key] = st
	m.markOnlineCount++
	return nil
}

func (m *memStatus) MarkOfflineIfSession(
	_ context.Context,
	endpointType string,
	endpointID, sessionID, routerInstanceID uuid.UUID,
	disconnectedAt time.Time,
	reason string,
) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	key := statusKey{typ: endpointType, id: endpointID}
	prev, exists := m.byKey[key]
	if exists {
		if !prev.Online || prev.CurrentSessionID == nil || *prev.CurrentSessionID != sessionID {
			return false, nil
		}
	}
	rid := routerInstanceID
	if exists && prev.RouterInstanceID != nil {
		rid = *prev.RouterInstanceID
	}
	at := disconnectedAt.UTC()
	r := reason
	st := dompresence.EndpointStatus{
		EndpointType:         endpointType,
		EndpointID:           endpointID,
		Online:               false,
		CurrentSessionID:     nil,
		RouterInstanceID:     &rid,
		LastConnectedAt:      prev.LastConnectedAt,
		LastDisconnectedAt:   &at,
		LastDisconnectReason: &r,
		CreatedAt:            prev.CreatedAt,
		UpdatedAt:            now,
	}
	if st.CreatedAt.IsZero() {
		st.CreatedAt = now
	}
	if err := st.Validate(); err != nil {
		return false, err
	}
	m.byKey[key] = st
	m.markOfflineCount++
	return true, nil
}

func (m *memStatus) mustGet(t *testing.T, endpointType string, endpointID uuid.UUID) dompresence.EndpointStatus {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.byKey[statusKey{typ: endpointType, id: endpointID}]
	if !ok {
		t.Fatalf("missing status for %s/%s", endpointType, endpointID)
	}
	return st
}
