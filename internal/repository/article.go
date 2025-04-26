package repository

import (
	"context"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/dao"
)

// ArticleRepositoryInterface defines the methods for the article repository
type ArticleRepositoryInterface interface {
	Create(ctx context.Context, article domain.Article) (int64, error)
}

// CachedArticleRepository is a cached implementation of the article repository
type CachedArticleRepository struct {
	dao dao.ArticleDaoInterface
}

// NewCachedArticleRepository creates a new CachedArticleRepository
func NewCachedArticleRepository(dao dao.ArticleDaoInterface) ArticleRepositoryInterface {
	return &CachedArticleRepository{dao: dao}
}

// Create creates a new article in the repository
func (c *CachedArticleRepository) Create(ctx context.Context, article domain.Article) (int64, error) {
	return c.dao.Insert(ctx, dao.Article{
		Title:    article.Title,
		Content:  article.Content,
		AuthorID: article.Author.ID,
	})
}
