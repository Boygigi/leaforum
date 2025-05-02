package article

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"github.com/inannan423/leaforum/internal/repository"
)

type KafkaInteractionBatchConsumer struct {
	client sarama.Client
	repo   repository.InteractionRepositoryInterface
}

func NewKafkaInteractionBatchConsumer(client sarama.Client, repo repository.InteractionRepositoryInterface) Consumer {
	return &KafkaInteractionBatchConsumer{
		client: client,
		repo:   repo,
	}
}

func (k *KafkaInteractionBatchConsumer) Start(ctx context.Context) error {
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
func (k *KafkaInteractionBatchConsumer) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

// Cleanup implements the sarama.ConsumerGroupHandler interface
func (k *KafkaInteractionBatchConsumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim implements the sarama.ConsumerGroupHandler interface.
// it processes the messages from the Kafka topic
func (k *KafkaInteractionBatchConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	msgsCh := claim.Messages()
	batch_size := 10

	for {
		// Every 1s, process the messages
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		done := false
		msgs := make([]*sarama.ConsumerMessage, 0, batch_size)
		ts := make([]ViewEvent, 0, batch_size)
		for i := 0; i < batch_size && !done; i++ {
			select {
			case <-ctx.Done():
				done = true
			case msg, ok := <-msgsCh:
				if !ok {
					cancel()
					return nil
				}

				var t ViewEvent
				err := json.Unmarshal(msg.Value, &t)
				if err != nil {
					fmt.Println("Failed to unmarshal message:", err)
					continue
				}

				msgs = append(msgs, msg)
				ts = append(ts, t)
			}
		}

		cancel()

		if len(msgs) == 0 {
			// No messages to process
			continue
		}

		ids := make([]int64, 0, len(ts))
		bizs := make([]string, 0, len(ts))
		for _, t := range ts {
			ids = append(ids, t.ArticleID)
			bizs = append(bizs, "article")
		}

		ctx_1, cancel_1 := context.WithTimeout(context.Background(), time.Second)

		// Process the messages
		err := k.repo.BatchIncrViewCount(ctx_1, bizs, ids)

		if err != nil {
			fmt.Println("Failed to batch increment view count:", err)
			cancel_1()
			continue
		}
		cancel_1()

		for _, msg := range msgs {
			session.MarkMessage(msg, "")
		}
	}
}
