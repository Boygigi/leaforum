package payment

import (
	"context"
	"encoding/json"

	"github.com/IBM/sarama"
	"github.com/inannan423/leaforum/internal/domain"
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

func (p PaymentEvent) ToRewardDomainStatus() domain.RewardStatus {
	switch p.Status {
	case 1:
		return domain.RewardStatusInit
	case 2:
		return domain.RewardStatusPaid
	case 3, 4:
		return domain.RewardStatusFailed
	}
	return domain.RewardStatusUnknown
}
