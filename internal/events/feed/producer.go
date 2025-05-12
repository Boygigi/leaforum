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
	FeedTopic = "feed_events"
)

// EventTypes
const (
	EventTypeArticlePublished = "article_published"
	EventTypeArticleLiked     = "article_liked"
	EventTypeArticleCommented = "article_commented"
	EventTypeArticleCollected = "article_collected"
	EventTypeUserFollowed     = "user_followed"
)

// Producer defines the Feed event producer interface
type Producer interface {
	// ProduceFeedEvent publishes a Feed event
	ProduceFeedEvent(ctx context.Context, event domain.FeedEvent) error

	// Convenience methods for common event types
	ProduceArticlePublishedEvent(ctx context.Context, userID, articleID int64, title string) error
	ProduceArticleLikedEvent(ctx context.Context, userID, articleID, authorID int64) error
	ProduceUserFollowedEvent(ctx context.Context, followerID, followeeID int64) error
	ProduceArticleCommentedEvent(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error
	ProduceArticleCollectedEvent(ctx context.Context, userID, articleID, authorID int64) error
}

// KafkaProducer is a Kafka-based implementation of Producer
type KafkaProducer struct {
	producer sarama.SyncProducer
	repo     repository.FeedRepository // Used to save events to the database
}

// NewKafkaProducer creates a new KafkaProducer
func NewKafkaProducer(producer sarama.SyncProducer, repo repository.FeedRepository) Producer {
	return &KafkaProducer{
		producer: producer,
		repo:     repo,
	}
}

// ProduceFeedEvent publishes a Feed event
func (p *KafkaProducer) ProduceFeedEvent(ctx context.Context, event domain.FeedEvent) error {
	log.Printf("Starting to produce Feed event: Type=%s, UserID=%d", event.EventType, event.UserID)

	// Set creation time
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}

	// First, save the event to the database
	eventID, err := p.repo.AddFeedEvent(ctx, event)
	if err != nil {
		log.Printf("Failed to save Feed event to database: %v", err)
		return err
	}

	log.Printf("Feed event saved to database: ID=%d", eventID)

	// Set event ID
	event.ID = eventID

	// Serialize event
	value, err := json.Marshal(event)
	if err != nil {
		log.Printf("Failed to serialize Feed event: %v", err)
		return err
	}

	// Send to Kafka
	partition, offset, err := p.producer.SendMessage(&sarama.ProducerMessage{
		Topic: FeedTopic,
		Key:   sarama.StringEncoder(event.EventType),
		Value: sarama.ByteEncoder(value),
	})

	if err != nil {
		log.Printf("Failed to send Feed event to Kafka: %v", err)
		return err
	}

	log.Printf("Feed event successfully sent to Kafka: Type=%s, ID=%d, Partition=%d, Offset=%d",
		event.EventType, eventID, partition, offset)

	return err
}

// ProduceArticlePublishedEvent publishes an article published event
func (p *KafkaProducer) ProduceArticlePublishedEvent(ctx context.Context, userID, articleID int64, title string) error {
	log.Printf("Producing article published event: UserID=%d, ArticleID=%d, Title=%s", userID, articleID, title)

	event := domain.FeedEvent{
		UserID:    userID,
		EventType: EventTypeArticlePublished,
		Content: map[string]interface{}{
			"article_id": articleID,
			"title":      title,
			"author_id":  userID,
		},
		CreatedAt: time.Now(),
	}

	return p.ProduceFeedEvent(ctx, event)
}

// ProduceArticleLikedEvent publishes an article liked event
func (p *KafkaProducer) ProduceArticleLikedEvent(ctx context.Context, userID, articleID, authorID int64) error {
	log.Printf("Producing article liked event: LikerUserID=%d, ArticleID=%d, AuthorID=%d", userID, articleID, authorID)

	event := domain.FeedEvent{
		UserID:    userID,
		EventType: EventTypeArticleLiked,
		Content: map[string]interface{}{
			"article_id": articleID,
			"liker_id":   userID,
			"author_id":  authorID,
		},
		CreatedAt: time.Now(),
	}

	return p.ProduceFeedEvent(ctx, event)
}

// ProduceUserFollowedEvent publishes a user followed event
func (p *KafkaProducer) ProduceUserFollowedEvent(ctx context.Context, followerID, followeeID int64) error {
	log.Printf("Producing user followed event: FollowerID=%d, FolloweeID=%d", followerID, followeeID)

	event := domain.FeedEvent{
		UserID:    followerID,
		EventType: EventTypeUserFollowed,
		Content: map[string]interface{}{
			"follower_id": followerID,
			"followee_id": followeeID,
		},
		CreatedAt: time.Now(),
	}

	return p.ProduceFeedEvent(ctx, event)
}

// ProduceArticleCommentedEvent publishes an article commented event
func (p *KafkaProducer) ProduceArticleCommentedEvent(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error {
	log.Printf("Producing article commented event: CommenterUserID=%d, ArticleID=%d, AuthorID=%d, CommentID=%d",
		userID, articleID, authorID, commentID)

	event := domain.FeedEvent{
		UserID:    userID,
		EventType: EventTypeArticleCommented,
		Content: map[string]interface{}{
			"article_id":      articleID,
			"commenter_id":    userID,
			"author_id":       authorID,
			"comment_id":      commentID,
			"comment_content": commentContent,
		},
		CreatedAt: time.Now(),
	}

	return p.ProduceFeedEvent(ctx, event)
}

// ProduceArticleCollectedEvent publishes an article collected event
func (p *KafkaProducer) ProduceArticleCollectedEvent(ctx context.Context, userID, articleID, authorID int64) error {
	log.Printf("Producing article collected event: CollectorUserID=%d, ArticleID=%d, AuthorID=%d", userID, articleID, authorID)

	event := domain.FeedEvent{
		UserID:    userID,
		EventType: EventTypeArticleCollected,
		Content: map[string]interface{}{
			"article_id":   articleID,
			"collector_id": userID,
			"author_id":    authorID,
		},
		CreatedAt: time.Now(),
	}

	return p.ProduceFeedEvent(ctx, event)
}
