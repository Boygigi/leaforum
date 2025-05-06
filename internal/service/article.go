package service

import (
	"context"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	events "github.com/inannan423/leaforum/internal/events/article"
	"github.com/inannan423/leaforum/internal/repository"
)

type ArticleServiceInterface interface {
	// Save creates or updates an article.
	// It returns the article ID and an error if any.
	Save(ctx context.Context, article domain.Article) (int64, error)
	Publish(ctx context.Context, article domain.Article) (int64, error)
	Withdraw(ctx context.Context, article domain.Article) error
	List(ctx context.Context, offset, limit int, uid int64) ([]domain.Article, error)
	// ListPublic returns a list of public articles within 7 days.
	ListPublic(ctx context.Context, startTime time.Time, offset, limit int) ([]domain.Article, error)
	FindById(ctx context.Context, id, uid int64) (domain.Article, error)
	FindPublicArticleById(ctx context.Context, id int64, uid int64) (domain.Article, error)
}

// ArticleService implements the ArticleServiceInterface
type ArticleService struct {
	repo     repository.ArticleRepositoryInterface
	producer events.Producer
}

// NewArticleService creates a new ArticleService
func NewArticleService(repo repository.ArticleRepositoryInterface, producer events.Producer) ArticleServiceInterface {
	return &ArticleService{
		repo:     repo,
		producer: producer,
	}
}

// Save creates or updates an article.
func (a *ArticleService) Save(ctx context.Context, article domain.Article) (int64, error) {
	article.Status = domain.ArticleStatusDraft // Set the status to draft
	if article.ID > 0 {
		err := a.repo.Update(ctx, article)
		return article.ID, err
	}
	return a.repo.Create(ctx, article)
}

// Publish publishes an article.
func (a *ArticleService) Publish(ctx context.Context, article domain.Article) (int64, error) {
	article.Status = domain.ArticleStatusPublished // Set the status to public
	return a.repo.Sync(ctx, article)
}

// Withdraw withdraws an article.
func (a *ArticleService) Withdraw(ctx context.Context, article domain.Article) error {
	return a.repo.SyncStatus(ctx, article.ID, article.Author.ID, domain.ArticleStatusPrivate)
}

// List retrieves a list of articles with pagination.
func (a *ArticleService) List(ctx context.Context, offset, limit int, uid int64) ([]domain.Article, error) {
	return a.repo.List(ctx, offset, limit, uid)
}

// FindById retrieves an article by its ID.
func (a *ArticleService) FindById(ctx context.Context, id, uid int64) (domain.Article, error) {
	return a.repo.FindById(ctx, id, uid)
}

// FindPublicArticleById retrieves a public article by its ID.
func (a *ArticleService) FindPublicArticleById(ctx context.Context, id int64, uid int64) (domain.Article, error) {
	article, err := a.repo.FindPublicArticleById(ctx, id)
	// If the article is found, send a view event
	if err == nil {
		go func() {
			er := a.producer.ProducerViewEvent(ctx, events.ViewEvent{
				UserID:    uid,
				ArticleID: id,
			})
			if er != nil {
				fmt.Println("Failed to send view event:", er)
			}
		}()
	}
	return article, err
}

// ListPublic retrieves a list of public articles within 7 days.
func (a *ArticleService) ListPublic(ctx context.Context, startTime time.Time, offset, limit int) ([]domain.Article, error) {
	return a.repo.ListPublic(ctx, startTime, offset, limit)
}
