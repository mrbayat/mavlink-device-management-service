package kafka

import (
	"errors"
	"strings"

	"github.com/IBM/sarama"

	"mavlink-device-management-service/internal/config"
)

// EnsureTopic creates topic when it is missing. One partition keeps policy
// revisions in a single order. Replication follows the broker count so a
// one-broker lab and a larger cluster both accept the topic. An existing
// topic is left unchanged.
func EnsureTopic(cfg *config.Config, topic string) (bool, error) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return false, errors.New("kafka: empty topic")
	}
	brokers := splitBrokers(cfg.Secrets.KafkaBrokers)
	if len(brokers) == 0 {
		return false, errNoBrokers
	}
	sc := newSaramaConfig(cfg)
	sc.Metadata.AllowAutoTopicCreation = false
	admin, err := sarama.NewClusterAdmin(brokers, sc)
	if err != nil {
		return false, err
	}
	defer admin.Close()

	nodes, _, err := admin.DescribeCluster()
	if err != nil {
		return false, err
	}
	if len(nodes) == 0 {
		return false, errors.New("kafka: no reachable brokers")
	}
	err = admin.CreateTopic(topic, &sarama.TopicDetail{
		NumPartitions:     1,
		ReplicationFactor: int16(len(nodes)),
	}, false)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, sarama.ErrTopicAlreadyExists) {
		return false, nil
	}
	return false, err
}
