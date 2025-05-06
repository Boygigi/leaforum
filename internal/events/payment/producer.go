package payment

import (
	"context"
	"encoding/json"

	"github.com/IBM/sarama"
)

type PaymentProducerInterface interface {
	ProducePaymentEvent(ctx context.Context, evt PaymentEvent) error
}

type SaramaPaymentProducer struct {
	producer sarama.SyncProducer
}

func NewSaramaPaymentProducer(producer sarama.SyncProducer) PaymentProducerInterface {
	return &SaramaPaymentProducer{producer: producer}
}

func (s *SaramaPaymentProducer) ProducePaymentEvent(ctx context.Context, evt PaymentEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	_, _, err = s.producer.SendMessage(&sarama.ProducerMessage{
		Key:   sarama.StringEncoder(evt.BizTradeNo),
		Topic: evt.Topic(),
		Value: sarama.ByteEncoder(data),
	})
	return err
}
