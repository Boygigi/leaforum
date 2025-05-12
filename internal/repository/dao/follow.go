package dao

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// FollowRelation table for follow relationships
type FollowRelation struct {
	ID int64 `gorm:"primaryKey,autoIncrement,column:id"`

	// Create a composite unique index here
	Follower int64 `gorm:"type:int(11);not null;uniqueIndex:follower_followee"`
	Followee int64 `gorm:"type:int(11);not null;uniqueIndex:follower_followee"`

	Status uint8

	CreatedAt int64
	UpdatedAt int64
}

// FollowStatistics table for follow statistics
type FollowStatistics struct {
	ID  int64 `gorm:"primaryKey,autoIncrement,column:id"`
	Uid int64 `gorm:"unique"`
	// Number of followers
	Followers int64
	// Number of people followed
	Followees int64

	UpdatedAt int64
	CreatedAt int64
}

const (
	FollowRelationStatusUnknown uint8 = iota
	FollowRelationStatusActive
	FollowRelationStatusInactive
)

type FollowRelationDAO interface {
	// FindFolloweeList gets the list of people someone is following
	FindFolloweeList(ctx context.Context, follower, offset, limit int64) ([]FollowRelation, error)
	// FindFollowerList gets the list of someone's followers
	FindFollowerList(ctx context.Context, followee, offset, limit int64) ([]FollowRelation, error)
	// FindFollowRelation queries a follow relationship
	FindFollowRelation(ctx context.Context, follower int64, followee int64) (FollowRelation, error)
	// CreateFollowRelation creates a follow relationship
	CreateFollowRelation(ctx context.Context, fr FollowRelation) error
	// UpdateStatus updates the follow status
	UpdateStatus(ctx context.Context, followee int64, follower int64, status uint8) error
	// CountFollowers counts the number of followers
	CountFollowers(ctx context.Context, uid int64) (int64, error)
	// CountFollowees counts the number of people someone is following
	CountFollowees(ctx context.Context, uid int64) (int64, error)
	// UpsertStatistics updates or inserts statistics data
	UpsertStatistics(ctx context.Context, uid int64, followers int64, followees int64) error
	// FindStatistics queries statistics data
	FindStatistics(ctx context.Context, uid int64) (FollowStatistics, error)
}

// GORMFollowRelationDAO GORM implementation of FollowRelationDAO
type GORMFollowRelationDAO struct {
	db *gorm.DB
}

// NewFollowRelationDAO creates a FollowRelationDAO instance
func NewFollowRelationDAO(db *gorm.DB) FollowRelationDAO {
	return &GORMFollowRelationDAO{
		db: db,
	}
}

func (dao *GORMFollowRelationDAO) FindFolloweeList(ctx context.Context, follower, offset, limit int64) ([]FollowRelation, error) {
	var res []FollowRelation
	err := dao.db.WithContext(ctx).Where("follower = ? AND status = ?", follower, FollowRelationStatusActive).
		Offset(int(offset)).Limit(int(limit)).Order("id DESC").Find(&res).Error
	return res, err
}

func (dao *GORMFollowRelationDAO) FindFollowerList(ctx context.Context, followee, offset, limit int64) ([]FollowRelation, error) {
	var res []FollowRelation
	err := dao.db.WithContext(ctx).Where("followee = ? AND status = ?", followee, FollowRelationStatusActive).
		Offset(int(offset)).Limit(int(limit)).Order("id DESC").Find(&res).Error
	return res, err
}

func (dao *GORMFollowRelationDAO) FindFollowRelation(ctx context.Context, follower int64, followee int64) (FollowRelation, error) {
	var res FollowRelation
	err := dao.db.WithContext(ctx).Where("follower = ? AND followee = ?", follower, followee).First(&res).Error
	return res, err
}

func (dao *GORMFollowRelationDAO) CreateFollowRelation(ctx context.Context, fr FollowRelation) error {
	now := time.Now().Unix()
	fr.CreatedAt = now
	fr.UpdatedAt = now
	return dao.db.WithContext(ctx).Create(&fr).Error
}

func (dao *GORMFollowRelationDAO) UpdateStatus(ctx context.Context, followee int64, follower int64, status uint8) error {
	return dao.db.WithContext(ctx).Model(&FollowRelation{}).
		Where("follower = ? AND followee = ?", follower, followee).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now().Unix(),
		}).Error
}

func (dao *GORMFollowRelationDAO) CountFollowers(ctx context.Context, uid int64) (int64, error) {
	var count int64
	err := dao.db.WithContext(ctx).Model(&FollowRelation{}).
		Where("followee = ? AND status = ?", uid, FollowRelationStatusActive).
		Count(&count).Error
	return count, err
}

func (dao *GORMFollowRelationDAO) CountFollowees(ctx context.Context, uid int64) (int64, error) {
	var count int64
	err := dao.db.WithContext(ctx).Model(&FollowRelation{}).
		Where("follower = ? AND status = ?", uid, FollowRelationStatusActive).
		Count(&count).Error
	return count, err
}

func (dao *GORMFollowRelationDAO) UpsertStatistics(ctx context.Context, uid int64, followers int64, followees int64) error {
	now := time.Now().UnixMilli()

	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var stats FollowStatistics
		err := tx.Where("uid = ?", uid).First(&stats).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Record does not exist, create a new record
				stats = FollowStatistics{
					Uid:       uid,
					Followers: followers,
					Followees: followees,
					CreatedAt: now,
					UpdatedAt: now,
				}
				return tx.Create(&stats).Error
			}
			return err
		}

		// Record exists, update
		stats.Followers = followers
		stats.Followees = followees
		stats.UpdatedAt = now
		return tx.Save(&stats).Error
	})
}

func (dao *GORMFollowRelationDAO) FindStatistics(ctx context.Context, uid int64) (FollowStatistics, error) {
	var res FollowStatistics
	err := dao.db.WithContext(ctx).Where("uid = ?", uid).First(&res).Error
	return res, err
}
