package domain

import (
	"encoding/json"
	"strconv"
	"time"
)

// FeedEvent represents an event that may generate a Feed
type FeedEvent struct {
	ID        int64                  `json:"id"`
	UserID    int64                  `json:"user_id"`    // Event initiator
	EventType string                 `json:"event_type"` // e.g., "article_published", "user_followed"
	Content   map[string]interface{} `json:"content"`    // Specific event content
	CreatedAt time.Time              `json:"created_at"`
}

// UserFeedItem represents a Feed item in a user's inbox
type UserFeedItem struct {
	ItemID    string    `json:"item_id"`   // Usually in "type:ID" format, e.g., "article:123"
	ItemType  string    `json:"item_type"` // e.g., "article", "follow"
	ActorID   int64     `json:"actor_id"`  // ID of the action initiator
	Timestamp time.Time `json:"timestamp"` // Used for sorting
	Content   string    `json:"content"`   // Content summary in JSON format
}

// NewUserFeedItem creates a new UserFeedItem
func NewUserFeedItem(itemType string, itemID int64, actorID int64, timestamp time.Time, content map[string]interface{}) (UserFeedItem, error) {
	contentJSON, err := json.Marshal(content)
	if err != nil {
		return UserFeedItem{}, err
	}

	return UserFeedItem{
		ItemID:    itemType + ":" + strconv.FormatInt(itemID, 10),
		ItemType:  itemType,
		ActorID:   actorID,
		Timestamp: timestamp,
		Content:   string(contentJSON),
	}, nil
}

// RenderedFeedItem represents a Feed item rendered for the frontend
type RenderedFeedItem struct {
	ID        string    `json:"id"`
	ActorName string    `json:"actor_name"` // Name of the action initiator
	ActorID   int64     `json:"actor_id"`   // ID of the action initiator
	Verb      string    `json:"verb"`       // e.g., "published", "followed", "liked"
	Object    string    `json:"object"`     // e.g., "article", "user"
	ObjectID  int64     `json:"object_id"`  // Object ID
	Title     string    `json:"title"`      // Title (if applicable)
	Summary   string    `json:"summary"`    // Content summary
	Link      string    `json:"link"`       // Redirect link
	Timestamp time.Time `json:"timestamp"`  // Event timestamp
}
