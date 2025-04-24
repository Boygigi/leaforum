package ioc

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func InitRedis() redis.Cmdable {
	// Initialize the cache
	// Initialize Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		// Addr: "redis-service:6379", // Redis server address for Kubernetes
	})

	// Test Redis connection
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		panic("failed to connect to Redis: " + err.Error())
	}
	return redisClient
}
