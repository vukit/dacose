package kafka

import (
	"context"

	kafka "github.com/segmentio/kafka-go"

	"github.com/vukit/dacose/internal/server/config"
	"github.com/vukit/dacose/internal/server/entity"
)

type Kafka struct {
	W *kafka.Writer
}

func NewKafka(cfg config.Kafka) *Kafka {
	return &Kafka{
		W: &kafka.Writer{
			Addr:     kafka.TCP(cfg.Address),
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (k *Kafka) Close() {
	k.W.Close()
}

func (k *Kafka) StoreData(ctx context.Context, data *entity.Data) error {
	err := k.W.WriteMessages(ctx,
		kafka.Message{
			Topic: data.Username,
			Key:   []byte(data.UUID),
			Value: data.Payload,
		},
	)

	return err
}
