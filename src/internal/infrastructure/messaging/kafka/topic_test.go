package kafka

import (
	"errors"
	"testing"

	"github.com/IBM/sarama"
)

func TestEnsureTopicRejectsEmptyName(t *testing.T) {
	if _, err := EnsureTopic(nil, "  "); err == nil {
		t.Fatal("empty topic accepted")
	}
}

func TestTopicAlreadyExists(t *testing.T) {
	msg := "Topic 'mavlink.router.policy.events' already exists."
	err := &sarama.TopicError{Err: sarama.ErrTopicAlreadyExists, ErrMsg: &msg}
	if !errors.Is(err, sarama.ErrTopicAlreadyExists) {
		t.Fatal("existing topic must be success")
	}
	if errors.Is(sarama.ErrUnknownTopicOrPartition, sarama.ErrTopicAlreadyExists) {
		t.Fatal("missing topic treated as existing")
	}
}

func TestPresenceTopicAlreadyExists(t *testing.T) {
	msg := "Topic 'mavlink.router.presence.events' already exists."
	err := &sarama.TopicError{Err: sarama.ErrTopicAlreadyExists, ErrMsg: &msg}
	if !errors.Is(err, sarama.ErrTopicAlreadyExists) {
		t.Fatal("existing presence topic must be success")
	}
}
