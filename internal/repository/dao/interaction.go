package dao

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = gorm.ErrRecordNotFound

// Table structure for interaction
type Interaction struct {
	ID int64 `gorm:"primaryKey,autoIncrement"`
	// BizID used to identify the business like article, comment, etc.
	BizID        int64  `gorm:"uniqueIndex:idx_biz_id"`
	Biz          string `gorm:"uniqueIndex:idx_biz_id;type:varchar(255)"`
	ViewCount    int64
	LikeCount    int64
	CollectCount int64
	CreatedAt    int64
	UpdatedAt    int64
}

type UserLikeBiz struct {
	ID int64 `gorm:"primaryKey,autoIncrement"`
	// Union unique index for biz、 bizId and uid
	// WHERE biz = 'article' AND bizId = 1 AND uid = 1
	Biz       string `gorm:"uniqueIndex:uid_biz_id_type;type:varchar(255)"`
	BizID     int64  `gorm:"uniqueIndex:uid_biz_id_type"`
	Uid       int64  `gorm:"uniqueIndex:uid_biz_id_type"`
	CreatedAt int64
	UpdatedAt int64
	// Status 0 for deleted, 1 for liked (soft delete)
	Status uint8
}

type Collection struct {
	ID        int64  `gorm:"primaryKey,autoIncrement"`
	Name      string `gorm:"type:varchar(255)"`
	Uid       int64
	CreatedAt int64
	UpdatedAt int64
}

type UserCollectionBiz struct {
	ID           int64  `gorm:"primaryKey,autoIncrement"`
	CollectionID int64  `gorm:"index"`
	Biz          string `gorm:"uniqueIndex:uid_biz_id_type;type:varchar(255)"`
	BizID        int64  `gorm:"uniqueIndex:uid_biz_id_type"`
	Uid          int64  `gorm:"uniqueIndex:uid_biz_id_type"`
	CreatedAt    int64
	UpdatedAt    int64
}

type InteractionDAOInterface interface {
	IncrViewCount(ctx context.Context, biz string, bizId int64) error
	BatchIncrViewCount(ctx context.Context, biz []string, bizIds []int64) error
	InsertLikeInfo(ctx context.Context, biz string, bizId, uid int64) error
	GetLikeInfo(ctx context.Context, biz string, bizId, uid int64) (UserLikeBiz, error)
	DeleteLikeInfo(ctx context.Context, biz string, bizId, uid int64) error
	Get(ctx context.Context, biz string, bizId int64) (Interaction, error)
	InsertCollectionBiz(ctx context.Context, cb UserCollectionBiz) error
	GetCollectionInfo(ctx context.Context, biz string, bizId, uid int64) (UserCollectionBiz, error)
	DeleteCollectionInfo(ctx context.Context, biz string, bizId, uid int64) error
	GetByIds(ctx context.Context, biz string, ids []int64) ([]Interaction, error)
}

type GormInteractionDAO struct {
	db *gorm.DB
}

func NewGormInteractionDAO(db *gorm.DB) InteractionDAOInterface {
	return &GormInteractionDAO{
		db: db,
	}
}

// IncrViewCount increments the view count for a specific business and ID
func (dao *GormInteractionDAO) IncrViewCount(ctx context.Context, biz string, bizId int64) error {
	now := time.Now().UnixMilli()
	return dao.db.WithContext(ctx).Clauses(clause.OnConflict{
		DoUpdates: clause.Assignments(map[string]any{
			"view_count": gorm.Expr("view_count + 1"),
			"updated_at": now,
		}),
	}).Create(&Interaction{
		BizID:     bizId,
		Biz:       biz,
		ViewCount: 1,
		CreatedAt: now,
		UpdatedAt: now,
	}).Error
}

// InsertLikeInfo inserts a new like info into the database
func (dao *GormInteractionDAO) InsertLikeInfo(ctx context.Context, biz string, bizId, uid int64) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UnixMilli()
		// Update the user like info table
		err := tx.Clauses(clause.OnConflict{
			// If the record already exists, update the status and updated_at fields
			DoUpdates: clause.Assignments(map[string]any{
				"status":     1,
				"updated_at": now,
			}),
			// else create a new record
		}).Create(&UserLikeBiz{
			Biz:       biz,
			BizID:     bizId,
			Uid:       uid,
			Status:    1,
			CreatedAt: now,
			UpdatedAt: now,
		}).Error
		if err != nil {
			return err
		}
		// Update the interaction table
		return tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"like_count": gorm.Expr("like_count + 1"),
				"updated_at": now,
			}),
		}).Create(&Interaction{
			BizID:     bizId,
			Biz:       biz,
			LikeCount: 1,
			CreatedAt: now,
			UpdatedAt: now,
		}).Error
	})
}

// DeleteLikeInfo deletes a like info from the database
func (dao *GormInteractionDAO) DeleteLikeInfo(ctx context.Context, biz string, bizId, uid int64) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UnixMilli()
		// Soft delete the user like info (set status to 0)
		err := tx.Model(&UserLikeBiz{}).Where("biz = ? AND biz_id = ? AND uid = ?", biz, bizId, uid).Updates(
			map[string]any{
				"status":     0,
				"updated_at": now,
			}).Error
		if err != nil {
			return err
		}
		// Update the interaction table
		return tx.Model(&Interaction{}).Where("biz = ? AND biz_id = ?", biz, bizId).Updates(
			map[string]any{
				"like_count": gorm.Expr("like_count - 1"),
				"updated_at": now,
			}).Error
	})
}

// GetLikeInfo retrieves the like info for a specific business and ID
func (dao *GormInteractionDAO) GetLikeInfo(ctx context.Context, biz string, bizId, uid int64) (UserLikeBiz, error) {
	var likeInfo UserLikeBiz
	err := dao.db.WithContext(ctx).Where("biz = ? AND biz_id = ? AND uid = ?", biz, bizId, uid).First(&likeInfo).Error
	if err != nil {
		return UserLikeBiz{}, err
	}
	return likeInfo, nil
}

// GetCollectionInfo retrieves the collection info for a specific business and ID
func (dao *GormInteractionDAO) GetCollectionInfo(ctx context.Context, biz string, bizId, uid int64) (UserCollectionBiz, error) {
	var collection UserCollectionBiz
	err := dao.db.WithContext(ctx).Where("biz = ? AND biz_id = ? AND uid = ?", biz, bizId, uid).First(&collection).Error
	if err != nil {
		return UserCollectionBiz{}, err
	}
	return collection, nil
}

// InsertCollectionBiz inserts a new collection business info into the database
func (dao *GormInteractionDAO) InsertCollectionBiz(ctx context.Context, cb UserCollectionBiz) error {
	now := time.Now().UnixMilli()
	cb.UpdatedAt = now
	cb.CreatedAt = now
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := dao.db.WithContext(ctx).Create(&cb).Error
		if err != nil {
			return err
		}

		return tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"collect_count": gorm.Expr("collect_count + 1"),
				"updated_at":    now,
			}),
		}).Create(&Interaction{
			CollectCount: 1,
			CreatedAt:    now,
			UpdatedAt:    now,
			BizID:        cb.BizID,
			Biz:          cb.Biz,
		}).Error
	})
}

// Get retrieves the interaction information for a specific business and ID
func (dao *GormInteractionDAO) Get(ctx context.Context, biz string, bizId int64) (Interaction, error) {
	var interaction Interaction
	err := dao.db.WithContext(ctx).Where("biz = ? AND biz_id = ?", biz, bizId).First(&interaction).Error
	if err != nil {
		return Interaction{}, err
	}
	return interaction, nil
}

// DeleteCollectionInfo deletes a collection info from the database
func (dao *GormInteractionDAO) DeleteCollectionInfo(ctx context.Context, biz string, bizId, uid int64) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete the collection info
		result := tx.Where("biz = ? AND biz_id = ? AND uid = ?", biz, bizId, uid).Delete(&UserCollectionBiz{})
		if result.Error != nil {
			return result.Error
		}

		// If no rows were affected, the record doesn't exist
		if result.RowsAffected == 0 {
			return nil // Not an error, just no collection to delete
		}

		now := time.Now().UnixMilli()
		// Update the interaction table
		return tx.Model(&Interaction{}).Where("biz = ? AND biz_id = ?", biz, bizId).Updates(
			map[string]any{
				"collect_count": gorm.Expr("collect_count - 1"),
				"updated_at":    now,
			}).Error
	})
}

// GetByIds retrieves interactions for multiple IDs
func (dao *GormInteractionDAO) GetByIds(ctx context.Context, biz string, ids []int64) ([]Interaction, error) {
	var interactions []Interaction
	err := dao.db.WithContext(ctx).Where("biz = ? AND biz_id IN ?", biz, ids).Find(&interactions).Error
	if err != nil {
		return nil, err
	}
	return interactions, nil
}

// BatchIncrViewCount increments the view count for multiple businesses and IDs.
// biz and bizIds should be of the same length.
func (dao *GormInteractionDAO) BatchIncrViewCount(ctx context.Context, biz []string, bizIds []int64) error {
	// p.s. If the bizid are equal, we can combine them into one, than update it using N
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txDao := NewGormInteractionDAO(tx)

		for i, b := range biz {
			err := txDao.IncrViewCount(ctx, b, bizIds[i])
			if err != nil {
				return err
			}
		}
		return nil
	})
}
