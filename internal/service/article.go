package service

import (
	"context"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository"
)

type ArticleServiceInterface interface {
	// Save creates or updates an article.
	// It returns the article ID and an error if any.
	Save(ctx context.Context, article domain.Article) (int64, error)
}

// ArticleService implements the ArticleServiceInterface
type ArticleService struct {
	repo repository.ArticleRepositoryInterface
}

// NewArticleService creates a new ArticleService
func NewArticleService(repo repository.ArticleRepositoryInterface) ArticleServiceInterface {
	return &ArticleService{
		repo: repo,
	}
}

// Save creates or updates an article.
func (a *ArticleService) Save(ctx context.Context, article domain.Article) (int64, error) {
	return a.repo.Create(ctx, article)
}
