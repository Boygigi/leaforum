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

type UserServiceInterface interface {
	RegisterUser(ctx context.Context, user domain.User) error
	LoginUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUserProfile(ctx context.Context, userID int64) (domain.User, error)
	UpdateUserProfile(ctx context.Context, user domain.User) error
	DeleteUser(ctx context.Context, userID int64) error
	FindOrCreateUserByPhone(ctx context.Context, phone string) (domain.User, error)
	FindOrCreateUserByWeChat(ctx context.Context, info domain.WechatInfo) (domain.User, error)
	UpdateUserBalance(ctx context.Context, userID int64, amount int64) error
}

type UserService struct {
	repo      repository.UserRepositoryInterface
	searchSvc SearchService
}

// NewUserService creates a new UserService instance
func NewUserService(repo repository.UserRepositoryInterface, searchSvc SearchService) UserServiceInterface {
	return &UserService{repo: repo, searchSvc: searchSvc}
}

// RegisterUser registers a new user
func (svc *UserService) RegisterUser(ctx context.Context, user domain.User) error {
	// Encrypt the password
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hash)

	// Store the user
	err = svc.repo.Create(ctx, user)
	if err != nil {
		return err
	}

	// Index the user to Elasticsearch
	if svc.searchSvc != nil {
		// Get the created user with ID
		createdUser, err := svc.repo.GetByEmail(ctx, user.Email)
		if err == nil {
			_ = svc.searchSvc.IndexUser(ctx, createdUser)
		}
	}

	return nil
}

// LoginUser logs in a user
func (svc *UserService) LoginUser(ctx context.Context, user domain.User) (domain.User, error) {
	// Retrieve the user from the database
	dbUser, err := svc.repo.GetByEmail(ctx, user.Email)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return domain.User{}, repository.ErrUserNotFound // User not found
		}
		return domain.User{}, err
	}

	// Compare the password with the hashed password
	err = bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(user.Password))
	if err != nil {
		return domain.User{}, ErrUserInvalidEmailOrPassword // Password does not match
	}

	return dbUser, nil // Password matches
}

// GetUserProfile retrieves the user profile
func (svc *UserService) GetUserProfile(ctx context.Context, userID int64) (domain.User, error) {
	// Retrieve the user from the database
	user, err := svc.repo.GetByID(ctx, userID)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return domain.User{}, repository.ErrUserNotFound // User not found
		}
		return domain.User{}, err
	}

	return user, nil // User found
}

// UpdateUserProfile updates the user profile
func (svc *UserService) UpdateUserProfile(ctx context.Context, user domain.User) error {
	// Encrypt the password if it is provided
	if user.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.Password = string(hash)
	}

	if user.Email == "" {
		return errors.New("email cannot be empty")
	}

	err := svc.repo.Update(ctx, user)
	if err != nil {
		return err
	}

	// Update Elasticsearch index
	if svc.searchSvc != nil {
		_ = svc.searchSvc.IndexUser(ctx, user)
	}

	return nil
}

// DeleteUser deletes a user
func (svc *UserService) DeleteUser(ctx context.Context, userID int64) error {
	// Delete the user from the database
	err := svc.repo.Delete(ctx, userID)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return ErrUserInvalidEmailOrPassword // User not found
		}
		return err
	}

	// Delete Elasticsearch index
	if svc.searchSvc != nil {
		_ = svc.searchSvc.DeleteUserIndex(ctx, userID)
	}

	return nil // User deleted successfully
}

// FindOrCreateUserByPhone finds a user by phone number or creates a new user if not found
func (svc *UserService) FindOrCreateUserByPhone(ctx context.Context, phone string) (domain.User, error) {
	// Check if the user exists
	user, err := svc.repo.GetByPhone(ctx, phone)
	if err == nil {
		return user, nil // User found successfully
	}

	if err != repository.ErrUserNotFound {
		return domain.User{}, err // Return if it's an unexpected error
	}

	// Create a new user if not found
	newUser := domain.User{
		Phone: phone,
		Name:  "用户" + phone[len(phone)-4:], // Default name using last 4 digits of phone
	}

	err = svc.repo.Create(ctx, newUser)
	if err != nil && err != repository.ErrUserDuplicate {
		return domain.User{}, err
	}

	// Get the created user
	createdUser, err := svc.repo.GetByPhone(ctx, phone)
	if err != nil {
		return domain.User{}, err
	}

	// Index the user to Elasticsearch
	if svc.searchSvc != nil {
		_ = svc.searchSvc.IndexUser(ctx, createdUser)
	}

	return createdUser, nil
}

// FindOrCreateUserByWeChat finds a user by WeChat info or creates a new user if not found
func (svc *UserService) FindOrCreateUserByWeChat(ctx context.Context, info domain.WechatInfo) (domain.User, error) {
	u, err := svc.repo.GetByWeChat(ctx, info.OpenID)
	if err == nil {
		return u, nil
	}

	if err != repository.ErrUserNotFound {
		return domain.User{}, err // Return if it's an unexpected error
	}

	// Create new user with WeChat info
	newUser := domain.User{
		WeChatInfo: info,
	}

	err = svc.repo.Create(ctx, newUser)
	if err != nil && err != repository.ErrUserDuplicate {
		return newUser, err
	}

	// Get the created user
	createdUser, err := svc.repo.GetByWeChat(ctx, info.OpenID)
	if err != nil {
		return domain.User{}, err
	}

	// Index the user to Elasticsearch
	if svc.searchSvc != nil {
		_ = svc.searchSvc.IndexUser(ctx, createdUser)
	}

	return createdUser, nil
}

// UpdateUserBalance updates the user's balance
func (svc *UserService) UpdateUserBalance(ctx context.Context, userID int64, amount int64) error {
	err := svc.repo.UpdateBalance(ctx, userID, amount)

	// If successful, update the user index in Elasticsearch
	if err == nil && svc.searchSvc != nil {
		user, err := svc.repo.GetByID(ctx, userID)
		if err == nil {
			_ = svc.searchSvc.IndexUser(ctx, user)
		}
	}

	return err
}
