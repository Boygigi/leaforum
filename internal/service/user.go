package service

import (
	"context"
	"errors"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserDuplicateEntry         = repository.ErrUserDuplicateEntry
	ErrUserInvalidEmailOrPassword = errors.New("invalid email or password")
)

type UserService struct {
	repo *repository.UserRepository
}

// NewUserService creates a new UserService instance
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// RegisterUser registers a new user
func (svc *UserService) RegisterUser(ctx context.Context, user domain.User) error {
	// Encrypt the password
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hash)
	return svc.repo.Create(ctx, user)
}

// LoginUser logs in a user
func (svc *UserService) LoginUser(ctx context.Context, user domain.User) error {
	// Retrieve the user from the database
	dbUser, err := svc.repo.GetByEmail(ctx, user.Email)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return ErrUserInvalidEmailOrPassword // User not found
		}
		return err
	}

	// Compare the password with the hashed password
	err = bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(user.Password))
	if err != nil {
		return ErrUserInvalidEmailOrPassword // Password does not match
	}

	return nil // Password matches
}
