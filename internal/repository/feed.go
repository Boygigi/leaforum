package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/redis/go-redis/v9"
)

// FeedRepository defines feed storage operations
type FeedRepository interface {
	// AddToInbox adds a feed item to user's inbox
	AddToInbox(ctx context.Context, userID int64, item domain.UserFeedItem) error

	// GetInboxForUser gets user's inbox feed (paginated)
	GetInboxForUser(ctx context.Context, userID int64, offset, limit int) ([]domain.UserFeedItem, error)

	// TrimInbox trims user's inbox, keeping only the most recent N items
	TrimInbox(ctx context.Context, userID int64, maxLength int) error

	// AddFeedEvent records a feed event
	AddFeedEvent(ctx context.Context, event domain.FeedEvent) (int64, error)

	// AddToOutbox adds user-generated events to their outbox (for pull model)
	AddToOutbox(ctx context.Context, userID int64, item domain.UserFeedItem) error

	// GetOutboxForUser gets user's outbox (paginated, for pull model)
	GetOutboxForUser(ctx context.Context, userID int64, offset, limit int) ([]domain.UserFeedItem, error)

	// GetFeedEventsSince gets all feed events after specified time (for rebuilding feed)
	GetFeedEventsSince(ctx context.Context, since time.Time, offset, limit int) ([]domain.FeedEvent, error)

	// GetFeedEventByID gets feed event by ID
	GetFeedEventByID(ctx context.Context, id int64) (domain.FeedEvent, error)
}

// CachedFeedRepository implements FeedRepository interface combining DAO and Cache
type CachedFeedRepository struct {
	dao   dao.FeedDAOInterface
	cache cache.FeedCache
}

// GetRedisClient returns Redis client
func (r *CachedFeedRepository) GetRedisClient() redis.Cmdable {
	return r.cache.GetClient()
}

// NewFeedRepository creates a new FeedRepository
func NewFeedRepository(dao dao.FeedDAOInterface, cache cache.FeedCache) FeedRepository {
	return &CachedFeedRepository{
		dao:   dao,
		cache: cache,
	}
}

// AddToInbox adds a feed item to user's inbox
func (r *CachedFeedRepository) AddToInbox(ctx context.Context, userID int64, item domain.UserFeedItem) error {
	return r.cache.AddToInbox(ctx, userID, item)
}

// GetInboxForUser gets user's inbox feed (paginated)
func (r *CachedFeedRepository) GetInboxForUser(ctx context.Context, userID int64, offset, limit int) ([]domain.UserFeedItem, error) {
	return r.cache.GetInboxForUser(ctx, userID, offset, limit)
}

// TrimInbox trims user's inbox, keeping only the most recent N items
func (r *CachedFeedRepository) TrimInbox(ctx context.Context, userID int64, maxLength int) error {
	return r.cache.TrimInbox(ctx, userID, maxLength)
}

// AddFeedEvent records a feed event
func (r *CachedFeedRepository) AddFeedEvent(ctx context.Context, event domain.FeedEvent) (int64, error) {
	// First persist to database
	id, err := r.dao.SaveFeedEvent(ctx, event)
	if err != nil {
		return 0, fmt.Errorf("failed to save to database: %w", err)
	}

	// Update event ID
	event.ID = id

	// Then save to cache
	_, err = r.cache.AddFeedEvent(ctx, event)
	if err != nil {
		// We just log the error but don't interrupt, as data is already persisted to database
		fmt.Printf("Failed to save feed event to cache: %v\n", err)
	}

	return id, nil
}

// AddToOutbox adds user-generated events to their outbox (for pull model)
func (r *CachedFeedRepository) AddToOutbox(ctx context.Context, userID int64, item domain.UserFeedItem) error {
	return r.cache.AddToOutbox(ctx, userID, item)
}

// GetOutboxForUser gets user's outbox (paginated, for pull model)
func (r *CachedFeedRepository) GetOutboxForUser(ctx context.Context, userID int64, offset, limit int) ([]domain.UserFeedItem, error) {
	return r.cache.GetOutboxForUser(ctx, userID, offset, limit)
}

// GetFeedEventsSince gets all feed events after specified time (for rebuilding feed)
func (r *CachedFeedRepository) GetFeedEventsSince(ctx context.Context, since time.Time, offset, limit int) ([]domain.FeedEvent, error) {
	// Get directly from database since we're rebuilding the feed, no need to check cache
	dbEvents, err := r.dao.GetFeedEventsSince(ctx, since, offset, limit)
	if err != nil {
		return nil, err
	}

	// Convert to domain model
	result := make([]domain.FeedEvent, 0, len(dbEvents))
	for _, dbEvent := range dbEvents {
		var content map[string]interface{}
		if err := json.Unmarshal([]byte(dbEvent.Content), &content); err != nil {
			continue // Skip corrupted data
		}

		result = append(result, domain.FeedEvent{
			ID:        dbEvent.ID,
			UserID:    dbEvent.UserID,
			EventType: dbEvent.EventType,
			Content:   content,
			CreatedAt: dbEvent.CreatedAt,
		})
	}

	return result, nil
}

// GetFeedEventByID gets feed event by ID
func (r *CachedFeedRepository) GetFeedEventByID(ctx context.Context, id int64) (domain.FeedEvent, error) {
	// Get directly from database since we're rebuilding the feed, no need to check cache
	dbEvent, err := r.dao.GetFeedEventByID(ctx, id)
	if err != nil {
		return domain.FeedEvent{}, err
	}

	// Convert to domain model
	var content map[string]interface{}
	if err := json.Unmarshal([]byte(dbEvent.Content), &content); err != nil {
		return domain.FeedEvent{}, fmt.Errorf("failed to parse event content: %w", err)
	}

	return domain.FeedEvent{
		ID:        dbEvent.ID,
		UserID:    dbEvent.UserID,
		EventType: dbEvent.EventType,
		Content:   content,
		CreatedAt: dbEvent.CreatedAt,
	}, nil
}
