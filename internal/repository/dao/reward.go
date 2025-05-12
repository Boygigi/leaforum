package dao

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type Reward struct {
	Id           int64  `gorm:"primaryKey,autoIncrement" bson:"id,omitempty"`
	Biz          string `gorm:"index:biz_biz_id"`
	BizId        int64  `gorm:"index:biz_biz_id"`
	BizName      string
	TargetUserId int64 `gorm:"index"` // The user being rewarded
	Status       uint8
	UserId       int64 // The user who initiated the reward
	Amount       int64
	CreatedAt    int64
	UpdatedAt    int64
}

type RewardDAOInterface interface {
	Insert(ctx context.Context, r Reward) (int64, error)
	GetReward(ctx context.Context, rid int64) (Reward, error)
	UpdateStatus(ctx context.Context, rid int64, status uint8) error
}

type RewardGORMDAO struct {
	db *gorm.DB
}

func NewRewardGORMDAO(db *gorm.DB) RewardDAOInterface {
	return &RewardGORMDAO{db: db}
}

func (dao *RewardGORMDAO) Insert(ctx context.Context, r Reward) (int64, error) {
	now := time.Now().UnixMilli()
	r.CreatedAt = now
	r.UpdatedAt = now
	return r.Id, dao.db.WithContext(ctx).Create(&r).Error
}

func (dao *RewardGORMDAO) GetReward(ctx context.Context, rid int64) (Reward, error) {
	var r Reward
	return r, dao.db.WithContext(ctx).Where("id = ?", rid).First(&r).Error
}

func (dao *RewardGORMDAO) UpdateStatus(ctx context.Context, rid int64, status uint8) error {
	return dao.db.WithContext(ctx).Model(&Reward{}).Where("id = ?", rid).Updates(
		map[string]any{
			"status":     status,
			"updated_at": time.Now().UnixMilli(),
		},
	).Error
}
