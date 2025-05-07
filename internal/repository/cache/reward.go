package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/redis/go-redis/v9"
)

type RewardCacheInterface interface {
	GetCachedCodeURL(ctx context.Context, r domain.Reward) (domain.CodeURL, error)
	CacheCodeURL(ctx context.Context, cu domain.CodeURL, r domain.Reward) error
}

type RewardRedisCache struct {
	client redis.Cmdable
}

func NewRewardRedisCache(client redis.Cmdable) RewardCacheInterface {
	return &RewardRedisCache{client: client}
}

func (c *RewardRedisCache) codeURLKey(r domain.Reward) string {
	return fmt.Sprintf("reward:code_url:%s:%d:%d", r.Target.Biz, r.Target.BizId, r.UserID)
}

func (c *RewardRedisCache) GetCachedCodeURL(ctx context.Context, r domain.Reward) (domain.CodeURL, error) {
	key := c.codeURLKey(r)
	val, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return domain.CodeURL{}, err
	}
	var res domain.CodeURL
	err = json.Unmarshal(val, &res)
	return res, err
}

func (c *RewardRedisCache) CacheCodeURL(ctx context.Context, cu domain.CodeURL, r domain.Reward) error {
	key := c.codeURLKey(r)
	val, err := json.Marshal(cu)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, val, time.Minute*29).Err()
}
