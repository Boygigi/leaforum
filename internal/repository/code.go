package repository

import (
	"context"

	"github.com/inannan423/leaforum/internal/repository/cache"
)

var (
	// ErrCodeSentTooManyTimes is returned when the verification code is sent too many times
	ErrCodeSentTooManyTimes = cache.ErrCodeSentTooManyTimes
	// ErrCodeTriedTooManyTimes is returned when the verification code is tried too many times
	ErrCodeTriedTooManyTimes = cache.ErrCodeTriedTooManyTimes
)

type CodeRepositoryInterface interface {
	// Store stores a verification code in the cache
	Store(ctx context.Context, biz, phone, code string) error
	// Verify verifies a verification code in the cache
	Verify(ctx context.Context, biz, phone, code string) (bool, error)
}

type CodeRepository struct {
	cache *cache.CodeCache
}

// NewCodeRepository creates a new CodeRepository instance
func NewCodeRepository(cache *cache.CodeCache) *CodeRepository {
	return &CodeRepository{cache: cache}
}

// Store stores a verification code in the cache
func (r *CodeRepository) Store(context context.Context, biz, phone, code string) error {
	return r.cache.Set(context, biz, phone, code)
}

// Verify verifies a verification code in the cache
func (r *CodeRepository) Verify(context context.Context, biz, phone, code string) (bool, error) {
	return r.cache.Verify(context, biz, phone, code)
}
