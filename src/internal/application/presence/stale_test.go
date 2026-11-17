package presence_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	apppresence "mavlink-device-management-service/internal/application/presence"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

type memLive struct {
	alive map[uuid.UUID]bool
	err   error
}

func (m memLive) Alive(_ context.Context, id uuid.UUID) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return m.alive[id], nil
}

func TestStaleRecovery_ClosesDeadRouter(t *testing.T) {
	t.Parallel()
	_, rows, status := newMem()
	deadRouter := uuid.Must(uuid.NewV7())
	aliveRouter := uuid.Must(uuid.NewV7())
	old := time.Now().UTC().Add(-2 * time.Minute)
	orphan := dompresence.Connection{
		SessionID:        uuid.Must(uuid.NewV7()),
		EndpointType:     dompresence.TypeDMLink,
		EndpointID:       uuid.Must(uuid.NewV7()),
		RouterInstanceID: deadRouter,
		ConnectedAt:      old,
		ConnectedEventID: uuid.Must(uuid.NewV7()),
		CreatedAt:        old,
		UpdatedAt:        old,
	}
	live := dompresence.Connection{
		SessionID:        uuid.Must(uuid.NewV7()),
		EndpointType:     dompresence.TypeGCSController,
		EndpointID:       uuid.Must(uuid.NewV7()),
		RouterInstanceID: aliveRouter,
		ConnectedAt:      old,
		ConnectedEventID: uuid.Must(uuid.NewV7()),
		CreatedAt:        old,
		UpdatedAt:        old,
	}
	_ = rows.Create(context.Background(), orphan)
	_ = rows.Create(context.Background(), live)
	_ = status.MarkOnline(context.Background(), orphan.EndpointType, orphan.EndpointID, orphan.SessionID, orphan.RouterInstanceID, orphan.ConnectedAt)
	_ = status.MarkOnline(context.Background(), live.EndpointType, live.EndpointID, live.SessionID, live.RouterInstanceID, live.ConnectedAt)

	svc := apppresence.NewStaleRecovery(memTx{}, rows, status, memLive{alive: map[uuid.UUID]bool{
		deadRouter:  false,
		aliveRouter: true,
	}}, nil, nil)
	got, err := svc.Recover(context.Background(), apppresence.StaleConfig{
		MinAge:    45 * time.Second,
		BatchSize: 50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Scanned != 2 || got.Closed != 1 || got.SkippedAlive != 1 {
		t.Fatalf("result=%+v", got)
	}

	closed, err := rows.GetBySessionID(context.Background(), orphan.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if closed.DisconnectedAt == nil || closed.DisconnectReason == nil || *closed.DisconnectReason != dompresence.ReasonStale {
		t.Fatalf("orphan not closed stale: %+v", closed)
	}
	stillOpen, err := rows.GetBySessionID(context.Background(), live.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if stillOpen.DisconnectedAt != nil {
		t.Fatal("alive router row must stay open")
	}
	st := status.mustGet(t, orphan.EndpointType, orphan.EndpointID)
	if st.Online || st.CurrentSessionID != nil {
		t.Fatalf("orphan status not offline: %+v", st)
	}
	if st.LastDisconnectReason == nil || *st.LastDisconnectReason != dompresence.ReasonStale {
		t.Fatalf("orphan status reason=%v", st.LastDisconnectReason)
	}
	liveStatus := status.mustGet(t, live.EndpointType, live.EndpointID)
	if !liveStatus.Online {
		t.Fatalf("alive endpoint status must stay online: %+v", liveStatus)
	}
}

func TestStaleRecovery_RedisErrorDoesNotClose(t *testing.T) {
	t.Parallel()
	_, rows, status := newMem()
	old := time.Now().UTC().Add(-time.Hour)
	row := dompresence.Connection{
		SessionID:        uuid.Must(uuid.NewV7()),
		EndpointType:     dompresence.TypeDMLink,
		EndpointID:       uuid.Must(uuid.NewV7()),
		RouterInstanceID: uuid.Must(uuid.NewV7()),
		ConnectedAt:      old,
		ConnectedEventID: uuid.Must(uuid.NewV7()),
		CreatedAt:        old,
		UpdatedAt:        old,
	}
	_ = rows.Create(context.Background(), row)

	svc := apppresence.NewStaleRecovery(memTx{}, rows, status, memLive{err: errors.New("redis down")}, nil, nil)
	_, err := svc.Recover(context.Background(), apppresence.StaleConfig{
		MinAge:    time.Second,
		BatchSize: 10,
	})
	if err == nil {
		t.Fatal("expected redis error")
	}
	got, err := rows.GetBySessionID(context.Background(), row.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisconnectedAt != nil {
		t.Fatal("must not close when redis fails")
	}
}

func TestStaleRecovery_SkipsYoungRows(t *testing.T) {
	t.Parallel()
	_, rows, status := newMem()
	young := time.Now().UTC().Add(-5 * time.Second)
	row := dompresence.Connection{
		SessionID:        uuid.Must(uuid.NewV7()),
		EndpointType:     dompresence.TypeDMLink,
		EndpointID:       uuid.Must(uuid.NewV7()),
		RouterInstanceID: uuid.Must(uuid.NewV7()),
		ConnectedAt:      young,
		ConnectedEventID: uuid.Must(uuid.NewV7()),
		CreatedAt:        young,
		UpdatedAt:        young,
	}
	_ = rows.Create(context.Background(), row)

	svc := apppresence.NewStaleRecovery(memTx{}, rows, status, memLive{alive: map[uuid.UUID]bool{}}, nil, nil)
	got, err := svc.Recover(context.Background(), apppresence.StaleConfig{
		MinAge:    45 * time.Second,
		BatchSize: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Scanned != 0 || got.Closed != 0 {
		t.Fatalf("young rows must be ignored: %+v", got)
	}
}

func TestParseStaleConfig(t *testing.T) {
	t.Parallel()
	cfg, err := apppresence.ParseStaleConfig([]byte(`{"min_age":"1m","batch_size":25}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MinAge != time.Minute || cfg.BatchSize != 25 {
		t.Fatalf("%+v", cfg)
	}
}
