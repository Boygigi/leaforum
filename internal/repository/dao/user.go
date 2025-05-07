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

type UserDAOInterface interface {
	// Insert inserts a new user into the database
	Insert(ctx context.Context, user User) error
	// GetByEmail retrieves a user by email from the database
	GetByEmail(ctx context.Context, email string) (User, error)
	// GetByID retrieves a user by ID from the database
	GetByID(ctx context.Context, id int64) (User, error)
	// Update updates a user in the database
	Update(ctx context.Context, user User) error
	// Delete deletes a user from the database
	Delete(ctx context.Context, id int64) error
	// GetByPhone retrieves a user by phone number from the database
	GetByPhone(ctx context.Context, phone string) (User, error)
	// GetByWeChat retrieves a user by WeChat OpenID from the database
	GetByWeChat(ctx context.Context, openID string) (User, error)
	// UpdateBalance updates the user's balance in the database
	UpdateBalance(ctx context.Context, userID int64, amount int64) error
}

type GormUserDAO struct {
	db *gorm.DB
}

// NewUserDAO creates a new UserDAO instance
func NewUserDAO(db *gorm.DB) UserDAOInterface {
	return &GormUserDAO{db: db}
}

// User represents the user table in the database
type User struct {
	ID   int64 `gorm:"primaryKey,autoIncrement"`
	Name string
	// sql.NullString is used to allow NULL values in the database
	Email         sql.NullString `gorm:"type:varchar(255);uniqueIndex"`
	Phone         sql.NullString `gorm:"type:varchar(20);uniqueIndex"`
	Password      string
	CreateAt      int64
	UpdateAt      int64
	WeChatUnionID sql.NullString `gorm:"type:varchar(255);uniqueIndex"`
	WeChatOpenID  sql.NullString `gorm:"type:varchar(255);uniqueIndex"`
	Balance       int64          `gorm:"default:0"` // 用户余额，单位：分
}

// Insert inserts a new user into the database
// It returns an error if the insertion fails.
func (ud *GormUserDAO) Insert(ctx context.Context, user User) error {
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
func (ud *GormUserDAO) GetByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := ud.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// GetByID retrieves a user by ID from the database
// It returns the user and an error if the retrieval fails.
func (ud *GormUserDAO) GetByID(ctx context.Context, id int64) (User, error) {
	var user User
	err := ud.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// Update updates a user in the database
func (ud *GormUserDAO) Update(ctx context.Context, user User) error {
	user.UpdateAt = time.Now().UnixMilli()
	err := ud.db.WithContext(ctx).Model(&user).Where("id = ?", user.ID).Updates(user).Error
	if err != nil {
		return err
	}
	return nil
}

// Delete deletes a user from the database
func (ud *GormUserDAO) Delete(ctx context.Context, id int64) error {
	err := ud.db.WithContext(ctx).Delete(&User{}, id).Error
	if err != nil {
		return err
	}
	return nil
}

// GetByPhone retrieves a user by phone number from the database
func (ud *GormUserDAO) GetByPhone(ctx context.Context, phone string) (User, error) {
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

// GetByWeChat retrieves a user by WeChat OpenID from the database
func (ud *GormUserDAO) GetByWeChat(ctx context.Context, openID string) (User, error) {
	var user User
	err := ud.db.WithContext(ctx).Where("wechat_open_id = ?", openID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}

// UpdateBalance updates the user's balance in the database
func (ud *GormUserDAO) UpdateBalance(ctx context.Context, userID int64, amount int64) error {
	return ud.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).
		Update("balance", gorm.Expr("balance + ?", amount)).
		Update("update_at", time.Now().UnixMilli()).Error
}
