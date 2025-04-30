package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/redis/go-redis/v9"
)

type ArticleCacheInterface interface {
	GetFirstPage(ctx context.Context, uid int64) ([]domain.Article, error)
	SetFirstPage(ctx context.Context, uid int64, articles []domain.Article) error
	DelFirstPage(ctx context.Context, uid int64) error
	Set(ctx context.Context, article domain.Article, uid int64) error
	SetPub(ctx context.Context, article domain.Article) error
	GetPub(ctx context.Context, id int64) (domain.Article, error)
}

type RedisArticleCache struct {
	client redis.Cmdable
}

func NewRedisArticleCache(client redis.Cmdable) ArticleCacheInterface {
	return &RedisArticleCache{client: client}
}

// SetPub sets the article in the cache
func (r *RedisArticleCache) SetPub(ctx context.Context, article domain.Article) error {
	data, err := json.Marshal(article)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, r.KeyArticlePub(article.ID), data, time.Minute*10).Err()
}

// GetPub retrieves the article from the cache
func (r *RedisArticleCache) GetPub(ctx context.Context, id int64) (domain.Article, error) {
	data, err := r.client.Get(ctx, r.KeyArticlePub(id)).Result()
	if err != nil {
		if err == redis.Nil {
			return domain.Article{}, nil
		}
		return domain.Article{}, err
	}

	var article domain.Article
	if err := json.Unmarshal([]byte(data), &article); err != nil {
		return domain.Article{}, err
	}

	return article, nil
}

// GetFirstPage retrieves the first page of articles from the cache
func (r *RedisArticleCache) GetFirstPage(ctx context.Context, uid int64) ([]domain.Article, error) {
	data, err := r.client.Get(ctx, r.KeyList(uid)).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var articles []domain.Article
	if err := json.Unmarshal([]byte(data), &articles); err != nil {
		return nil, err
	}

	return articles, nil
}

// SetFirstPage sets the first page of articles in the cache
func (r *RedisArticleCache) SetFirstPage(ctx context.Context, uid int64, articles []domain.Article) error {
	// We don't need to set the content of the articles in the cache
	for i := 0; i < len(articles); i++ {
		articles[i].Content = articles[i].Abstract()
	}

	data, err := json.Marshal(articles)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, r.KeyList(uid), data, time.Minute*10).Err()
}

// DelFirstPage deletes the first page of articles from the cache
func (r *RedisArticleCache) DelFirstPage(ctx context.Context, uid int64) error {
	return r.client.Del(ctx, r.KeyList(uid)).Err()
}

// KeyList generates a cache key for the first page of articles
func (r *RedisArticleCache) KeyList(uid int64) string {
	return fmt.Sprintf("article:first_page:%d", uid)
}

// KeyArticle generates a cache key for a specific article
func (r *RedisArticleCache) KeyArticle(uid int64) string {
	return fmt.Sprintf("article:first_article:%d", uid)
}

// KeyArticlePub generates a cache key for a public article
func (r *RedisArticleCache) KeyArticlePub(id int64) string {
	return fmt.Sprintf("article:pub:%d", id)
}

// Set sets the article in the cache
func (r *RedisArticleCache) Set(ctx context.Context, article domain.Article, uid int64) error {
	data, err := json.Marshal(article)
	if err != nil {
		return err
	}

	// After the user opens the list, they may enter the first article within a minute, so we can preload it here to improve performance.
	return r.client.Set(ctx, r.KeyArticle(uid), data, time.Second*15).Err()
}
