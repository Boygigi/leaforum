package cache

import (
	"context"
	_ "embed" // embed package for embedding files
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// This is a golang comment directive that tells the Go compiler to embed the file content
// into the variable luaSetCode.
//
//go:embed lua/set_code.lua
var luaSetCode string

//go:embed lua/verify_code.lua
var luaVerifyCode string

type CodeCacheInterface interface {
	// Verify verifies a verification code in the cache
	Verify(ctx context.Context, biz, phone, code string) (bool, error)
	// Set sets a verification code in the cache
	Set(ctx context.Context, biz, phone, code string) error
}

// RedisCodeCache is a struct that represents a cache for storing SMS verification codes.
type RedisCodeCache struct {
	client redis.Cmdable
}

// NewCodeCache creates a new instance of CodeCache.
func NewCodeCache(client redis.Cmdable) CodeCacheInterface {
	return &RedisCodeCache{
		client: client,
	}
}

var (
	ErrCodeSentTooManyTimes  = errors.New("code sent too many times")
	ErrCodeTriedTooManyTimes = errors.New("code tried too many times")
)

// Set sets a verification code in the cache.
func (c *RedisCodeCache) Set(ctx context.Context, biz, phone, code string) error {
	// Use Lua script to set the verification code with an expiration time
	// Lua script can promise atomicity
	res, err := c.client.Eval(ctx, luaSetCode, []string{fmt.Sprintf("code:%s:%s", biz, phone)}, code).Int()
	if err != nil {
		return err
	}
	switch res {
	case 0:
		return nil
	case -1:
		return ErrCodeSentTooManyTimes
	default:
		return errors.New("internal error")
	}
}

// Verify verifies a verification code in the cache.
func (c *RedisCodeCache) Verify(ctx context.Context, biz, phone, code string) (bool, error) {
	// Use Lua script to verify the verification code
	// Lua script can promise atomicity
	res, err := c.client.Eval(ctx, luaVerifyCode, []string{biz, phone}, code).Int()
	if err != nil {
		return false, err
	}
	switch res {
	case 0:
		return true, nil
	case -1:
		return false, ErrCodeTriedTooManyTimes
	case -2:
		return false, nil
	default:
		return false, errors.New("unknown error")
	}
}
