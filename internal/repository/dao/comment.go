package dao

import (
	"context"

	"gorm.io/gorm"
)

// Comment database model
type Comment struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	Content   string `gorm:"type:text;not null"`
	UserID    int64  `gorm:"index;not null"` // Create index
	UserName  string `gorm:"type:varchar(100);not null"`
	Biz       string `gorm:"type:varchar(20);not null;index:idx_biz_biz_id"` // Composite index biz + biz_id
	BizID     int64  `gorm:"not null;index:idx_biz_biz_id"`                  // Composite index biz + biz_id
	ParentID  int64  `gorm:"index;default:0"`                                // Parent comment ID, create index
	RootID    int64  `gorm:"index;default:0"`                                // Root comment ID, create index
	Status    uint8  `gorm:"default:1"`                                      // Comment status
	CreatedAt int64  `gorm:"autoCreateTime"`
	UpdatedAt int64  `gorm:"autoUpdateTime"`
}

// CommentDAO interface
type CommentDAO interface {
	// Insert inserts a comment
	Insert(ctx context.Context, comment Comment) (int64, error)
	// GetByID gets a comment by ID
	GetByID(ctx context.Context, id int64) (Comment, error)
	// GetRootComments gets a list of root comments
	GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]Comment, error)
	// GetChildrenComments gets a list of child comments
	GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]Comment, error)
	// CountChildrenComments counts the number of child comments
	CountChildrenComments(ctx context.Context, parentID int64) (int64, error)
	// DeleteByID deletes a comment and all its child comments
	DeleteByID(ctx context.Context, id int64) error
	// GetHotComments gets hot comments (sorted by the number of child comments in descending order)
	GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]Comment, error)
}

// GORMCommentDAO GORM implementation of CommentDAO
type GORMCommentDAO struct {
	db *gorm.DB
}

// NewGORMCommentDAO creates a new GORMCommentDAO
func NewGORMCommentDAO(db *gorm.DB) CommentDAO {
	return &GORMCommentDAO{
		db: db,
	}
}

// Insert inserts a comment
func (dao *GORMCommentDAO) Insert(ctx context.Context, comment Comment) (int64, error) {
	// If it's a child comment, set rootID
	if comment.ParentID > 0 {
		var parent Comment
		err := dao.db.WithContext(ctx).Where("id = ?", comment.ParentID).First(&parent).Error
		if err != nil {
			return 0, err
		}

		if parent.RootID > 0 {
			// Parent comment is a child comment
			comment.RootID = parent.RootID
		} else {
			// Parent comment is a root comment
			comment.RootID = parent.ID
		}
	}

	err := dao.db.WithContext(ctx).Create(&comment).Error
	return comment.ID, err
}

// GetByID gets a comment by ID
func (dao *GORMCommentDAO) GetByID(ctx context.Context, id int64) (Comment, error) {
	var comment Comment
	err := dao.db.WithContext(ctx).Where("id = ?", id).First(&comment).Error
	return comment, err
}

// GetRootComments gets a list of root comments (paginated)
func (dao *GORMCommentDAO) GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]Comment, error) {
	var comments []Comment

	query := dao.db.WithContext(ctx).Where("biz = ? AND biz_id = ? AND parent_id <= 0", biz, bizID)

	// Paginate using minID
	if minID > 0 {
		query = query.Where("id < ?", minID)
	}

	err := query.Order("id DESC").
		Limit(limit).
		Find(&comments).Error

	return comments, err
}

// GetChildrenComments gets a list of child comments
func (dao *GORMCommentDAO) GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]Comment, error) {
	var comments []Comment

	query := dao.db.WithContext(ctx).Where("parent_id = ?", parentID)

	// Paginate using minID
	if minID > 0 {
		query = query.Where("id < ?", minID)
	}

	err := query.Order("id DESC").
		Limit(limit).
		Find(&comments).Error

	return comments, err
}

// CountChildrenComments counts the number of child comments
func (dao *GORMCommentDAO) CountChildrenComments(ctx context.Context, parentID int64) (int64, error) {
	var count int64
	err := dao.db.WithContext(ctx).Model(&Comment{}).
		Where("parent_id = ?", parentID).
		Count(&count).Error
	return count, err
}

// DeleteByID deletes a comment and all its child comments
func (dao *GORMCommentDAO) DeleteByID(ctx context.Context, id int64) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Recursively find and delete all child comments
		return dao.recursiveDelete(tx, id)
	})
}

func (dao *GORMCommentDAO) recursiveDelete(tx *gorm.DB, id int64) error {
	// Find direct child comments
	var childIDs []int64
	if err := tx.Model(&Comment{}).
		Where("parent_id = ?", id).
		Pluck("id", &childIDs).Error; err != nil {
		return err
	}

	// Recursively delete each child comment
	for _, childID := range childIDs {
		if err := dao.recursiveDelete(tx, childID); err != nil {
			return err
		}
	}

	// Delete the current comment
	return tx.Where("id = ?", id).Delete(&Comment{}).Error
}

// GetHotComments gets hot comments (should be used with cache)
func (dao *GORMCommentDAO) GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]Comment, error) {
	// Here we can sort by the number of child comments, but in practice, a more complex hot algorithm may be needed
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
