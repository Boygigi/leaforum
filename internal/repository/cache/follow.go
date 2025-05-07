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
	// 使用Hash结构存储统计数据，所有用户的统计信息都存在这个Hash表中
	followStatisticsKey = "follow:statistics"
	// 使用Hash结构存储关注关系，每个用户关注的人存在一个Hash表中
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
	// 从Hash表中获取对应用户ID的统计数据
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
	// 将统计数据序列化后存入Hash表
	uidStr := strconv.FormatInt(uid, 10)
	val, err := json.Marshal(statistics)
	if err != nil {
		return err
	}
	return r.client.HSet(ctx, followStatisticsKey, uidStr, val).Err()
}

func (r *RedisFollowCache) AddFollow(ctx context.Context, follower, followee int64) error {
	// 使用事务确保原子性
	pipe := r.client.Pipeline()
	followerStr := strconv.FormatInt(follower, 10)
	followeeStr := strconv.FormatInt(followee, 10)
	relationKey := fmt.Sprintf("%s%d", followRelationKeyPrefix, follower)

	// 1. 设置关注关系
	pipe.HSet(ctx, relationKey, followeeStr, 1)

	// 2. 尝试更新关注者的统计数据
	followerStatsCmd := pipe.HGet(ctx, followStatisticsKey, followerStr)

	// 3. 尝试更新被关注者的统计数据
	followeeStatsCmd := pipe.HGet(ctx, followStatisticsKey, followeeStr)

	// 执行事务
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	// 处理关注者统计数据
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

	// 处理被关注者统计数据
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
	// 使用事务确保原子性
	pipe := r.client.Pipeline()
	followerStr := strconv.FormatInt(follower, 10)
	followeeStr := strconv.FormatInt(followee, 10)
	relationKey := fmt.Sprintf("%s%d", followRelationKeyPrefix, follower)

	// 1. 删除关注关系
	pipe.HDel(ctx, relationKey, followeeStr)

	// 2. 尝试更新关注者的统计数据
	followerStatsCmd := pipe.HGet(ctx, followStatisticsKey, followerStr)

	// 3. 尝试更新被关注者的统计数据
	followeeStatsCmd := pipe.HGet(ctx, followStatisticsKey, followeeStr)

	// 执行事务
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	// 处理关注者统计数据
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

	// 处理被关注者统计数据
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
	// 检查Hash中是否存在特定关系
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
