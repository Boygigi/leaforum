package service

import (
	"context"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	events "github.com/inannan423/leaforum/internal/events/article"
	feedevents "github.com/inannan423/leaforum/internal/events/feed"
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
	repo      repository.ArticleRepositoryInterface
	producer  events.Producer
	feedProd  feedevents.Producer // Feed 事件生产者
	searchSvc SearchService
}

// NewArticleService creates a new ArticleService
func NewArticleService(
	repo repository.ArticleRepositoryInterface,
	producer events.Producer,
	feedProd feedevents.Producer,
	searchSvc SearchService,
) ArticleServiceInterface {
	return &ArticleService{
		repo:      repo,
		producer:  producer,
		feedProd:  feedProd,
		searchSvc: searchSvc,
	}
}

// Save creates or updates an article.
func (a *ArticleService) Save(ctx context.Context, article domain.Article) (int64, error) {
	article.Status = domain.ArticleStatusDraft // Set the status to draft
	if article.ID > 0 {
		err := a.repo.Update(ctx, article)

		// Update Elasticsearch index if update successful
		if err == nil && a.searchSvc != nil {
			// Get the full article to ensure we have all fields
			fullArticle, findErr := a.repo.FindById(ctx, article.ID, article.Author.ID)
			if findErr == nil {
				_ = a.searchSvc.IndexArticle(ctx, fullArticle)
			}
		}

		return article.ID, err
	}

	id, err := a.repo.Create(ctx, article)

	// Index the new article to Elasticsearch
	if err == nil && a.searchSvc != nil && id > 0 {
		// Get the full article with ID to index
		fullArticle, findErr := a.repo.FindById(ctx, id, article.Author.ID)
		if findErr == nil {
			_ = a.searchSvc.IndexArticle(ctx, fullArticle)
		}
	}

	return id, err
}

// Publish publishes an article.
func (a *ArticleService) Publish(ctx context.Context, article domain.Article) (int64, error) {
	article.Status = domain.ArticleStatusPublished // Set the status to public
	id, err := a.repo.Sync(ctx, article)
	if err != nil {
		return 0, err
	}

	// Index the article to Elasticsearch
	if a.searchSvc != nil {
		// Get the full article to ensure we have all fields
		fullArticle, findErr := a.repo.FindById(ctx, id, article.Author.ID)
		if findErr == nil {
			_ = a.searchSvc.IndexArticle(ctx, fullArticle)
		}
	}

	// Send article published event
	if a.feedProd != nil {
		go func() {
			feedErr := a.feedProd.ProduceArticlePublishedEvent(ctx, article.Author.ID, id, article.Title)
			if feedErr != nil {
				fmt.Println("Failed to send article published feed event:", feedErr)
			}
		}()
	}

	return id, nil
}

// Withdraw withdraws an article.
func (a *ArticleService) Withdraw(ctx context.Context, article domain.Article) error {
	err := a.repo.SyncStatus(ctx, article.ID, article.Author.ID, domain.ArticleStatusPrivate)

	// Update Elasticsearch index to reflect the status change
	if err == nil && a.searchSvc != nil {
		// Get the full article to ensure we have all fields
		fullArticle, findErr := a.repo.FindById(ctx, article.ID, article.Author.ID)
		if findErr == nil {
			_ = a.searchSvc.IndexArticle(ctx, fullArticle)
		}
	}

	return err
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
