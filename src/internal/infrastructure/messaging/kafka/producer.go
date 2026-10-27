package kafka

import (
	"context"

	"github.com/IBM/sarama"

	"mavlink-device-management-service/internal/config"
)

// Producer sends one message. It does not create topics.
type Producer struct {
	inner sarama.SyncProducer
}

// NewProducer uses the same brokers and SASL as the health client.
func NewProducer(cfg *config.Config) (*Producer, error) {
	brokers := splitBrokers(cfg.Secrets.KafkaBrokers)
	if len(brokers) == 0 {
		return nil, errNoBrokers
	}
	sc := newSaramaConfig(cfg)
	sc.Producer.Return.Successes = true
	sc.Producer.RequiredAcks = sarama.WaitForAll
	sc.Producer.Retry.Max = 3
	sc.Metadata.AllowAutoTopicCreation = false
	p, err := sarama.NewSyncProducer(brokers, sc)
	if err != nil {
		return nil, err
	}
	return &Producer{inner: p}, nil
}

// Publish writes key and value to topic.
func (p *Producer) Publish(_ context.Context, topic string, key, value []byte) error {
	_, _, err := p.inner.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.ByteEncoder(key),
		Value: sarama.ByteEncoder(value),
	})
	return err
}

// Close drops the producer.
func (p *Producer) Close() error {
	if p == nil || p.inner == nil {
		return nil
	}
	return p.inner.Close()
}
