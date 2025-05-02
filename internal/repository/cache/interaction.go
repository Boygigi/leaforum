package cache

import (
	"context"
	_ "embed"
	"fmt"
	"strconv"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/redis/go-redis/v9"
)

//go:embed lua/interaction_incr.lua
var luaIncrCnt string

const (
	fieldViewCount    = "view_count"
	fieldLikeCount    = "like_count"
	fieldCollectCount = "collect_count"
)

type InteractionCacheInterface interface {
	// IncrViewCntIfPresent increments the view count if the interaction exists
	IncrViewCntIfPresent(ctx context.Context, biz string, bizId int64) error
	// BatchIncrViewCntIfPresent increments the view count for multiple businesses and IDs if they exist
	BatchIncrViewCntIfPresent(ctx context.Context, biz []string, bizIds []int64) error
	IncrLikeCntIfPresent(ctx context.Context, biz string, bizId int64) error
	IncrCollectCntIfPresent(ctx context.Context, biz string, bizId int64) error
	DecrLikeCntIfPresent(ctx context.Context, biz string, bizId int64) error
	Get(ctx context.Context, biz string, bizId int64) (domain.Interaction, error)
	Set(ctx context.Context, biz string, bizId int64, interaction domain.Interaction) error
	DecrCollectCntIfPresent(ctx context.Context, biz string, bizId int64) error
}

type RedisInteractionCache struct {
	client redis.Cmdable
}

func NewRedisInteractionCache(client redis.Cmdable) InteractionCacheInterface {
	return &RedisInteractionCache{
		client: client,
	}
}

func (r *RedisInteractionCache) IncrViewCntIfPresent(ctx context.Context, biz string, bizId int64) error {
	return r.client.Eval(ctx, luaIncrCnt, []string{r.Key(biz, bizId)}, fieldViewCount, 1).Err()
}

func (r *RedisInteractionCache) IncrLikeCntIfPresent(ctx context.Context, biz string, bizId int64) error {
	return r.client.Eval(ctx, luaIncrCnt, []string{r.Key(biz, bizId)}, fieldLikeCount, 1).Err()
}

func (r *RedisInteractionCache) DecrLikeCntIfPresent(ctx context.Context, biz string, bizId int64) error {
	return r.client.Eval(ctx, luaIncrCnt, []string{r.Key(biz, bizId)}, fieldLikeCount, -1).Err()
}

func (r *RedisInteractionCache) IncrCollectCntIfPresent(ctx context.Context, biz string, bizId int64) error {
	return r.client.Eval(ctx, luaIncrCnt, []string{r.Key(biz, bizId)}, fieldCollectCount, 1).Err()
}

func (r *RedisInteractionCache) Key(biz string, bizId int64) string {
	return "interaction:" + biz + ":" + strconv.FormatInt(bizId, 10)
}

func (r *RedisInteractionCache) Get(ctx context.Context, biz string, bizId int64) (domain.Interaction, error) {
	// HGetAll gets a hash map of all fields and values in the hash stored at key
	data, err := r.client.HGetAll(ctx, r.Key(biz, bizId)).Result()
	if err != nil {
		if err == redis.Nil {
			return domain.Interaction{}, nil
		}
		return domain.Interaction{}, err
	}

	if len(data) == 0 {
		return domain.Interaction{}, fmt.Errorf("interaction not found for biz: %s, bizId: %d in cache", biz, bizId)
	}

	collectCount, _ := strconv.ParseInt(data[fieldCollectCount], 10, 64)
	likeCount, _ := strconv.ParseInt(data[fieldLikeCount], 10, 64)
	viewCount, _ := strconv.ParseInt(data[fieldViewCount], 10, 64)

	interaction := domain.Interaction{
		CollectCnt: collectCount,
		LikeCnt:    likeCount,
		ViewCnt:    viewCount,
	}

	return interaction, nil
}

func (r *RedisInteractionCache) Set(ctx context.Context, biz string, bizId int64, interaction domain.Interaction) error {
	// Set the interaction data in the cache
	err := r.client.HSet(ctx, r.Key(biz, bizId), map[string]any{
		fieldCollectCount: interaction.CollectCnt,
		fieldLikeCount:    interaction.LikeCnt,
		fieldViewCount:    interaction.ViewCnt,
	}).Err()
	if err != nil {
		return err
	}

	// Set the expiration time for the cache
	return r.client.Expire(ctx, r.Key(biz, bizId), time.Minute*15).Err()
}

// DecrCollectCntIfPresent decrements the collect count if the interaction exists
func (r *RedisInteractionCache) DecrCollectCntIfPresent(ctx context.Context, biz string, bizId int64) error {
	return r.client.Eval(ctx, luaIncrCnt, []string{r.Key(biz, bizId)}, fieldCollectCount, -1).Err()
}

// BatchIncrViewCntIfPresent increments the view count for multiple businesses and IDs if they exist
func (r *RedisInteractionCache) BatchIncrViewCntIfPresent(ctx context.Context, biz []string, bizIds []int64) error {
	// Check if length of biz and bizIds match
	if len(biz) != len(bizIds) {
		return fmt.Errorf("biz and bizIds arrays must have the same length")
	}

	// If there's nothing to process, return early
	if len(biz) == 0 {
		return nil
	}

	// Use a pipeline to batch process the commands
	pipeline := r.client.Pipeline()

	// Queue up all Eval commands in the pipeline
	for i := 0; i < len(biz); i++ {
		pipeline.Eval(ctx, luaIncrCnt, []string{r.Key(biz[i], bizIds[i])}, fieldViewCount, 1)
	}

	// Execute all commands in the pipeline
	_, err := pipeline.Exec(ctx)
	return err
}
