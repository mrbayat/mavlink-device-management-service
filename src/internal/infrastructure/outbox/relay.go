package outbox

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/outbox"
	"mavlink-device-management-service/internal/domain/policy"
	"mavlink-device-management-service/internal/domain/port"
)

// Publisher sends one Kafka message. It does not create topics.
type Publisher interface {
	Publish(ctx context.Context, topic string, key, value []byte) error
}

// Relay claims pending rows and publishes them.
type Relay struct {
	tx        port.Tx
	repo      port.OutboxRepository
	pubs      port.PolicyRepository
	publisher Publisher
	cfg       config.OutboxConfig

	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewRelay wires the pool transaction, repository, and producer.
func NewRelay(tx port.Tx, repo port.OutboxRepository, pubs port.PolicyRepository, publisher Publisher, cfg config.OutboxConfig) *Relay {
	return &Relay{tx: tx, repo: repo, pubs: pubs, publisher: publisher, cfg: cfg}
}

// Start runs the poll loop until Stop.
func (r *Relay) Start(parent context.Context) {
	if r == nil {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	r.cancel = cancel
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		r.loop(ctx)
	}()
	slog.Info("outbox relay started", "topic", r.cfg.Topic, "policy_topic", r.cfg.PolicyTopic, "batch_size", r.cfg.BatchSize)
}

// Stop waits for the current poll to finish.
func (r *Relay) Stop() {
	if r == nil || r.cancel == nil {
		return
	}
	r.cancel()
	r.wg.Wait()
}

func (r *Relay) loop(ctx context.Context) {
	ticker := time.NewTicker(r.cfg.PollInterval.Duration())
	defer ticker.Stop()
	r.pollOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			slog.Info("outbox relay stopped")
			return
		case <-ticker.C:
			r.pollOnce(ctx)
		}
	}
}

func (r *Relay) pollOnce(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	err := r.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := r.publishRegular(ctx); err != nil {
			return err
		}
		return r.publishOldestPolicy(ctx)
	})
	if err != nil && ctx.Err() == nil {
		slog.Error("outbox relay poll", "err", err.Error())
	}
}

func (r *Relay) publishRegular(ctx context.Context) error {
	events, err := r.repo.ClaimPending(ctx, r.cfg.BatchSize)
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return nil
	}
	published := make([]uuid.UUID, 0, len(events))
	types := make([]string, 0, len(events))
	for _, ev := range events {
		if err := r.publishOne(ctx, ev); err != nil {
			if markErr := r.repo.MarkFailed(ctx, ev.ID, err.Error(), r.cfg.MaxAttempts); markErr != nil {
				return markErr
			}
			slog.Error("outbox relay", "event_type", ev.EventType, "topic", r.cfg.Topic)
			continue
		}
		published = append(published, ev.ID)
		types = append(types, ev.EventType)
	}
	if len(published) == 0 {
		return nil
	}
	if err := r.repo.MarkPublished(ctx, published); err != nil {
		return err
	}
	slog.Info("outbox relay", "published", len(published), "event_type", types, "topic", r.cfg.Topic)
	return nil
}

func (r *Relay) publishOldestPolicy(ctx context.Context) error {
	ev, ok, err := r.repo.ClaimOldestPolicy(ctx)
	if err != nil || !ok {
		return err
	}
	if err := r.publishPolicy(ctx, ev); err != nil {
		if markErr := r.repo.MarkRetry(ctx, ev.ID, err.Error()); markErr != nil {
			return markErr
		}
		if r.pubs != nil {
			if markErr := r.pubs.MarkStatus(ctx, ev.AggregateID, policy.StatusFailed); markErr != nil {
				return markErr
			}
		}
		slog.Error("outbox relay", "revision", ev.PartitionKey, "status", policy.StatusFailed, "topic", r.cfg.PolicyTopic)
		return nil
	}
	if err := r.repo.MarkPublished(ctx, []uuid.UUID{ev.ID}); err != nil {
		return err
	}
	if r.pubs != nil {
		if err := r.pubs.MarkStatus(ctx, ev.AggregateID, policy.StatusPublished); err != nil {
			return err
		}
	}
	slog.Info("outbox relay", "revision", ev.PartitionKey, "status", policy.StatusPublished, "topic", r.cfg.PolicyTopic)
	return nil
}

func (r *Relay) publishPolicy(ctx context.Context, ev outbox.Event) error {
	body, err := json.Marshal(ev.Envelope.Data)
	if err != nil {
		return err
	}
	return r.publisher.Publish(ctx, r.cfg.PolicyTopic, []byte(ev.PartitionKey), body)
}

func (r *Relay) publishOne(ctx context.Context, ev outbox.Event) error {
	body, err := json.Marshal(wireMessage{
		ID:        ev.Envelope.EventID,
		Action:    ev.EventType,
		Data:      ev.Envelope.Data,
		Timestamp: ev.Envelope.OccurredAt.UTC(),
		Metadata: wireMeta{
			AggregateType: ev.Envelope.AggregateType,
			AggregateID:   ev.Envelope.AggregateID,
			ActorID:       ev.Envelope.ActorID,
			EventVersion:  ev.Envelope.EventVersion,
		},
	})
	if err != nil {
		return err
	}
	return r.publisher.Publish(ctx, r.cfg.Topic, []byte(ev.PartitionKey), body)
}

type wireMessage struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	Data      any       `json:"data"`
	Timestamp time.Time `json:"timestamp"`
	Metadata  wireMeta  `json:"metadata"`
}

type wireMeta struct {
	AggregateType string `json:"aggregateType"`
	AggregateID   string `json:"aggregateId"`
	ActorID       string `json:"actorId"`
	EventVersion  int    `json:"eventVersion"`
}
