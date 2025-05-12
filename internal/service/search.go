package service

import (
	"context"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/pkg/elasticsearch"
)

// SearchService defines the search service interface
type SearchService interface {
	// SearchUsers searches users
	SearchUsers(ctx context.Context, query string, page, pageSize int) ([]domain.User, int64, error)
	// SearchArticles searches articles
	SearchArticles(ctx context.Context, query string, page, pageSize int) ([]elasticsearch.ArticleSearchResult, int64, error)
	// SearchArticlesByAuthor searches articles by author
	SearchArticlesByAuthor(ctx context.Context, query string, authorID int64, page, pageSize int) ([]elasticsearch.ArticleSearchResult, int64, error)
	// IndexUser indexes a user
	IndexUser(ctx context.Context, user domain.User) error
	// IndexArticle indexes an article
	IndexArticle(ctx context.Context, article domain.Article) error
	// DeleteUserIndex deletes a user index
	DeleteUserIndex(ctx context.Context, userID int64) error
	// DeleteArticleIndex deletes an article index
	DeleteArticleIndex(ctx context.Context, articleID int64) error
}

// searchService is the implementation of the search service
type searchService struct {
	userSearchService    *elasticsearch.UserSearchService
	articleSearchService *elasticsearch.ArticleSearchService
}

// NewSearchService creates a new search service
func NewSearchService(
	userSearchService *elasticsearch.UserSearchService,
	articleSearchService *elasticsearch.ArticleSearchService,
) SearchService {
	return &searchService{
		userSearchService:    userSearchService,
		articleSearchService: articleSearchService,
	}
}

// SearchUsers searches users
func (s *searchService) SearchUsers(ctx context.Context, query string, page, pageSize int) ([]domain.User, int64, error) {
	from := (page - 1) * pageSize
	result, err := s.userSearchService.Search(ctx, query, from, pageSize)
	if err != nil {
		return nil, 0, err
	}

	return s.userSearchService.ProcessSearchResult(result)
}

// SearchArticles searches articles
func (s *searchService) SearchArticles(ctx context.Context, query string, page, pageSize int) ([]elasticsearch.ArticleSearchResult, int64, error) {
	from := (page - 1) * pageSize
	result, err := s.articleSearchService.Search(ctx, query, from, pageSize)
	if err != nil {
		return nil, 0, err
	}

	return s.articleSearchService.ProcessSearchResult(result)
}

// SearchArticlesByAuthor searches articles by author
func (s *searchService) SearchArticlesByAuthor(ctx context.Context, query string, authorID int64, page, pageSize int) ([]elasticsearch.ArticleSearchResult, int64, error) {
	from := (page - 1) * pageSize
	result, err := s.articleSearchService.SearchByAuthor(ctx, query, authorID, from, pageSize)
	if err != nil {
		return nil, 0, err
	}

	return s.articleSearchService.ProcessSearchResult(result)
}

// IndexUser indexes a user
func (s *searchService) IndexUser(ctx context.Context, user domain.User) error {
	return s.userSearchService.IndexUser(ctx, user)
}

// IndexArticle indexes an article
func (s *searchService) IndexArticle(ctx context.Context, article domain.Article) error {
	return s.articleSearchService.IndexArticle(ctx, article)
}

// DeleteUserIndex deletes a user index
func (s *searchService) DeleteUserIndex(ctx context.Context, userID int64) error {
	return s.userSearchService.DeleteUser(ctx, userID)
}

// DeleteArticleIndex deletes an article index
func (s *searchService) DeleteArticleIndex(ctx context.Context, articleID int64) error {
	return s.articleSearchService.DeleteArticle(ctx, articleID)
}
