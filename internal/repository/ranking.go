package repository

import (
	"context"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
)

type RankingRepositoryInterface interface {
	ReplaceTopN(ctx context.Context, articles []domain.Article) error
	GetTopN(ctx context.Context) ([]domain.Article, error)
}

type CachedRankingRepository struct {
	redis *cache.RedisRankingCache
	local *cache.LocalRankingCache
}

func NewCachedRankingRepository(redis *cache.RedisRankingCache, local *cache.LocalRankingCache) RankingRepositoryInterface {
	return &CachedRankingRepository{
		redis: redis,
		local: local,
	}
}

// ReplaceTopN replaces the top N articles in the cache
func (r *CachedRankingRepository) ReplaceTopN(ctx context.Context, articles []domain.Article) error {
	// Store the articles in local cache first
	// We can ignore the error here, because the chance of a local cache error is very small
	_ = r.local.Set(ctx, articles)
	return r.redis.Set(ctx, articles)
}

// GetTopN retrieves the top N articles from the cache
func (r *CachedRankingRepository) GetTopN(ctx context.Context) ([]domain.Article, error) {
	data, err := r.local.Get(ctx)

	if err == nil {
		return data, nil
	}

	// If local cache is empty, get from redis and set it to local cache
	data, err = r.redis.Get(ctx)
	if err == nil {
		r.local.Set(ctx, data)
	} else {
		// Fallback strategy: if the local cache is expired and Redis misses, skip the expiration check and return the local cache as is
		return r.local.ForceGet(ctx)
	}

	return data, err
}
