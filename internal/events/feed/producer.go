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

// Producer 定义 Feed 事件生产者接口
type Producer interface {
	// ProduceFeedEvent 发布一个 Feed 事件
	ProduceFeedEvent(ctx context.Context, event domain.FeedEvent) error

	// 便捷方法，用于常见的事件类型
	ProduceArticlePublishedEvent(ctx context.Context, userID, articleID int64, title string) error
	ProduceArticleLikedEvent(ctx context.Context, userID, articleID, authorID int64) error
	ProduceUserFollowedEvent(ctx context.Context, followerID, followeeID int64) error
	ProduceArticleCommentedEvent(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error
	ProduceArticleCollectedEvent(ctx context.Context, userID, articleID, authorID int64) error
}

// KafkaProducer 基于 Kafka 实现的 Producer
type KafkaProducer struct {
	producer sarama.SyncProducer
	repo     repository.FeedRepository // 用于将事件保存到数据库
}

// NewKafkaProducer 创建一个新的 KafkaProducer
func NewKafkaProducer(producer sarama.SyncProducer, repo repository.FeedRepository) Producer {
	return &KafkaProducer{
		producer: producer,
		repo:     repo,
	}
}

// ProduceFeedEvent 发布一个 Feed 事件
func (p *KafkaProducer) ProduceFeedEvent(ctx context.Context, event domain.FeedEvent) error {
	log.Printf("📤 开始生产 Feed 事件: 类型=%s, 用户ID=%d", event.EventType, event.UserID)

	// 设置创建时间
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}

	// 先将事件保存到数据库
	eventID, err := p.repo.AddFeedEvent(ctx, event)
	if err != nil {
		log.Printf("❌ Feed 事件保存到数据库失败: %v", err)
		return err
	}

	log.Printf("✅ Feed 事件已保存到数据库: ID=%d", eventID)

	// 设置事件 ID
	event.ID = eventID

	// 序列化事件
	value, err := json.Marshal(event)
	if err != nil {
		log.Printf("❌ Feed 事件序列化失败: %v", err)
		return err
	}

	// 发送到 Kafka
	partition, offset, err := p.producer.SendMessage(&sarama.ProducerMessage{
		Topic: FeedTopic,
		Key:   sarama.StringEncoder(event.EventType),
		Value: sarama.ByteEncoder(value),
	})

	if err != nil {
		log.Printf("❌ Feed 事件发送到 Kafka 失败: %v", err)
		return err
	}

	log.Printf("✅ Feed 事件成功发送到 Kafka: 类型=%s, ID=%d, 分区=%d, 偏移=%d",
		event.EventType, eventID, partition, offset)

	return err
}

// ProduceArticlePublishedEvent 发布文章发布事件
func (p *KafkaProducer) ProduceArticlePublishedEvent(ctx context.Context, userID, articleID int64, title string) error {
	log.Printf("📝 生产文章发布事件: 用户ID=%d, 文章ID=%d, 标题=%s", userID, articleID, title)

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

// ProduceArticleLikedEvent 发布文章点赞事件
func (p *KafkaProducer) ProduceArticleLikedEvent(ctx context.Context, userID, articleID, authorID int64) error {
	log.Printf("👍 生产文章点赞事件: 点赞用户ID=%d, 文章ID=%d, 作者ID=%d", userID, articleID, authorID)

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

// ProduceUserFollowedEvent 发布用户关注事件
func (p *KafkaProducer) ProduceUserFollowedEvent(ctx context.Context, followerID, followeeID int64) error {
	log.Printf("👥 生产用户关注事件: 关注者ID=%d, 被关注者ID=%d", followerID, followeeID)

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

// ProduceArticleCommentedEvent 发布文章评论事件
func (p *KafkaProducer) ProduceArticleCommentedEvent(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error {
	log.Printf("💬 生产文章评论事件: 评论用户ID=%d, 文章ID=%d, 作者ID=%d, 评论ID=%d",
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

// ProduceArticleCollectedEvent 发布文章收藏事件
func (p *KafkaProducer) ProduceArticleCollectedEvent(ctx context.Context, userID, articleID, authorID int64) error {
	log.Printf("⭐ 生产文章收藏事件: 收藏用户ID=%d, 文章ID=%d, 作者ID=%d", userID, articleID, authorID)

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
