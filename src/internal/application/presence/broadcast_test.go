package presence_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	apppresence "mavlink-device-management-service/internal/application/presence"
	"mavlink-device-management-service/internal/domain"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domgcs "mavlink-device-management-service/internal/domain/gcscontroller"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

func TestBroadcast_ConnectedEmitsOnce(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	linkID := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "Hangar-1", IdentifierID: 1000},
	}}
	bus := &fakeBroadcaster{}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, dm, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	ev := sampleConnected()
	ev.EndpointType = dompresence.TypeDMLink
	ev.EndpointID = linkID
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if len(bus.notices) != 1 {
		t.Fatalf("emits=%d", len(bus.notices))
	}
	n := bus.notices[0]
	if n.DeviceType != dompresence.TypeDMLink || n.Status != apppresence.DeviceStatusConnected {
		t.Fatalf("notice=%+v", n)
	}
	if n.ID != linkID || n.DisplayName != "Hangar-1" || n.IdentifierID != 1000 {
		t.Fatalf("notice=%+v", n)
	}
}

func TestBroadcast_DisconnectedEmits(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	linkID := uuid.Must(uuid.NewV7())
	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "Hangar-1", IdentifierID: 1000},
	}}
	bus := &fakeBroadcaster{}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, dm, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	conn := sampleConnected()
	conn.EndpointID = linkID
	if err := svc.ApplyConnected(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	bus.reset()
	disc := sampleDisconnected(conn.SessionID, linkID)
	if err := svc.ApplyDisconnected(context.Background(), disc); err != nil {
		t.Fatal(err)
	}
	if len(bus.notices) != 1 || bus.notices[0].Status != apppresence.DeviceStatusDisconnected {
		t.Fatalf("notices=%+v", bus.notices)
	}
}

func TestBroadcast_DuplicateConnectedNoEmit(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	linkID := uuid.Must(uuid.NewV7())
	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "x", IdentifierID: 1},
	}}
	bus := &fakeBroadcaster{}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, dm, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	ev := sampleConnected()
	ev.EndpointID = linkID
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	bus.reset()
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if len(bus.notices) != 0 {
		t.Fatalf("duplicate must not emit: %+v", bus.notices)
	}
}

func TestBroadcast_ReconcileEmitsConnectedOnly(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	linkID := uuid.Must(uuid.NewV7())
	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "x", IdentifierID: 1},
	}}
	bus := &fakeBroadcaster{}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, dm, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	first := sampleConnected()
	first.EndpointID = linkID
	if err := svc.ApplyConnected(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	bus.reset()
	second := sampleConnected()
	second.EndpointID = linkID
	second.EndpointType = first.EndpointType
	second.At = first.At.Add(time.Minute)
	if err := svc.ApplyConnected(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	if len(bus.notices) != 1 || bus.notices[0].Status != apppresence.DeviceStatusConnected {
		t.Fatalf("reconcile emits=%+v", bus.notices)
	}
}

func TestBroadcast_LateDisconnectAfterReconcileNoEmit(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	linkID := uuid.Must(uuid.NewV7())
	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "x", IdentifierID: 1},
	}}
	bus := &fakeBroadcaster{}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, dm, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	first := sampleConnected()
	first.EndpointID = linkID
	_ = svc.ApplyConnected(context.Background(), first)
	second := sampleConnected()
	second.EndpointID = linkID
	second.EndpointType = first.EndpointType
	second.At = first.At.Add(time.Minute)
	_ = svc.ApplyConnected(context.Background(), second)
	bus.reset()

	late := sampleDisconnected(first.SessionID, linkID)
	late.At = second.At.Add(time.Second)
	if err := svc.ApplyDisconnected(context.Background(), late); err != nil {
		t.Fatal(err)
	}
	if len(bus.notices) != 0 {
		t.Fatalf("late disconnect must not emit: %+v", bus.notices)
	}
}

func TestBroadcast_MissingRecordNoEmit(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	bus := &fakeBroadcaster{}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{}}, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	ev := sampleConnected()
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if len(bus.notices) != 0 {
		t.Fatalf("missing record must not emit: %+v", bus.notices)
	}
}

func TestBroadcast_EmitErrorDoesNotFailApply(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	linkID := uuid.Must(uuid.NewV7())
	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "x", IdentifierID: 1},
	}}
	bus := &fakeBroadcaster{err: errors.New("socket down")}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, dm, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	ev := sampleConnected()
	ev.EndpointID = linkID
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatalf("apply must succeed: %v", err)
	}
	got, err := rows.GetBySessionID(context.Background(), ev.SessionID)
	if err != nil || got.DisconnectedAt != nil {
		t.Fatalf("row=%+v err=%v", got, err)
	}
}

func TestBroadcast_GCSControllerConnected(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	gcsID := uuid.Must(uuid.NewV7())
	gcs := &memGCS{byID: map[uuid.UUID]domgcs.Controller{
		gcsID: {ID: gcsID, DisplayName: "GCS-A", IdentifierID: 2000},
	}}
	bus := &fakeBroadcaster{}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, nil, gcs)
	svc.SetDeviceConnectionBroadcaster(bus)

	ev := sampleConnected()
	ev.EndpointType = dompresence.TypeGCSController
	ev.EndpointID = gcsID
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if len(bus.notices) != 1 {
		t.Fatalf("emits=%d", len(bus.notices))
	}
	n := bus.notices[0]
	if n.DeviceType != dompresence.TypeGCSController || n.IdentifierID != 2000 {
		t.Fatalf("notice=%+v", n)
	}
}

func TestBroadcast_StaleRecoveryEmitsDisconnected(t *testing.T) {
	t.Parallel()
	_, rows, status := newMem()
	old := time.Now().UTC().Add(-time.Hour)
	linkID := uuid.Must(uuid.NewV7())
	routerID := uuid.Must(uuid.NewV7())
	sessionID := uuid.Must(uuid.NewV7())
	_ = rows.Create(context.Background(), dompresence.Connection{
		SessionID:        sessionID,
		EndpointType:     dompresence.TypeDMLink,
		EndpointID:       linkID,
		RouterInstanceID: routerID,
		ConnectedAt:      old,
		ConnectedEventID: uuid.Must(uuid.NewV7()),
		CreatedAt:        old,
		UpdatedAt:        old,
	})
	_ = status.MarkOnline(context.Background(), dompresence.TypeDMLink, linkID, sessionID, routerID, old)

	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "stale-link", IdentifierID: 9},
	}}
	bus := &fakeBroadcaster{}
	svc := apppresence.NewStaleRecovery(memTx{}, rows, status, memLive{alive: map[uuid.UUID]bool{routerID: false}}, dm, nil)
	svc.SetDeviceConnectionBroadcaster(bus)

	got, err := svc.Recover(context.Background(), apppresence.StaleConfig{MinAge: 45 * time.Second, BatchSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if got.Closed != 1 {
		t.Fatalf("closed=%d", got.Closed)
	}
	if len(bus.notices) != 1 || bus.notices[0].Status != apppresence.DeviceStatusDisconnected {
		t.Fatalf("notices=%+v", bus.notices)
	}
}

func TestBroadcast_NilBroadcasterSafe(t *testing.T) {
	t.Parallel()
	inbox, rows, status := newMem()
	linkID := uuid.Must(uuid.NewV7())
	dm := &memDMLinks{byID: map[uuid.UUID]domdmlink.Link{
		linkID: {ID: linkID, DisplayName: "x", IdentifierID: 1},
	}}
	svc := apppresence.NewService(inbox, rows, status, memTx{}, dm, nil)
	ev := sampleConnected()
	ev.EndpointID = linkID
	if err := svc.ApplyConnected(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
}

type fakeBroadcaster struct {
	mu      sync.Mutex
	notices []apppresence.DeviceConnectionNotice
	err     error
}

func (f *fakeBroadcaster) NotifyDeviceConnection(_ context.Context, notice apppresence.DeviceConnectionNotice) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notices = append(f.notices, notice)
	return f.err
}

func (f *fakeBroadcaster) reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notices = nil
}

type memDMLinks struct {
	byID map[uuid.UUID]domdmlink.Link
}

func (m *memDMLinks) Create(context.Context, domdmlink.Link, []byte, string) error { return nil }
func (m *memDMLinks) Update(context.Context, domdmlink.Link) error                 { return nil }
func (m *memDMLinks) Get(_ context.Context, id uuid.UUID) (domdmlink.Link, error) {
	got, ok := m.byID[id]
	if !ok {
		return domdmlink.Link{}, domain.ErrDMLinkNotFound
	}
	return got, nil
}
func (m *memDMLinks) GetMaterial(context.Context, uuid.UUID) (domdmlink.Link, []byte, string, error) {
	return domdmlink.Link{}, nil, "", domain.ErrDMLinkNotFound
}
func (m *memDMLinks) List(context.Context, domdmlink.ListFilter) ([]domdmlink.Link, int, error) {
	return nil, 0, nil
}
func (m *memDMLinks) ListAll(context.Context) ([]domdmlink.Link, error) { return nil, nil }

type memGCS struct {
	byID map[uuid.UUID]domgcs.Controller
}

func (m *memGCS) Create(context.Context, domgcs.Controller, []byte, string) error { return nil }
func (m *memGCS) Update(context.Context, domgcs.Controller) error                 { return nil }
func (m *memGCS) Get(_ context.Context, id uuid.UUID) (domgcs.Controller, error) {
	got, ok := m.byID[id]
	if !ok {
		return domgcs.Controller{}, domain.ErrGCSControllerNotFound
	}
	return got, nil
}
func (m *memGCS) GetMaterial(context.Context, uuid.UUID) (domgcs.Controller, []byte, string, error) {
	return domgcs.Controller{}, nil, "", domain.ErrGCSControllerNotFound
}
func (m *memGCS) List(context.Context, domgcs.ListFilter) ([]domgcs.Controller, int, error) {
	return nil, 0, nil
}
func (m *memGCS) ListAll(context.Context) ([]domgcs.Controller, error) { return nil, nil }
