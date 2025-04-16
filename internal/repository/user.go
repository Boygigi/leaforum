package repository

import (
	"context"
	"log"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
)

var (
	ErrUserDuplicateEntry = dao.ErrUserDuplicateEntry
	ErrUserNotFound       = dao.ErrUserNotFound
)

type UserRepository struct {
	dao   *dao.UserDAO
	cache *cache.UserCache
}

// NewUserRepository creates a new UserRepository instance
func NewUserRepository(dao *dao.UserDAO, cache *cache.UserCache) *UserRepository {
	return &UserRepository{dao: dao, cache: cache}
}

func (r *UserRepository) Create(ctx context.Context, u domain.User) error {
	return r.dao.Insert(ctx, dao.User{
		Email:    u.Email,
		Password: u.Password,
	})
}

// GetByEmail retrieves a user by email from the database
// It returns the user and an error if the retrieval fails.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := r.dao.GetByEmail(ctx, email)
	if err != nil {
		if err == ErrUserNotFound {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	return domain.User{
		ID:       user.ID,
		Email:    user.Email,
		Password: user.Password,
		CreateAt: user.CreateAt,
		UpdateAt: user.UpdateAt,
	}, nil
}

// GetByID retrieves a user by ID from the database
// It returns the user and an error if the retrieval fails.
func (r *UserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	// Check if the user is in the cache, if so, return it
	user, err := r.cache.Get(ctx, id)
	if err == nil {
		// Found in cache, return it
		return user, nil
	}

	// Not found in cache, retrieve from database
	u, err := r.dao.GetByID(ctx, id)

	if err != nil {
		return domain.User{}, err
	}

	user = domain.User{
		ID:       u.ID,
		Email:    u.Email,
		Password: u.Password,
	}

	// Store the user in the cache
	err = r.cache.Set(ctx, user)
	if err != nil {
		// TODO: log the error
		// Cache set failed, but we can still return the user
		// This is not a critical error, so we can ignore it
		// May be the cache is down, we should inform the admin

		log.Printf("Failed to set user in cache: %v", err)
	}

	return user, nil
}

// Update updates a user in the database
func (r *UserRepository) Update(ctx context.Context, u domain.User) error {
	return r.dao.Update(ctx, dao.User{
		ID:       u.ID,
		Email:    u.Email,
		Password: u.Password,
	})
}

// Delete deletes a user from the database
func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	return r.dao.Delete(ctx, id)
}
