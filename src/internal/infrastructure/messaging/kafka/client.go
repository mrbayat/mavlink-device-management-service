package kafka

import (
	"errors"
	"strings"

	"github.com/IBM/sarama"

	"mavlink-device-management-service/internal/config"
)

var errNoBrokers = errors.New("kafka: no brokers")

// Client is a broker connection used only for reachability.
type Client struct {
	inner sarama.Client
}

func newSaramaConfig(cfg *config.Config) *sarama.Config {
	sc := sarama.NewConfig()
	sc.Net.DialTimeout = cfg.Kafka.DialTimeout.Duration()
	sc.Net.ReadTimeout = cfg.Kafka.DialTimeout.Duration()
	sc.Net.WriteTimeout = cfg.Kafka.DialTimeout.Duration()
	sc.Version = sarama.V2_8_0_0
	sc.Consumer.Return.Errors = true
	sc.Consumer.Offsets.Initial = sarama.OffsetOldest
	sc.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.NewBalanceStrategyRange()}
	if cfg.Secrets.KafkaUsername != "" && cfg.Secrets.KafkaPassword != "" {
		sc.Net.SASL.Enable = true
		sc.Net.SASL.Handshake = true
		sc.Net.SASL.Mechanism = sarama.SASLTypePlaintext
		sc.Net.SASL.User = cfg.Secrets.KafkaUsername
		sc.Net.SASL.Password = cfg.Secrets.KafkaPassword
	}
	return sc
}

// Open dials the brokers and reads metadata. It does not create topics or messages.
func Open(cfg *config.Config) (*Client, error) {
	brokers := splitBrokers(cfg.Secrets.KafkaBrokers)
	if len(brokers) == 0 {
		return nil, errNoBrokers
	}
	c, err := sarama.NewClient(brokers, newSaramaConfig(cfg))
	if err != nil {
		return nil, err
	}
	if len(c.Brokers()) == 0 {
		_ = c.Close()
		return nil, errors.New("kafka: no reachable brokers")
	}
	return &Client{inner: c}, nil
}

// Close drops the broker client.
func (c *Client) Close() error {
	if c == nil || c.inner == nil {
		return nil
	}
	return c.inner.Close()
}

func splitBrokers(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
