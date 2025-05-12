package feed

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/IBM/sarama"
	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository"
)

const (
	// ConsumerGroupID is the ID of the Feed consumer group
	ConsumerGroupID = "feed_consumer_group"
	// MaxFanoutBatchSize is the maximum number of followers to process in each batch
	MaxFanoutBatchSize = 1000
	// MaxFollowerForPush is the maximum follower count threshold for using the push model
	// If the follower count exceeds this value, it will not be directly pushed to all followers' inboxes
	MaxFollowerForPush = 100000
)

// Consumer is the Feed event consumer interface
type Consumer interface {
	// Start starts the consumer
	Start(ctx context.Context) error
}

// KafkaFeedConsumer is a Kafka-based Feed event consumer
type KafkaFeedConsumer struct {
	client      sarama.ConsumerGroup
	feedRepo    repository.FeedRepository
	followRepo  repository.FollowRepository
	articleRepo repository.ArticleRepositoryInterface
	userRepo    repository.UserRepositoryInterface
}

// NewKafkaFeedConsumer creates a new KafkaFeedConsumer
func NewKafkaFeedConsumer(
	client sarama.Client,
	feedRepo repository.FeedRepository,
	followRepo repository.FollowRepository,
	articleRepo repository.ArticleRepositoryInterface,
	userRepo repository.UserRepositoryInterface,
) Consumer {
	consumerGroup, err := sarama.NewConsumerGroupFromClient(ConsumerGroupID, client)
	if err != nil {
		panic(err)
	}

	return &KafkaFeedConsumer{
		client:      consumerGroup,
		feedRepo:    feedRepo,
		followRepo:  followRepo,
		articleRepo: articleRepo,
		userRepo:    userRepo,
	}
}

// Start starts the consumer
func (k *KafkaFeedConsumer) Start(ctx context.Context) error {
	log.Printf("Feed consumer starting, subscribing to topic: %s", FeedTopic)
	topics := []string{FeedTopic}
	for {
		select {
		case <-ctx.Done():
			log.Printf("Feed consumer received stop signal, exiting")
			return ctx.Err()
		default:
			log.Printf("Feed consumer starting a new round of consumption")
			err := k.client.Consume(ctx, topics, k)
			if err != nil {
				log.Printf("Feed consumption error: %v, retrying in 5 seconds", err)
				time.Sleep(time.Second * 5) // Wait for a while before retrying after an error
			}
		}
	}
}

// Setup is a hook called before the consumer session starts
func (k *KafkaFeedConsumer) Setup(sarama.ConsumerGroupSession) error {
	log.Printf("Feed consumer session initialized")
	return nil
}

// Cleanup is a hook called after the consumer session ends
func (k *KafkaFeedConsumer) Cleanup(sarama.ConsumerGroupSession) error {
	log.Printf("Feed consumer session cleaned up")
	return nil
}

// ConsumeClaim processes messages received from Kafka
func (k *KafkaFeedConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Printf("Feed consumer starting to process messages for partition %d", claim.Partition())
	for msg := range claim.Messages() {
		log.Printf("Received new Feed event message: offset=%d, partition=%d", msg.Offset, msg.Partition)

		if err := k.processFeedEvent(session.Context(), msg); err != nil {
			log.Printf("Failed to process Feed event: %v", err)
		} else {
			log.Printf("Successfully processed Feed event message: offset=%d, partition=%d", msg.Offset, msg.Partition)
		}

		session.MarkMessage(msg, "")
	}
	return nil
}

// processFeedEvent processes a single Feed event
func (k *KafkaFeedConsumer) processFeedEvent(ctx context.Context, msg *sarama.ConsumerMessage) error {
	// Parse event
	var event domain.FeedEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		log.Printf("Failed to parse Feed event: %v", err)
		return err
	}

	log.Printf("Processing Feed event: type=%s, ID=%d, UserID=%d", event.EventType, event.ID, event.UserID)

	switch event.EventType {
	case EventTypeArticlePublished:
		log.Printf("Starting to process article published event: ID=%d", event.ID)
		err := k.handleArticlePublished(ctx, event)
		if err != nil {
			log.Printf("Article published event processing failed: %v", err)
		} else {
			log.Printf("Article published event processed successfully: ID=%d", event.ID)
		}
		return err

	case EventTypeArticleLiked:
		log.Printf("Starting to process article liked event: ID=%d", event.ID)
		err := k.handleArticleLiked(ctx, event)
		if err != nil {
			log.Printf("Article liked event processing failed: %v", err)
		} else {
			log.Printf("Article liked event processed successfully: ID=%d", event.ID)
		}
		return err

	case EventTypeUserFollowed:
		log.Printf("Starting to process user followed event: ID=%d", event.ID)
		err := k.handleUserFollowed(ctx, event)
		if err != nil {
			log.Printf("User followed event processing failed: %v", err)
		} else {
			log.Printf("User followed event processed successfully: ID=%d", event.ID)
		}
		return err

	case EventTypeArticleCommented:
		log.Printf("Starting to process article commented event: ID=%d", event.ID)
		err := k.handleArticleCommented(ctx, event)
		if err != nil {
			log.Printf("Article commented event processing failed: %v", err)
		} else {
			log.Printf("Article commented event processed successfully: ID=%d", event.ID)
		}
		return err

	case EventTypeArticleCollected:
		log.Printf("Starting to process article collected event: ID=%d", event.ID)
		err := k.handleArticleCollected(ctx, event)
		if err != nil {
			log.Printf("Article collected event processing failed: %v", err)
		} else {
			log.Printf("Article collected event processed successfully: ID=%d", event.ID)
		}
		return err

	default:
		// Unknown event type, ignore
		log.Printf("Received unknown event type: %s, ignored", event.EventType)
		return nil
	}
}

// handleArticlePublished handles article published events
func (k *KafkaFeedConsumer) handleArticlePublished(ctx context.Context, event domain.FeedEvent) error {
	// Get information from the event
	authorID := event.UserID
	articleID, ok := event.Content["article_id"].(float64)
	if !ok {
		log.Printf("Incorrect article published event format: article_id does not exist or format is incorrect")
		return nil // Skip incorrectly formatted events
	}

	log.Printf("Processing article published event: AuthorID=%d, ArticleID=%d", authorID, int64(articleID))

	// Create FeedItem
	item, err := domain.NewUserFeedItem(
		"article",
		int64(articleID),
		authorID,
		event.CreatedAt,
		map[string]interface{}{
			"type":       "article_published",
			"article_id": articleID,
			"author_id":  authorID,
		},
	)
	if err != nil {
		log.Printf("Failed to create Feed item: %v", err)
		return err
	}

	if err := k.feedRepo.AddToOutbox(ctx, authorID, item); err != nil {
		log.Printf("Failed to add to outbox: %v", err)
		return err
	}
	log.Printf("Added to author's (ID=%d) outbox", authorID)

	// 2. Get the author's follower count
	followerStats, err := k.followRepo.GetStatistics(ctx, authorID)
	if err != nil {
		log.Printf("Failed to get follower statistics: %v", err)
		return err
	}
	log.Printf("Author's (ID=%d) follower count: %d", authorID, followerStats.Followers)

	// If the follower count exceeds the threshold, do not use the push model, rely on the pull model
	if followerStats.Followers > MaxFollowerForPush {
		// For users with many followers, only push to a portion of active followers, or don't push at all
		log.Printf("User %d has many followers (Followers: %d), not performing full push", authorID, followerStats.Followers)
		return nil
	}

	// 3. Get the author's follower list and push
	offset := int64(0)
	limit := int64(MaxFanoutBatchSize)

	totalFanoutCount := 0
	for {
		followers, err := k.followRepo.GetFollowerList(ctx, authorID, offset, limit)
		if err != nil {
			log.Printf("Failed to get follower list: %v", err)
			return err
		}

		if len(followers) == 0 {
			log.Printf("No more followers, push ended")
			break // No more followers
		}

		log.Printf("Starting to push Feed to %d followers", len(followers))

		// Batch push to followers' inboxes
		successCount := 0
		for _, follower := range followers {
			if err := k.feedRepo.AddToInbox(ctx, follower.Follower, item); err != nil {
				log.Printf("Failed to push to user %d's inbox: %v", follower.Follower, err)
				continue
			}
			successCount++
		}

		totalFanoutCount += successCount
		log.Printf("Successfully pushed to %d/%d followers", successCount, len(followers))

		if len(followers) < int(limit) {
			log.Printf("Follower batch is not full, push ended")
			break // No more followers
		}

		offset += limit
	}

	log.Printf("Article published event processing complete, pushed to %d followers in total", totalFanoutCount)

	return nil
}

// handleArticleLiked handles article liked events
func (k *KafkaFeedConsumer) handleArticleLiked(ctx context.Context, event domain.FeedEvent) error {
	// Get information from the event
	likerID := event.UserID
	articleID, _ := event.Content["article_id"].(float64)
	authorID, _ := event.Content["author_id"].(float64)

	// Create FeedItem
	item, err := domain.NewUserFeedItem(
		"like",
		int64(articleID),
		likerID,
		event.CreatedAt,
		map[string]interface{}{
			"type":       "article_liked",
			"article_id": articleID,
			"liker_id":   likerID,
			"author_id":  authorID,
		},
	)
	if err != nil {
		return err
	}

	// Add the event to the liked article author's inbox (notify author only)
	return k.feedRepo.AddToInbox(ctx, int64(authorID), item)
}

// handleUserFollowed handles user followed events
func (k *KafkaFeedConsumer) handleUserFollowed(ctx context.Context, event domain.FeedEvent) error {
	// Get information from the event
	followerID := event.UserID
	followeeID, _ := event.Content["followee_id"].(float64)

	// Create FeedItem
	item, err := domain.NewUserFeedItem(
		"follow",
		int64(followeeID), // Use followee ID as item ID
		followerID,
		event.CreatedAt,
		map[string]interface{}{
			"type":        "user_followed",
			"follower_id": followerID,
			"followee_id": followeeID,
		},
	)
	if err != nil {
		return err
	}

	if err := k.feedRepo.AddToInbox(ctx, int64(followeeID), item); err != nil {
		return err
	}

	return nil
}

// handleArticleCommented handles article commented events
func (k *KafkaFeedConsumer) handleArticleCommented(ctx context.Context, event domain.FeedEvent) error {
	// Get information from the event
	commenterID := event.UserID
	articleID, _ := event.Content["article_id"].(float64)
	commentID, _ := event.Content["comment_id"].(float64)
	commentContent, _ := event.Content["comment_content"].(string)
	authorID, _ := event.Content["author_id"].(float64)

	// Truncate comment content (if too long)
	if len(commentContent) > 50 {
		commentContent = commentContent[:50] + "..."
	}

	// Create FeedItem
	item, err := domain.NewUserFeedItem(
		"comment",
		int64(commentID),
		commenterID,
		event.CreatedAt,
		map[string]interface{}{
			"type":            "article_commented",
			"article_id":      articleID,
			"commenter_id":    commenterID,
			"author_id":       authorID,
			"comment_id":      commentID,
			"comment_content": commentContent,
		},
	)
	if err != nil {
		return err
	}

	// Add the comment event to the commented article author's inbox (notify author only)
	// If the commenter is the author, no additional notification is needed
	if commenterID != int64(authorID) {
		return k.feedRepo.AddToInbox(ctx, int64(authorID), item)
	}

	return nil
}

// handleArticleCollected handles article collected events
func (k *KafkaFeedConsumer) handleArticleCollected(ctx context.Context, event domain.FeedEvent) error {
	// Get information from the event
	collectorID := event.UserID
	articleID, _ := event.Content["article_id"].(float64)
	authorID, _ := event.Content["author_id"].(float64)

	// Create FeedItem
	item, err := domain.NewUserFeedItem(
		"collect",
		int64(articleID),
		collectorID,
		event.CreatedAt,
		map[string]interface{}{
			"type":         "article_collected",
			"article_id":   articleID,
			"collector_id": collectorID,
			"author_id":    authorID,
		},
	)
	if err != nil {
		return err
	}

	// Add the collection event to the article author's inbox (notify author only)
	// If the collector is the author, no additional notification is needed
	if collectorID != int64(authorID) {
		return k.feedRepo.AddToInbox(ctx, int64(authorID), item)
	}

	return nil
}
