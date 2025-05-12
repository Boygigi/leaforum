package repository

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
)

var (
	ErrUserDuplicateEntry = dao.ErrUserDuplicateEntry
	ErrUserNotFound       = dao.ErrUserNotFound
	ErrUserDuplicate      = dao.ErrUserDuplicate
)

// UserRepositoryInterface defines the methods for user repository
type UserRepositoryInterface interface {
	Create(ctx context.Context, u domain.User) error
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetByID(ctx context.Context, id int64) (domain.User, error)
	GetByPhone(ctx context.Context, phone string) (domain.User, error)
	Update(ctx context.Context, u domain.User) error
	Delete(ctx context.Context, id int64) error
	GetByWeChat(ctx context.Context, openID string) (domain.User, error)
	UpdateBalance(ctx context.Context, userID int64, amount int64) error
}

type CachedUserRepository struct {
	dao   dao.UserDAOInterface
	cache cache.UserCacheInterface
}

// NewUserRepository creates a new UserRepository instance
func NewUserRepository(dao dao.UserDAOInterface, cache cache.UserCacheInterface) UserRepositoryInterface {
	return &CachedUserRepository{dao: dao, cache: cache}
}

func (r *CachedUserRepository) Create(ctx context.Context, u domain.User) error {
	return r.dao.Insert(ctx, r.domainToEntity(u))
}

// GetByEmail retrieves a user by email from the database
// It returns the user and an error if the retrieval fails.
func (r *CachedUserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := r.dao.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	return r.entityToDomain(user), nil
}

// GetByID retrieves a user by ID from the database
// It returns the user and an error if the retrieval fails.
func (r *CachedUserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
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

	user = r.entityToDomain(u)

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

// GetByPhone retrieves a user by phone number from the database
func (r *CachedUserRepository) GetByPhone(ctx context.Context, phone string) (domain.User, error) {
	user, err := r.dao.GetByPhone(ctx, phone)
	if err != nil {
		if err == ErrUserNotFound {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	return r.entityToDomain(user), nil
}

// Update updates a user in the database
func (r *CachedUserRepository) Update(ctx context.Context, u domain.User) error {
	return r.dao.Update(ctx, r.domainToEntity(u))
}

// Delete deletes a user from the database
func (r *CachedUserRepository) Delete(ctx context.Context, id int64) error {
	return r.dao.Delete(ctx, id)
}

// domainToEntity converts a domain.User to a User entity
func (r *CachedUserRepository) domainToEntity(u domain.User) dao.User {
	return dao.User{
		ID: u.ID,
		Email: sql.NullString{
			String: u.Email,
			Valid:  u.Email != "",
		},
		Phone: sql.NullString{
			String: u.Phone,
			Valid:  u.Phone != "",
		},
		Password: u.Password,
		CreateAt: u.CreateAt,
		UpdateAt: u.UpdateAt,
		WeChatUnionID: sql.NullString{
			String: u.WeChatInfo.UnionID,
			Valid:  u.WeChatInfo.UnionID != "",
		},
		WeChatOpenID: sql.NullString{
			String: u.WeChatInfo.OpenID,
			Valid:  u.WeChatInfo.OpenID != "",
		},
	}
}

// entityToDomain converts a User entity to a domain.User
func (r *CachedUserRepository) entityToDomain(u dao.User) domain.User {
	return domain.User{
		ID:       u.ID,
		Email:    u.Email.String,
		Phone:    u.Phone.String,
		Password: u.Password,
		CreateAt: u.CreateAt,
		UpdateAt: u.UpdateAt,
		Balance:  u.Balance,
		WeChatInfo: domain.WechatInfo{
			UnionID: u.WeChatUnionID.String,
			OpenID:  u.WeChatOpenID.String,
		},
	}
}

// GetByWeChat retrieves a user by WeChat openID from the database
func (r *CachedUserRepository) GetByWeChat(ctx context.Context, openID string) (domain.User, error) {
	user, err := r.dao.GetByWeChat(ctx, openID)
	if err != nil {
		if err == ErrUserNotFound {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	return r.entityToDomain(user), nil
}

// UpdateBalance updates the user's balance
func (r *CachedUserRepository) UpdateBalance(ctx context.Context, userID int64, amount int64) error {
	err := r.dao.UpdateBalance(ctx, userID, amount)
	if err != nil {
		return err
	}

	// Clear the cache for the user
	r.cache.Del(ctx, userID)

	return nil
}
