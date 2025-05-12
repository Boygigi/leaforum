package dao

import (
	"context"
	"encoding/json"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"gorm.io/gorm"
)

// FeedDAOInterface defines the interface for Feed DAO
type FeedDAOInterface interface {
	// SaveFeedEvent saves a Feed event to the database
	SaveFeedEvent(ctx context.Context, event domain.FeedEvent) (int64, error)

	// GetFeedEventByID gets a Feed event by ID
	GetFeedEventByID(ctx context.Context, id int64) (FeedEvent, error)

	// GetFeedEventsSince gets all Feed events since a specified time
	GetFeedEventsSince(ctx context.Context, since time.Time, offset, limit int) ([]FeedEvent, error)

	// GetFeedEventsForUser gets Feed events for a specified user
	GetFeedEventsForUser(ctx context.Context, userID int64, offset, limit int) ([]FeedEvent, error)
}

// FeedEvent is the database model for Feed events
type FeedEvent struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	UserID    int64     `gorm:"column:user_id;type:int(11);not null;index"`
	EventType string    `gorm:"column:event_type;type:varchar(50);not null;index"`
	Content   string    `gorm:"column:content;type:text;not null"` // Stored in JSON format
	CreatedAt time.Time `gorm:"column:created_at;not null;index"`
}

// GORMFeedDAO is a GORM-based implementation of Feed DAO
type GORMFeedDAO struct {
	db *gorm.DB
}

// NewGORMFeedDAO creates a new GORM Feed DAO
func NewGORMFeedDAO(db *gorm.DB) FeedDAOInterface {
	return &GORMFeedDAO{
		db: db,
	}
}

// SaveFeedEvent saves a Feed event to the database
func (g *GORMFeedDAO) SaveFeedEvent(ctx context.Context, event domain.FeedEvent) (int64, error) {
	// Convert domain model to database model
	contentJSON, err := json.Marshal(event.Content)
	if err != nil {
		return 0, err
	}

	feedEvent := FeedEvent{
		UserID:    event.UserID,
		EventType: event.EventType,
		Content:   string(contentJSON),
		CreatedAt: event.CreatedAt,
	}

	// Save to database
	result := g.db.WithContext(ctx).Create(&feedEvent)
	if result.Error != nil {
		return 0, result.Error
	}

	return feedEvent.ID, nil
}

// GetFeedEventByID gets a Feed event by ID
func (g *GORMFeedDAO) GetFeedEventByID(ctx context.Context, id int64) (FeedEvent, error) {
	var feedEvent FeedEvent
	result := g.db.WithContext(ctx).First(&feedEvent, id)
	return feedEvent, result.Error
}

// GetFeedEventsSince gets all Feed events since a specified time
func (g *GORMFeedDAO) GetFeedEventsSince(ctx context.Context, since time.Time, offset, limit int) ([]FeedEvent, error) {
	var events []FeedEvent
	result := g.db.WithContext(ctx).
		Where("created_at >= ?", since).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&events)

	return events, result.Error
}

// GetFeedEventsForUser gets Feed events for a specified user
func (g *GORMFeedDAO) GetFeedEventsForUser(ctx context.Context, userID int64, offset, limit int) ([]FeedEvent, error) {
	var events []FeedEvent
	result := g.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&events)

	return events, result.Error
}
