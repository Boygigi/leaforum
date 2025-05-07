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
	// 评论缓存前缀
	commentCacheKeyPrefix = "comment:"
	// 评论列表缓存前缀（按资源）
	commentListCacheKeyPrefix = "comment:list:"
	// 热门评论缓存前缀
	hotCommentCacheKeyPrefix = "comment:hot:"
)

// CommentCache 评论缓存接口
type CommentCache interface {
	// GetComment 获取评论缓存
	GetComment(ctx context.Context, id int64) (dao.Comment, error)
	// SetComment 设置评论缓存
	SetComment(ctx context.Context, comment dao.Comment, expiration time.Duration) error
	// DelComment 删除评论缓存
	DelComment(ctx context.Context, id int64) error

	// GetHotComments 获取热门评论缓存
	GetHotComments(ctx context.Context, biz string, bizID int64) ([]dao.Comment, error)
	// SetHotComments 设置热门评论缓存
	SetHotComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment, expiration time.Duration) error
	// DelHotComments 删除热门评论缓存
	DelHotComments(ctx context.Context, biz string, bizID int64) error

	// PreloadComments 预加载文章前三条评论及其子评论
	PreloadComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment) error
}

// RedisCommentCache Redis实现的评论缓存
type RedisCommentCache struct {
	client redis.Cmdable
}

// NewRedisCommentCache 创建Redis评论缓存
func NewRedisCommentCache(client redis.Cmdable) CommentCache {
	return &RedisCommentCache{
		client: client,
	}
}

// getCommentKey 生成评论缓存键
func getCommentKey(id int64) string {
	return fmt.Sprintf("%s%d", commentCacheKeyPrefix, id)
}

// getHotCommentKey 生成热门评论缓存键
func getHotCommentKey(biz string, bizID int64) string {
	return fmt.Sprintf("%s%s:%d", hotCommentCacheKeyPrefix, biz, bizID)
}

// GetComment 获取评论缓存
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

// SetComment 设置评论缓存
func (c *RedisCommentCache) SetComment(ctx context.Context, comment dao.Comment, expiration time.Duration) error {
	key := getCommentKey(comment.ID)
	val, err := json.Marshal(comment)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, val, expiration).Err()
}

// DelComment 删除评论缓存
func (c *RedisCommentCache) DelComment(ctx context.Context, id int64) error {
	key := getCommentKey(id)
	return c.client.Del(ctx, key).Err()
}

// GetHotComments 获取热门评论缓存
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

// SetHotComments 设置热门评论缓存
func (c *RedisCommentCache) SetHotComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment, expiration time.Duration) error {
	key := getHotCommentKey(biz, bizID)
	val, err := json.Marshal(comments)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, val, expiration).Err()
}

// DelHotComments 删除热门评论缓存
func (c *RedisCommentCache) DelHotComments(ctx context.Context, biz string, bizID int64) error {
	key := getHotCommentKey(biz, bizID)
	return c.client.Del(ctx, key).Err()
}

// PreloadComments 预加载文章前三条评论及其子评论到缓存
func (c *RedisCommentCache) PreloadComments(ctx context.Context, biz string, bizID int64, comments []dao.Comment) error {
	// 将评论列表存入缓存
	for _, comment := range comments {
		if err := c.SetComment(ctx, comment, time.Hour*24); err != nil {
			return err
		}
	}

	// 将热门评论列表存入缓存
	return c.SetHotComments(ctx, biz, bizID, comments, time.Hour*24)
}
