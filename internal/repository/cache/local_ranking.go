package cache

import (
	"context"
	"errors"
	"time"

	"github.com/ecodeclub/ekit/syncx/atomicx"
	"github.com/inannan423/leaforum/internal/domain"
)

type LocalRankingCache struct {
	// atomic value to store the top N articles
	topN       *atomicx.Value[[]domain.Article]
	ddl        *atomicx.Value[time.Time]
	expiration time.Duration
}

// NewLocalRankingCache creates a new LocalRankingCache
func NewLocalRankingCache() *LocalRankingCache {
	return &LocalRankingCache{
		topN:       atomicx.NewValue[[]domain.Article](),
		ddl:        atomicx.NewValueOf(time.Now()),
		expiration: time.Minute * 10,
	}
}

// Set the expiration time and the top N articles
func (r *LocalRankingCache) Set(ctx context.Context, articles []domain.Article) error {
	r.topN.Store(articles)
	ddl := time.Now().Add(r.expiration)
	r.ddl.Store(ddl)
	return nil
}

// Get the top N articles
func (r *LocalRankingCache) Get(ctx context.Context) ([]domain.Article, error) {
	ddl := r.ddl.Load()
	articles := r.topN.Load()
	// Check if the cache is expired or empty
	if len(articles) == 0 || ddl.Before(time.Now()) {
		return nil, errors.New("cache expired or empty")
	}
	return articles, nil
}

// ForceGet returns the top N articles without checking the expiration time
func (r *LocalRankingCache) ForceGet(ctx context.Context) ([]domain.Article, error) {
	articles := r.topN.Load()
	if len(articles) == 0 {
		return nil, errors.New("cache empty")
	}
	return articles, nil
}
