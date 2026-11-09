package policy_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	apppolicy "mavlink-device-management-service/internal/application/policy"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/connection"
	"mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/domain/outbox"
	"mavlink-device-management-service/internal/domain/policy"
)

func TestPublish_SetsPublishedByAndOutboxActor(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	pubs := &memPolicy{}
	events := &memOutbox{}
	svc := apppolicy.NewService(
		&memDMLinks{},
		&memGCSControllers{},
		&memConnections{},
		pubs,
		&memCounters{},
		events,
		memTx{},
		config.OutboxConfig{Enabled: true, EventVersion: 1},
	)
	got, err := svc.Publish(context.Background(), actor)
	if err != nil {
		t.Fatal(err)
	}
	if got.PublishedBy == nil || *got.PublishedBy != actor {
		t.Fatalf("published_by=%v", got.PublishedBy)
	}
	if pubs.last.PublishedBy == nil || *pubs.last.PublishedBy != actor {
		t.Fatalf("stored published_by=%v", pubs.last.PublishedBy)
	}
	if events.last.Envelope.ActorID != actor.String() {
		t.Fatalf("outbox actorId=%q", events.last.Envelope.ActorID)
	}
	cfg, ok := events.last.Envelope.Data.(policy.Message)
	if !ok {
		t.Fatalf("data type=%T", events.last.Envelope.Data)
	}
	if cfg.RouterConfig.DMLink == nil || cfg.RouterConfig.GCSController == nil || cfg.RouterConfig.Connections == nil {
		t.Fatalf("router_config=%+v", cfg.RouterConfig)
	}
}

type memDMLinks struct{}

func (memDMLinks) Create(context.Context, dmlink.Link, []byte, string) error { return nil }
func (memDMLinks) Update(context.Context, dmlink.Link) error                 { return nil }
func (memDMLinks) Get(context.Context, uuid.UUID) (dmlink.Link, error) {
	return dmlink.Link{}, nil
}
func (memDMLinks) GetMaterial(context.Context, uuid.UUID) (dmlink.Link, []byte, string, error) {
	return dmlink.Link{}, nil, "", nil
}
func (memDMLinks) List(context.Context, dmlink.ListFilter) ([]dmlink.Link, int, error) {
	return nil, 0, nil
}
func (memDMLinks) ListAll(context.Context) ([]dmlink.Link, error) { return nil, nil }

type memGCSControllers struct{}

func (memGCSControllers) Create(context.Context, gcscontroller.Controller, []byte, string) error {
	return nil
}
func (memGCSControllers) Update(context.Context, gcscontroller.Controller) error { return nil }
func (memGCSControllers) Get(context.Context, uuid.UUID) (gcscontroller.Controller, error) {
	return gcscontroller.Controller{}, nil
}
func (memGCSControllers) GetMaterial(context.Context, uuid.UUID) (gcscontroller.Controller, []byte, string, error) {
	return gcscontroller.Controller{}, nil, "", nil
}
func (memGCSControllers) List(context.Context, gcscontroller.ListFilter) ([]gcscontroller.Controller, int, error) {
	return nil, 0, nil
}
func (memGCSControllers) ListAll(context.Context) ([]gcscontroller.Controller, error) {
	return nil, nil
}

type memConnections struct{}

func (memConnections) Create(context.Context, connection.Connection) error { return nil }
func (memConnections) Update(context.Context, connection.Connection) error { return nil }
func (memConnections) Get(context.Context, uuid.UUID) (connection.Connection, error) {
	return connection.Connection{}, nil
}
func (memConnections) List(context.Context, connection.ListFilter) ([]connection.ListItem, int, error) {
	return nil, 0, nil
}
func (memConnections) ListAll(context.Context) ([]connection.Connection, error) { return nil, nil }

type memCounters struct{}

func (memCounters) Next(context.Context, string) (int64, error) { return 1, nil }

type memPolicy struct {
	last policy.Publication
}

func (m *memPolicy) Create(_ context.Context, p policy.Publication) error {
	m.last = p
	return nil
}
func (m *memPolicy) Get(context.Context, uuid.UUID) (policy.Publication, error) {
	return policy.Publication{}, nil
}
func (m *memPolicy) List(context.Context, policy.ListFilter) ([]policy.Publication, int, error) {
	return nil, 0, nil
}
func (m *memPolicy) MarkStatus(context.Context, uuid.UUID, string) error { return nil }

type memOutbox struct{ last outbox.Event }

func (m *memOutbox) Save(_ context.Context, ev outbox.Event) error { m.last = ev; return nil }
func (m *memOutbox) ClaimOldestPolicy(context.Context) (outbox.Event, bool, error) {
	return outbox.Event{}, false, nil
}
func (m *memOutbox) MarkPublished(context.Context, []uuid.UUID) error   { return nil }
func (m *memOutbox) MarkRetry(context.Context, uuid.UUID, string) error { return nil }

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
