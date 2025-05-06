package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/redis/go-redis/v9"
)

type RankingCacheInterface interface {
	Set(ctx context.Context, articles []domain.Article) error
	Get(ctx context.Context) ([]domain.Article, error)
}

type RedisRankingCache struct {
	client redis.Cmdable
	key    string
}

func NewRedisRankingCache(client redis.Cmdable) *RedisRankingCache {
	return &RedisRankingCache{
		client: client,
		key:    "ranking:topN",
	}
}

func (r *RedisRankingCache) Set(ctx context.Context, articles []domain.Article) error {
	for i := 0; i < len(articles); i++ {
		articles[i].Content = "" // Clear the content to save space
	}

	val, err := json.Marshal(articles)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, r.key, val, time.Minute*10).Err()
}

func (r *RedisRankingCache) Get(ctx context.Context) ([]domain.Article, error) {
	val, err := r.client.Get(ctx, r.key).Result()
	if err != nil {
		return nil, err
	}

	var articles []domain.Article
	if err := json.Unmarshal([]byte(val), &articles); err != nil {
		return nil, err
	}
	return articles, nil
}
