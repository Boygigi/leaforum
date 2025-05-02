package article

import (
	"context"
	"encoding/json"

	"github.com/IBM/sarama"
)

type Producer interface {
	ProducerViewEvent(ctx context.Context, evt ViewEvent) error
}

type KafkaProducer struct {
	producer sarama.SyncProducer
}

type ViewEvent struct {
	UserID    int64
	ArticleID int64
}

func NewKafkaProducer(producer sarama.SyncProducer) Producer {
	return &KafkaProducer{producer: producer}
}

// ProducerViewEvent sends a view event to the Kafka topic "article_view"
func (k *KafkaProducer) ProducerViewEvent(ctx context.Context, evt ViewEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	_, _, err = k.producer.SendMessage(&sarama.ProducerMessage{
		Topic: "article_view",
		Value: sarama.ByteEncoder(data),
	})

	return err
}
