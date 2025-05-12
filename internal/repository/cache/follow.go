package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/redis/go-redis/v9"
)

const (
	// Use Hash structure to store statistical data, all users' statistical information is stored in this Hash table
	followStatisticsKey = "follow:statistics"
	// Use Hash structure to store follow relationships, each user's followed people are stored in a Hash table
	followRelationKeyPrefix = "follow:relation:"
)

type FollowCache interface {
	GetStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error)
	SetStatistics(ctx context.Context, uid int64, statistics domain.FollowStatistics) error
	AddFollow(ctx context.Context, follower, followee int64) error
	RemoveFollow(ctx context.Context, follower, followee int64) error
	IsFollowing(ctx context.Context, follower, followee int64) (bool, error)
}

type RedisFollowCache struct {
	client redis.Cmdable
}

func NewRedisFollowCache(client redis.Cmdable) FollowCache {
	return &RedisFollowCache{
		client: client,
	}
}

func (r *RedisFollowCache) GetStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error) {
	// Get statistical data for the corresponding user ID from the Hash table
	uidStr := strconv.FormatInt(uid, 10)
	val, err := r.client.HGet(ctx, followStatisticsKey, uidStr).Result()
	if err != nil {
		return domain.FollowStatistics{}, err
	}

	var res domain.FollowStatistics
	err = json.Unmarshal([]byte(val), &res)
	return res, err
}

func (r *RedisFollowCache) SetStatistics(ctx context.Context, uid int64, statistics domain.FollowStatistics) error {
	// Serialize statistical data and store it in the Hash table
	uidStr := strconv.FormatInt(uid, 10)
	val, err := json.Marshal(statistics)
	if err != nil {
		return err
	}
	return r.client.HSet(ctx, followStatisticsKey, uidStr, val).Err()
}

func (r *RedisFollowCache) AddFollow(ctx context.Context, follower, followee int64) error {
	// Use a transaction to ensure atomicity
	pipe := r.client.Pipeline()
	followerStr := strconv.FormatInt(follower, 10)
	followeeStr := strconv.FormatInt(followee, 10)
	relationKey := fmt.Sprintf("%s%d", followRelationKeyPrefix, follower)

	// 1. Set follow relationship
	pipe.HSet(ctx, relationKey, followeeStr, 1)

	// 2. Try to update the follower's statistical data
	followerStatsCmd := pipe.HGet(ctx, followStatisticsKey, followerStr)

	// 3. Try to update the followee's statistical data
	followeeStatsCmd := pipe.HGet(ctx, followStatisticsKey, followeeStr)

	// Execute transaction
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	// Process follower's statistical data
	followerStatsVal, err := followerStatsCmd.Result()
	if err == nil {
		var stats domain.FollowStatistics
		if err = json.Unmarshal([]byte(followerStatsVal), &stats); err == nil {
			stats.Followees++
			if newVal, err := json.Marshal(stats); err == nil {
				r.client.HSet(ctx, followStatisticsKey, followerStr, newVal)
			}
		}
	}

	// Process followee's statistical data
	followeeStatsVal, err := followeeStatsCmd.Result()
	if err == nil {
		var stats domain.FollowStatistics
		if err = json.Unmarshal([]byte(followeeStatsVal), &stats); err == nil {
			stats.Followers++
			if newVal, err := json.Marshal(stats); err == nil {
				r.client.HSet(ctx, followStatisticsKey, followeeStr, newVal)
			}
		}
	}

	return nil
}

func (r *RedisFollowCache) RemoveFollow(ctx context.Context, follower, followee int64) error {
	// Use a transaction to ensure atomicity
	pipe := r.client.Pipeline()
	followerStr := strconv.FormatInt(follower, 10)
	followeeStr := strconv.FormatInt(followee, 10)
	relationKey := fmt.Sprintf("%s%d", followRelationKeyPrefix, follower)

	// 1. Delete follow relationship
	pipe.HDel(ctx, relationKey, followeeStr)

	// 2. Try to update the follower's statistical data
	followerStatsCmd := pipe.HGet(ctx, followStatisticsKey, followerStr)

	// 3. Try to update the followee's statistical data
	followeeStatsCmd := pipe.HGet(ctx, followStatisticsKey, followeeStr)

	// Execute transaction
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	// Process follower's statistical data
	followerStatsVal, err := followerStatsCmd.Result()
	if err == nil {
		var stats domain.FollowStatistics
		if err = json.Unmarshal([]byte(followerStatsVal), &stats); err == nil {
			stats.Followees--
			if stats.Followees < 0 {
				stats.Followees = 0
			}
			if newVal, err := json.Marshal(stats); err == nil {
				r.client.HSet(ctx, followStatisticsKey, followerStr, newVal)
			}
		}
	}

	// Process followee's statistical data
	followeeStatsVal, err := followeeStatsCmd.Result()
	if err == nil {
		var stats domain.FollowStatistics
		if err = json.Unmarshal([]byte(followeeStatsVal), &stats); err == nil {
			stats.Followers--
			if stats.Followers < 0 {
				stats.Followers = 0
			}
			if newVal, err := json.Marshal(stats); err == nil {
				r.client.HSet(ctx, followStatisticsKey, followeeStr, newVal)
			}
		}
	}

	return nil
}

func (r *RedisFollowCache) IsFollowing(ctx context.Context, follower, followee int64) (bool, error) {
	// Check if a specific relationship exists in the Hash
	relationKey := fmt.Sprintf("%s%d", followRelationKeyPrefix, follower)
	followeeStr := strconv.FormatInt(followee, 10)

	val, err := r.client.HGet(ctx, relationKey, followeeStr).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	status, err := strconv.Atoi(val)
	if err != nil {
		return false, err
	}
	return status == 1, nil
}
