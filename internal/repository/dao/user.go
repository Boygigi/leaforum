package dao

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrUserDuplicateEntry = errors.New("duplicate email entry")
	ErrUserDuplicate      = errors.New("duplicate email or phone entry")
	ErrUserNotFound       = errors.New("user not found")
)

type UserDAO struct {
	db *gorm.DB
}

// NewUserDAO creates a new UserDAO instance
func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{db: db}
}

// User represents the user table in the database
type User struct {
	ID int64 `gorm:"primaryKey,autoIncrement"`
	// sql.NullString is used to allow NULL values in the database
	Email    sql.NullString `gorm:"type:varchar(255);uniqueIndex"`
	Phone    sql.NullString `gorm:"type:varchar(20);uniqueIndex"`
	Password string
	CreateAt int64
	UpdateAt int64
}

// Insert inserts a new user into the database
// It returns an error if the insertion fails.
func (ud *UserDAO) Insert(ctx context.Context, user User) error {
	now := time.Now().UnixMilli()
	user.CreateAt = now
	user.UpdateAt = now
	err := ud.db.WithContext(ctx).Create(&user).Error
	if mysqlError, ok := err.(*mysql.MySQLError); ok && mysqlError.Number == 1062 {
		// Duplicate Email or Phone entry
		return ErrUserDuplicate
	}
	return err
}

// GetByEmail retrieves a user by email from the database
// It returns the user and an error if the retrieval fails.
func (ud *UserDAO) GetByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := ud.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// GetByID retrieves a user by ID from the database
// It returns the user and an error if the retrieval fails.
func (ud *UserDAO) GetByID(ctx context.Context, id int64) (User, error) {
	var user User
	err := ud.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// Update updates a user in the database
func (ud *UserDAO) Update(ctx context.Context, user User) error {
	user.UpdateAt = time.Now().UnixMilli()
	err := ud.db.WithContext(ctx).Model(&user).Where("id = ?", user.ID).Updates(user).Error
	if err != nil {
		return err
	}
	return nil
}

// Delete deletes a user from the database
func (ud *UserDAO) Delete(ctx context.Context, id int64) error {
	err := ud.db.WithContext(ctx).Delete(&User{}, id).Error
	if err != nil {
		return err
	}
	return nil
}

// FindByPhone retrieves a user by phone number from the database
func (ud *UserDAO) FindByPhone(ctx context.Context, phone string) (User, error) {
	var user User
	err := ud.db.WithContext(ctx).Where("phone = ?", phone).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}
