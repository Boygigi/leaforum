package ioc

import (
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

func InitRedis() redis.Cmdable {
	type Config struct {
		Addr string `yaml:"addr"`
	}

	var cfg = Config{
		Addr: "redis://localhost:6379/0", // default value
	}

	err := viper.UnmarshalKey("redis", &cfg)
	if err != nil {
		panic(err)
	}

	// Initialize the cache
	// Initialize Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.Addr,
		// Addr: "redis-service:6379", // Redis server address for Kubernetes
	})

	// Test Redis connection
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		panic("failed to connect to Redis: " + err.Error())
	}
	return redisClient
}
