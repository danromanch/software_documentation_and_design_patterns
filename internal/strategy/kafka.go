package strategy

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
)

type KafkaStrategy struct {
	writer *kafka.Writer
}

func NewKafkaStrategy(broker, topic string) *KafkaStrategy {
	return &KafkaStrategy{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(broker),
			Topic:                  topic,
			AllowAutoTopicCreation: true,
		},
	}
}

func (s *KafkaStrategy) Send(record map[string]string) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return s.writer.WriteMessages(context.Background(), kafka.Message{Value: data})
}

func (s *KafkaStrategy) Close() error {
	return s.writer.Close()
}
