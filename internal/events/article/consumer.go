package article

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"github.com/inannan423/leaforum/internal/repository"
)

type Consumer interface {
	Start(ctx context.Context) error
}

type KafkaInteractionConsumer struct {
	client sarama.Client
	repo   repository.InteractionRepositoryInterface
}

func NewKafkaInteractionConsumer(client sarama.Client, repo repository.InteractionRepositoryInterface) Consumer {
	return &KafkaInteractionBatchConsumer{
		client: client,
		repo:   repo,
	}
}

func (k *KafkaInteractionConsumer) Start(ctx context.Context) error {
	cg, err := sarama.NewConsumerGroupFromClient("interactions", k.client)
	if err != nil {
		return err
	}

	go func() {
		err := cg.Consume(ctx, []string{"article_view"}, k)
		if err != nil {
			panic(err)
		}
	}()

	return err
}

// Setup implements the sarama.ConsumerGroupHandler interface
func (k *KafkaInteractionConsumer) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

// Cleanup implements the sarama.ConsumerGroupHandler interface
func (k *KafkaInteractionConsumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim implements the sarama.ConsumerGroupHandler interface.
// it processes the messages from the Kafka topic
func (k *KafkaInteractionConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	msgs := claim.Messages()
	for msg := range msgs {
		var t ViewEvent
		err := json.Unmarshal(msg.Value, &t)
		if err != nil {
			fmt.Println("Failed to unmarshal message:", err)
			session.MarkMessage(msg, "")
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		err = k.repo.IncrViewCount(ctx, "article", t.ArticleID)
		cancel()

		if err != nil {
			fmt.Printf("Failed to increment view count: %v, article_id: %d, user_id: %d\n",
				err, t.ArticleID, t.UserID)
			continue
		}

		session.MarkMessage(msg, "")
	}

	return nil
}
