package repository

import (
	"context"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/dao"
)

var (
	ErrUserDuplicateEntry = dao.ErrUserDuplicateEntry
	ErrUserNotFound       = dao.ErrUserNotFound
)

type UserRepository struct {
	dao *dao.UserDAO
}

// NewUserRepository creates a new UserRepository instance
func NewUserRepository(dao *dao.UserDAO) *UserRepository {
	return &UserRepository{dao: dao}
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
	}, nil
}

// GetByID retrieves a user by ID from the database
// It returns the user and an error if the retrieval fails.
func (r *UserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	user, err := r.dao.GetByID(ctx, id)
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
	}, nil
}
