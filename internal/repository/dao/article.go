package dao

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type ArticleDaoInterface interface {
	Insert(ctx context.Context, article Article) (int64, error)
}

type ArticleGORMDAO struct {
	db *gorm.DB
}

func NewArticleDAO(db *gorm.DB) ArticleDaoInterface {
	return &ArticleGORMDAO{
		db: db,
	}
}

// Article is the model for the article table
// For production database
type Article struct {
	ID        int64  `gorm:"primaryKey,autoIncrement"`
	Title     string `gorm:"type:varchar(1024)"`
	Content   string `gorm:"type:BLOB"`
	AuthorID  int64  `gorm:"index:aid_ctime"`
	CreatedAt int64  `gorm:"index:aid_ctime"`
	UpdatedAt int64
}

// Insert inserts a new article into the database
func (dao *ArticleGORMDAO) Insert(ctx context.Context, article Article) (int64, error) {
	now := time.Now().UnixMilli()
	article.CreatedAt = now
	article.UpdatedAt = now
	if err := dao.db.WithContext(ctx).Create(&article).Error; err != nil {
		return 0, err
	}
	return article.ID, nil
}
