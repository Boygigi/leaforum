package cache

import (
	"context"
	"fmt"
	"time"

	"encoding/json"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/redis/go-redis/v9"
)

var ErrUserNotFound = redis.Nil

// UserCache is a struct that represents a cache for user data.
type UserCache struct {
	// Cmdable is an interface that provides methods for executing commands against a Redis database.
	// It recevies single Redis or cluster Redis
	// So use this rather than redis.Client or redis.ClusterClient to avoid code duplication
	// It is a good practice to use interfaces in your code, as it allows for better testing and flexibility.
	client     redis.Cmdable
	expiration time.Duration
}

// NewUserCache creates a new UserCache instance.
// You should pass ready Redis client to this function.
func NewUserCache(client redis.Cmdable, expiration time.Duration) *UserCache {
	return &UserCache{client: client, expiration: time.Minute * 15}
}

// Get retrieves a user from the cache by ID.
func (cache *UserCache) Get(ctx context.Context, id int64) (domain.User, error) {
	key := cache.Key(id)
	val, err := cache.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	var user domain.User
	err = json.Unmarshal(val, &user) // Convert JSON to user struct
	return user, err
}

// Set stores a user in the cache with the given ID.
func (cache *UserCache) Set(ctx context.Context, user domain.User) error {
	val, err := json.Marshal(user) // Convert the user struct to JSON
	if err != nil {
		return err
	}
	return cache.client.Set(ctx, cache.Key(user.ID), val, cache.expiration).Err()
}

// Key generates a cache key for the user based on the user ID.
func (cache *UserCache) Key(id int64) string {
	return fmt.Sprintf("user:info:%d", id)
}
