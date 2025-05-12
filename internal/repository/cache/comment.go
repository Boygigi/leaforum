package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/inannan423/leaforum/internal/repository/dao"
)

const (
	// commentCacheKeyPrefix is the prefix for comment cache
	commentCacheKeyPrefix = "comment:"
	// commentListCacheKeyPrefix is the prefix for comment list cache (by resource)
	commentListCacheKeyPrefix = "comment:list:"
	// hotCommentCacheKeyPrefix is the prefix for hot comment cache
	hotCommentCacheKeyPrefix = "comment:hot:"
)

// CommentCache is the interface for comment cache
type CommentCache interface {
	// GetComment gets comment cache
	GetComment(ctx context.Context, id int64) (dao.Comment, error)
	// SetComment sets comment cache
	SetComment(ctx context.Context, comment dao.Comment, expiration time.Duration) error
	// DelComment deletes comment cache
	DelComment(ctx context.Context, id int64) error

	// GetHotComments gets hot comments cache
	GetHotComments(ctx context.Context, biz string, bizID int64) ([]dao.Comment, error)
	// SetHotComments sets hot comments cache
	SetHotComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment, expiration time.Duration) error
	// DelHotComments deletes hot comments cache
	DelHotComments(ctx context.Context, biz string, bizID int64) error

	// PreloadComments preloads the first three comments of an article and their sub-comments
	PreloadComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment) error
}

// RedisCommentCache is a Redis implementation of comment cache
type RedisCommentCache struct {
	client redis.Cmdable
}

// NewRedisCommentCache creates a new RedisCommentCache
func NewRedisCommentCache(client redis.Cmdable) CommentCache {
	return &RedisCommentCache{
		client: client,
	}
}

// getCommentKey generates the cache key for a comment
func getCommentKey(id int64) string {
	return fmt.Sprintf("%s%d", commentCacheKeyPrefix, id)
}

// getHotCommentKey generates the cache key for hot comments
func getHotCommentKey(biz string, bizID int64) string {
	return fmt.Sprintf("%s%s:%d", hotCommentCacheKeyPrefix, biz, bizID)
}

// GetComment gets comment cache
func (c *RedisCommentCache) GetComment(ctx context.Context, id int64) (dao.Comment, error) {
	key := getCommentKey(id)
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return dao.Comment{}, err
	}

	var comment dao.Comment
	err = json.Unmarshal([]byte(val), &comment)
	return comment, err
}

// SetComment sets comment cache
func (c *RedisCommentCache) SetComment(ctx context.Context, comment dao.Comment, expiration time.Duration) error {
	key := getCommentKey(comment.ID)
	val, err := json.Marshal(comment)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, val, expiration).Err()
}

// DelComment deletes comment cache
func (c *RedisCommentCache) DelComment(ctx context.Context, id int64) error {
	key := getCommentKey(id)
	return c.client.Del(ctx, key).Err()
}

// GetHotComments gets hot comments cache
func (c *RedisCommentCache) GetHotComments(ctx context.Context, biz string, bizID int64) ([]dao.Comment, error) {
	key := getHotCommentKey(biz, bizID)
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var comments []dao.Comment
	err = json.Unmarshal([]byte(val), &comments)
	return comments, err
}

// SetHotComments sets hot comments cache
func (c *RedisCommentCache) SetHotComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment, expiration time.Duration) error {
	key := getHotCommentKey(biz, bizID)
	val, err := json.Marshal(comments)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, val, expiration).Err()
}

// DelHotComments deletes hot comments cache
func (c *RedisCommentCache) DelHotComments(ctx context.Context, biz string, bizID int64) error {
	key := getHotCommentKey(biz, bizID)
	return c.client.Del(ctx, key).Err()
}

// PreloadComments preloads the first three comments of an article and their sub-comments to the cache
func (c *RedisCommentCache) PreloadComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment) error {
	// Store the comment list in the cache
	for _, comment := range comments {
		if err := c.SetComment(ctx, comment, time.Hour*24); err != nil {
			return err
		}
	}

	// Store the hot comment list in the cache
	return c.SetHotComments(ctx, biz, bizID, comments, time.Hour*24)
}
