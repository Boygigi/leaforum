package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/inannan423/leaforum/internal/service"
)

type PaymentEventConsumer struct {
	client sarama.Client
	svc    service.RewardServiceInterface
}

func (r *PaymentEventConsumer) Start() error {
	cg, err := sarama.NewConsumerGroupFromClient("reward",
		r.client)
	if err != nil {
		return err
	}
	go func() {
		err := cg.Consume(context.Background(),
			[]string{"payment_events"}, r)
		if err != nil {
			fmt.Println("Error consuming messages:", err)
		}
	}()
	return err
}

// Setup implements sarama.ConsumerGroupHandler interface
func (r *PaymentEventConsumer) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

// Cleanup implements sarama.ConsumerGroupHandler interface
func (r *PaymentEventConsumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim implements sarama.ConsumerGroupHandler interface
func (r *PaymentEventConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var evt PaymentEvent
		err := json.Unmarshal(msg.Value, &evt)
		if err != nil {
			fmt.Println("Failed to unmarshal message:", err)
			session.MarkMessage(msg, "")
			continue
		}

		err = r.Consume(msg, evt)
		if err != nil {
			fmt.Println("Failed to consume message:", err)
			continue
		}

		session.MarkMessage(msg, "")
	}
	return nil
}

func (r *PaymentEventConsumer) Consume(
	msg *sarama.ConsumerMessage,
	evt PaymentEvent) error {
	if !strings.HasPrefix(evt.BizTradeNo, "reward") {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	return r.svc.UpdateReward(ctx, evt.BizTradeNo, evt.ToRewardDomainStatus())
}
