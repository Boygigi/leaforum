package domain

import (
	"encoding/json"
	"strconv"
	"time"
)

// FeedEvent 表示一个可能会产生 Feed 的事件
type FeedEvent struct {
	ID        int64                  `json:"id"`
	UserID    int64                  `json:"user_id"`    // 事件发起者
	EventType string                 `json:"event_type"` // 如 "article_published", "user_followed"
	Content   map[string]interface{} `json:"content"`    // 事件具体内容
	CreatedAt time.Time              `json:"created_at"`
}

// UserFeedItem 表示用户收件箱中的一个 Feed 项
type UserFeedItem struct {
	ItemID    string    `json:"item_id"`   // 通常是 "类型:ID" 格式，如 "article:123"
	ItemType  string    `json:"item_type"` // 如 "article", "follow"
	ActorID   int64     `json:"actor_id"`  // 动作发起者ID
	Timestamp time.Time `json:"timestamp"` // 用于排序
	Content   string    `json:"content"`   // JSON 格式的内容摘要
}

// NewUserFeedItem 创建一个新的 UserFeedItem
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

// RenderedFeedItem 表示渲染到前端的 Feed 项
type RenderedFeedItem struct {
	ID        string    `json:"id"`
	ActorName string    `json:"actor_name"` // 动作发起者名称
	ActorID   int64     `json:"actor_id"`   // 动作发起者ID
	Verb      string    `json:"verb"`       // 如 "published", "followed", "liked"
	Object    string    `json:"object"`     // 如 "article", "user"
	ObjectID  int64     `json:"object_id"`  // 对象ID
	Title     string    `json:"title"`      // 标题（如果适用）
	Summary   string    `json:"summary"`    // 内容摘要
	Link      string    `json:"link"`       // 跳转链接
	Timestamp time.Time `json:"timestamp"`  // 事件时间
}
