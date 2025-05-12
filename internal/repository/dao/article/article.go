package article

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ArticleDaoInterface interface {
	Insert(ctx context.Context, article Article) (int64, error)
	UpdateByID(ctx context.Context, article Article) error
	Sync(ctx context.Context, article Article) (int64, error)
	Upsert(ctx context.Context, article PublishArticle) error
	SyncStatus(ctx context.Context, articleID, authorID int64, status uint8) error
	FindByAuthor(ctx context.Context, authorID int64, offset, limit int) ([]Article, error)
	FindById(ctx context.Context, id, uid int64) (Article, error)
	FindPublicArticleById(ctx context.Context, id int64) (PublishArticle, error)
	ListPublic(ctx context.Context, startTime time.Time, offset, limit int) ([]PublishArticle, error)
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
	ImageURLs string `gorm:"type:text"` // Storing URLs as JSON string
	AuthorID  int64  `gorm:"index:aid_ctime"`
	CreatedAt int64  `gorm:"index:aid_ctime"`
	UpdatedAt int64
	Status    uint8
}

// Maybe there is more fields in the struct
// For online database
type PublishArticle struct {
	Article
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

// Update updates an existing article in the database
func (dao *ArticleGORMDAO) UpdateByID(ctx context.Context, article Article) error {
	now := time.Now().UnixMilli()
	article.UpdatedAt = now
	// Use map[string]any to avoid updating all fields
	// Use author_id to ensure the user is the author of the article
	res := dao.db.WithContext(ctx).Model(&Article{}).Where("id = ? AND author_id = ?", article.ID, article.AuthorID).Updates(map[string]any{
		"title":      article.Title,
		"content":    article.Content,
		"image_urls": article.ImageURLs,
		"updated_at": article.UpdatedAt,
		"status":     article.Status,
	})
	if res.Error != nil {
		return res.Error
	}

	// Check if the article was found and updated
	if res.RowsAffected == 0 {
		// If no rows were affected, it means the article was not found or the author ID did not match
		// That means our server may be attacked, we should log the error
		fmt.Println("Update failed: article not found or invalid author， article ID:", article.ID, "author ID:", article.AuthorID)
		return fmt.Errorf("article not found or invalid author, article ID: %d, author ID: %d", article.ID, article.AuthorID)
	}

	return nil
}

// Sync synchronizes the article between the production database and the online database
func (dao *ArticleGORMDAO) Sync(ctx context.Context, article Article) (int64, error) {
	// Create a transaction to ensure atomicity
	// This is a closure, gorm can help us control the all lifecycle of the transaction
	// So we don't need to worry about the rollback, commit and other nessesary things

	var id = article.ID
	err := dao.db.Transaction(func(tx *gorm.DB) error {
		var err error

		txDao := NewArticleDAO(tx)
		if id > 0 {
			// Update the article if it exists
			err = txDao.UpdateByID(ctx, article)
		} else {
			// Create a new article if it doesn't exist
			id, err = txDao.Insert(ctx, article)
		}

		if err != nil {
			return err
		}

		err = txDao.Upsert(ctx, PublishArticle{Article: article})
		return err
	})
	return id, err
}

// Upsert inserts or updates an article in the database
// It will generate a sql statement like this:
// INSERT INTO `publish_articles` (`id`, `title`, `content`, `author_id`, `created_at`, `updated_at`)
// VALUES (?, ?, ?, ?, ?, ?)
// ON DUPLICATE KEY UPDATE
// `title` = VALUES(`title`),
// `content` = VALUES(`content`),
// `updated_at` = VALUES(`updated_at`);
// It will attempt to insert a new article
// and if it fails with a duplicate key error, it will update the existing article.
func (dao *ArticleGORMDAO) Upsert(ctx context.Context, article PublishArticle) error {
	now := time.Now().UnixMilli()
	article.CreatedAt = now
	article.UpdatedAt = now
	// Clause is a method to specify the conflict resolution strategy
	res := dao.db.Clauses(clause.OnConflict{
		DoUpdates: clause.Assignments(map[string]interface{}{
			"title":      article.Title,
			"content":    article.Content,
			"image_urls": article.ImageURLs,
			"updated_at": article.UpdatedAt,
			"status":     article.Status,
		}),
	}).Create(&article)
	return res.Error
}

// SyncStatus synchronizes the status of an article
func (dao *ArticleGORMDAO) SyncStatus(ctx context.Context, articleID, authorID int64, status uint8) error {
	now := time.Now().UnixMilli()
	return dao.db.Transaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).Model(&Article{}).Where("id = ? AND author_id = ?", articleID, authorID).Updates(
			map[string]any{
				"status":     status,
				"updated_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			// Someone may try to attack our server
			fmt.Println("Update failed: article not found or invalid author, article ID:", articleID, "author ID:", authorID)
			return fmt.Errorf("update failed: article not found or invalid author, article ID: %d, author ID: %d", articleID, authorID)
		}
		// Update the status in the online database
		return tx.Model(&PublishArticle{}).Where("id = ?", articleID).Updates(map[string]any{
			"status":     status,
			"updated_at": now,
		}).Error
	})
}

// FindByAuthor retrieves a list of articles by author ID with pagination
func (dao *ArticleGORMDAO) FindByAuthor(ctx context.Context, authorID int64, offset, limit int) ([]Article, error) {
	var articles []Article
	res := dao.db.WithContext(ctx).Where("author_id = ?", authorID).Offset(offset).Limit(limit).Order("updated_at DESC").Find(&articles)
	if res.Error != nil {
		return nil, res.Error
	}
	return articles, nil
}

// FindById retrieves an article by its ID and author ID
func (dao *ArticleGORMDAO) FindById(ctx context.Context, id, uid int64) (Article, error) {
	var article Article
	res := dao.db.WithContext(ctx).Where("id = ? AND author_id = ?", id, uid).First(&article)
	if res.Error != nil {
		return Article{}, res.Error
	}
	return article, nil
}

// FindPublicArticleById retrieves a public article by its ID and author ID
func (dao *ArticleGORMDAO) FindPublicArticleById(ctx context.Context, id int64) (PublishArticle, error) {
	var pub PublishArticle
	err := dao.db.WithContext(ctx).Where("id = ?", id).First(&pub).Error
	return pub, err
}

// ListPublic retrieves a list of public articles within 7 days
func (dao *ArticleGORMDAO) ListPublic(ctx context.Context, startTime time.Time, offset, limit int) ([]PublishArticle, error) {
	var articles []PublishArticle
	res := dao.db.WithContext(ctx).Where("updated_at < ?", startTime.UnixMilli()).Order("updated_at DESC").Offset(offset).Limit(limit).Find(&articles)
	if res.Error != nil {
		return nil, res.Error
	}
	return articles, nil
}
