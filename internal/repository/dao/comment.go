package dao

import (
	"context"

	"gorm.io/gorm"
)

// Comment 评论数据库模型
type Comment struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	Content   string `gorm:"type:text;not null"`
	UserID    int64  `gorm:"index;not null"` // 创建索引
	UserName  string `gorm:"type:varchar(100);not null"`
	Biz       string `gorm:"type:varchar(20);not null;index:idx_biz_biz_id"` // 联合索引 biz + biz_id
	BizID     int64  `gorm:"not null;index:idx_biz_biz_id"`                  // 联合索引 biz + biz_id
	ParentID  int64  `gorm:"index;default:0"`                                // 父评论ID，创建索引
	RootID    int64  `gorm:"index;default:0"`                                // 根评论ID，创建索引
	Status    uint8  `gorm:"default:1"`                                      // 评论状态
	CreatedAt int64  `gorm:"autoCreateTime"`
	UpdatedAt int64  `gorm:"autoUpdateTime"`
}

// CommentDAO 评论DAO接口
type CommentDAO interface {
	// Insert 插入评论
	Insert(ctx context.Context, comment Comment) (int64, error)
	// GetByID 根据ID获取评论
	GetByID(ctx context.Context, id int64) (Comment, error)
	// GetRootComments 获取根评论列表
	GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]Comment, error)
	// GetChildrenComments 获取子评论列表
	GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]Comment, error)
	// CountChildrenComments 统计子评论数量
	CountChildrenComments(ctx context.Context, parentID int64) (int64, error)
	// DeleteByID 删除评论及其所有子评论
	DeleteByID(ctx context.Context, id int64) error
	// GetHotComments 获取热门评论（按子评论数量降序）
	GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]Comment, error)
}

// GORMCommentDAO GORM实现的评论DAO
type GORMCommentDAO struct {
	db *gorm.DB
}

// NewGORMCommentDAO 创建GORM评论DAO
func NewGORMCommentDAO(db *gorm.DB) CommentDAO {
	return &GORMCommentDAO{
		db: db,
	}
}

// Insert 插入评论
func (dao *GORMCommentDAO) Insert(ctx context.Context, comment Comment) (int64, error) {
	// 如果是子评论，设置rootID
	if comment.ParentID > 0 {
		var parent Comment
		err := dao.db.WithContext(ctx).Where("id = ?", comment.ParentID).First(&parent).Error
		if err != nil {
			return 0, err
		}

		if parent.RootID > 0 {
			// 父评论是子评论
			comment.RootID = parent.RootID
		} else {
			// 父评论是根评论
			comment.RootID = parent.ID
		}
	}

	err := dao.db.WithContext(ctx).Create(&comment).Error
	return comment.ID, err
}

// GetByID 根据ID获取评论
func (dao *GORMCommentDAO) GetByID(ctx context.Context, id int64) (Comment, error) {
	var comment Comment
	err := dao.db.WithContext(ctx).Where("id = ?", id).First(&comment).Error
	return comment, err
}

// GetRootComments 获取根评论列表（分页）
func (dao *GORMCommentDAO) GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]Comment, error) {
	var comments []Comment

	query := dao.db.WithContext(ctx).Where("biz = ? AND biz_id = ? AND parent_id <= 0", biz, bizID)

	// 使用minID分页
	if minID > 0 {
		query = query.Where("id < ?", minID)
	}

	err := query.Order("id DESC").
		Limit(limit).
		Find(&comments).Error

	return comments, err
}

// GetChildrenComments 获取子评论列表
func (dao *GORMCommentDAO) GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]Comment, error) {
	var comments []Comment

	query := dao.db.WithContext(ctx).Where("parent_id = ?", parentID)

	// 使用minID分页
	if minID > 0 {
		query = query.Where("id < ?", minID)
	}

	err := query.Order("id DESC").
		Limit(limit).
		Find(&comments).Error

	return comments, err
}

// CountChildrenComments 统计子评论数量
func (dao *GORMCommentDAO) CountChildrenComments(ctx context.Context, parentID int64) (int64, error) {
	var count int64
	err := dao.db.WithContext(ctx).Model(&Comment{}).
		Where("parent_id = ?", parentID).
		Count(&count).Error
	return count, err
}

// DeleteByID 删除评论及其所有子评论
func (dao *GORMCommentDAO) DeleteByID(ctx context.Context, id int64) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 递归查找并删除所有子评论
		return dao.recursiveDelete(tx, id)
	})
}

func (dao *GORMCommentDAO) recursiveDelete(tx *gorm.DB, id int64) error {
	// 查找直接子评论
	var childIDs []int64
	if err := tx.Model(&Comment{}).
		Where("parent_id = ?", id).
		Pluck("id", &childIDs).Error; err != nil {
		return err
	}

	// 递归删除每个子评论
	for _, childID := range childIDs {
		if err := dao.recursiveDelete(tx, childID); err != nil {
			return err
		}
	}

	// 删除当前评论
	return tx.Where("id = ?", id).Delete(&Comment{}).Error
}

// GetHotComments 获取热门评论（需配合缓存使用）
func (dao *GORMCommentDAO) GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]Comment, error) {
	// 这里可以按照子评论数量排序，但实际中可能需要更复杂的热门算法
	var comments []Comment

	subQuery := dao.db.Model(&Comment{}).
		Select("parent_id, count(*) as child_count").
		Where("parent_id > 0").
		Group("parent_id")

	err := dao.db.WithContext(ctx).
		Table("comments c").
		Joins("LEFT JOIN (?) AS cc ON c.id = cc.parent_id", subQuery).
		Where("c.biz = ? AND c.biz_id = ? AND c.parent_id <= 0", biz, bizID).
		Order("COALESCE(cc.child_count, 0) DESC, c.id DESC").
		Limit(limit).
		Find(&comments).Error

	return comments, err
}
