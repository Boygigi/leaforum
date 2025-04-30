package repository

import (
	"context"

	"github.com/inannan423/leaforum/internal/domain"
	articleDao "github.com/inannan423/leaforum/internal/repository/dao/article"
)

// ArticleRepositoryInterface defines the methods for the article repository
type ArticleRepositoryInterface interface {
	Create(ctx context.Context, article domain.Article) (int64, error)
	Update(ctx context.Context, article domain.Article) error
	// Sync synchronizes the article between the production database and the online database
	Sync(ctx context.Context, article domain.Article) (int64, error)
	SyncStatus(ctx context.Context, articleID, authorID int64, status domain.ArticleStatus) error
}

// CachedArticleRepository is a cached implementation of the article repository
type CachedArticleRepository struct {
	dao articleDao.ArticleDaoInterface
}

// NewCachedArticleRepository creates a new CachedArticleRepository
func NewCachedArticleRepository(dao articleDao.ArticleDaoInterface) ArticleRepositoryInterface {
	return &CachedArticleRepository{dao: dao}
}

// Create creates a new article in the repository
func (c *CachedArticleRepository) Create(ctx context.Context, a domain.Article) (int64, error) {
	return c.dao.Insert(ctx, articleDao.Article{
		Title:    a.Title,
		Content:  a.Content,
		AuthorID: a.Author.ID,
		Status:   a.Status.ToUint8(),
	})
}

// Update updates an existing article in the repository
func (c *CachedArticleRepository) Update(ctx context.Context, a domain.Article) error {
	return c.dao.UpdateByID(ctx, articleDao.Article{
		ID:      a.ID,
		Title:   a.Title,
		Content: a.Content,
		Status:  a.Status.ToUint8(),
	})
}

// Sync synchronizes the article between the production database and the online database
func (c *CachedArticleRepository) Sync(ctx context.Context, a domain.Article) (int64, error) {
	return c.dao.Sync(ctx, c.toEntity(a))
}

// toEntity converts a domain.Article to an articleDao.Article
func (c *CachedArticleRepository) toEntity(a domain.Article) articleDao.Article {
	return articleDao.Article{
		ID:       a.ID,
		Title:    a.Title,
		Content:  a.Content,
		AuthorID: a.Author.ID,
		Status:   a.Status.ToUint8(),
	}
}

// SyncStatus synchronizes the status of an article
func (c *CachedArticleRepository) SyncStatus(ctx context.Context, articleID, authorID int64, status domain.ArticleStatus) error {
	return c.dao.SyncStatus(ctx, articleID, authorID, status.ToUint8())
}
