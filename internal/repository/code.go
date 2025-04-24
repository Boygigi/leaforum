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

type CachedCodeRepository struct {
	cache cache.CodeCacheInterface
}

// NewCodeRepository creates a new CodeRepository instance
func NewCodeRepository(cache cache.CodeCacheInterface) CodeRepositoryInterface {
	return &CachedCodeRepository{cache: cache}
}

// Store stores a verification code in the cache
func (r *CachedCodeRepository) Store(context context.Context, biz, phone, code string) error {
	return r.cache.Set(context, biz, phone, code)
}

// Verify verifies a verification code in the cache
func (r *CachedCodeRepository) Verify(context context.Context, biz, phone, code string) (bool, error) {
	return r.cache.Verify(context, biz, phone, code)
}
