package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	articleDao "github.com/inannan423/leaforum/internal/repository/dao/article"
)

// ArticleRepositoryInterface defines the methods for the article repository
type ArticleRepositoryInterface interface {
	Create(ctx context.Context, article domain.Article) (int64, error)
	Update(ctx context.Context, article domain.Article) error
	// Sync synchronizes the article between the production database and the online database
	Sync(ctx context.Context, article domain.Article) (int64, error)
	SyncStatus(ctx context.Context, articleID, authorID int64, status domain.ArticleStatus) error
	List(ctx context.Context, offset, limit int, uid int64) ([]domain.Article, error)
	FindById(ctx context.Context, id, uid int64) (domain.Article, error)
	FindPublicArticleById(ctx context.Context, id int64) (domain.Article, error)
	ListPublic(ctx context.Context, startTime time.Time, offset, limit int) ([]domain.Article, error)
}

// CachedArticleRepository is a cached implementation of the article repository
type CachedArticleRepository struct {
	dao      articleDao.ArticleDaoInterface
	cache    cache.ArticleCacheInterface
	userRepo UserRepositoryInterface
}

// NewCachedArticleRepository creates a new CachedArticleRepository
func NewCachedArticleRepository(dao articleDao.ArticleDaoInterface, cache cache.ArticleCacheInterface, repo UserRepositoryInterface) ArticleRepositoryInterface {
	return &CachedArticleRepository{dao: dao, cache: cache, userRepo: repo}
}

// Create creates a new article in the repository
func (c *CachedArticleRepository) Create(ctx context.Context, a domain.Article) (int64, error) {
	// Convert image URLs to JSON string
	imageURLsJSON, err := json.Marshal(a.ImageURLs)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal image URLs: %w", err)
	}

	// Delete the first page cache when creating a new article
	defer func() {
		err := c.cache.DelFirstPage(ctx, a.Author.ID)
		if err != nil {
			fmt.Println("Failed to delete first page cache:", err)
		}
	}()

	return c.dao.Insert(ctx, articleDao.Article{
		Title:     a.Title,
		Content:   a.Content,
		ImageURLs: string(imageURLsJSON),
		AuthorID:  a.Author.ID,
		Status:    a.Status.ToUint8(),
	})
}

// Update updates an existing article in the repository
func (c *CachedArticleRepository) Update(ctx context.Context, a domain.Article) error {
	// Convert image URLs to JSON string
	imageURLsJSON, err := json.Marshal(a.ImageURLs)
	if err != nil {
		return fmt.Errorf("failed to marshal image URLs: %w", err)
	}

	// Delete the first page cache when updating an article
	defer func() {
		err := c.cache.DelFirstPage(ctx, a.Author.ID)
		if err != nil {
			fmt.Println("Failed to delete first page cache:", err)
		}
	}()

	return c.dao.UpdateByID(ctx, articleDao.Article{
		ID:        a.ID,
		Title:     a.Title,
		Content:   a.Content,
		ImageURLs: string(imageURLsJSON),
		Status:    a.Status.ToUint8(),
		AuthorID:  a.Author.ID,
	})
}

// Sync synchronizes the article between the production database and the online database
func (c *CachedArticleRepository) Sync(ctx context.Context, a domain.Article) (int64, error) {
	id, err := c.dao.Sync(ctx, c.toEntity(a))

	if err == nil {
		err := c.cache.DelFirstPage(ctx, a.Author.ID)
		if err != nil {
			fmt.Println("Failed to delete first page cache:", err)
		}
		err = c.cache.SetPub(ctx, a)
		if err != nil {
			fmt.Println("Failed to set public article cache:", err)
		}
	}

	return id, err
}

// toEntity converts a domain.Article to an articleDao.Article
func (c *CachedArticleRepository) toEntity(a domain.Article) articleDao.Article {
	imageURLsJSON, err := json.Marshal(a.ImageURLs)
	if err != nil {
		// In case of error, default to empty array
		imageURLsJSON = []byte("[]")
	}

	return articleDao.Article{
		ID:        a.ID,
		Title:     a.Title,
		Content:   a.Content,
		ImageURLs: string(imageURLsJSON),
		AuthorID:  a.Author.ID,
		Status:    a.Status.ToUint8(),
	}
}

// SyncStatus synchronizes the status of an article
func (c *CachedArticleRepository) SyncStatus(ctx context.Context, articleID, authorID int64, status domain.ArticleStatus) error {
	return c.dao.SyncStatus(ctx, articleID, authorID, status.ToUint8())
}

// List retrieves a list of articles with pagination
func (c *CachedArticleRepository) List(ctx context.Context, offset, limit int, uid int64) ([]domain.Article, error) {

	// Check if the first page is cached
	if offset == 0 && limit <= 100 {
		articles, err := c.cache.GetFirstPage(ctx, uid)
		if err != nil {
			return nil, err
		}
		if len(articles) > 0 {
			go func() {
				// pre-cache the first article
				c.preCache(ctx, articles)
			}()
			return articles[:limit], nil
		}
	}

	res, err := c.dao.FindByAuthor(ctx, uid, offset, limit)
	if err != nil {
		return nil, err
	}
	articles := c.toDomainList(res)

	// If there is high concurrency here, we need to delete first and then set to avoid data inconsistency.
	go func() {
		err := c.cache.SetFirstPage(ctx, uid, articles)
		if err != nil {
			fmt.Println("Failed to set first page cache:", err)
		}
		c.preCache(ctx, articles)
	}()

	return articles, nil
}

// preCache pre-caches the first article to the cache
// After the user opens the list, they may enter the first article within a minute, so we can preload it here to improve performance.
func (c *CachedArticleRepository) preCache(ctx context.Context, articles []domain.Article) {
	// If the article content is too large, we don't need to cache it
	if len(articles) > 0 && len(articles[0].Content) < 1024*1024 {
		err := c.cache.Set(ctx, articles[0], articles[0].Author.ID)
		if err != nil {
			fmt.Println("Failed to set article cache:", err)
		}
	}
}

// toDomainList converts a slice of articleDao.Article to a slice of domain.Article
func (c *CachedArticleRepository) toDomainList(articles []articleDao.Article) []domain.Article {
	var result []domain.Article
	for _, a := range articles {
		article := domain.Article{
			ID:        a.ID,
			Title:     a.Title,
			Content:   a.Content,
			Author:    domain.Author{ID: a.AuthorID},
			Status:    domain.ArticleStatus(a.Status),
			CreatedAt: time.UnixMilli(a.CreatedAt),
			UpdatedAt: time.UnixMilli(a.UpdatedAt),
		}

		// Parse image URLs JSON
		if a.ImageURLs != "" {
			var imageURLs []string
			if err := json.Unmarshal([]byte(a.ImageURLs), &imageURLs); err == nil {
				article.ImageURLs = imageURLs
			}
		}

		result = append(result, article)
	}
	return result
}

func (c *CachedArticleRepository) toDomain(a articleDao.Article) domain.Article {
	article := domain.Article{
		ID:        a.ID,
		Title:     a.Title,
		Content:   a.Content,
		Author:    domain.Author{ID: a.AuthorID},
		Status:    domain.ArticleStatus(a.Status),
		CreatedAt: time.UnixMilli(a.CreatedAt),
		UpdatedAt: time.UnixMilli(a.UpdatedAt),
	}

	// Parse image URLs JSON
	if a.ImageURLs != "" {
		var imageURLs []string
		if err := json.Unmarshal([]byte(a.ImageURLs), &imageURLs); err == nil {
			article.ImageURLs = imageURLs
		}
	}

	return article
}

// FindById retrieves an article by its ID
func (c *CachedArticleRepository) FindById(ctx context.Context, id, uid int64) (domain.Article, error) {
	article, err := c.dao.FindById(ctx, id, uid)
	if err != nil {
		return domain.Article{}, err
	}
	return c.toDomain(article), nil
}

// FindPublicArticleById retrieves a public article by its ID
func (c *CachedArticleRepository) FindPublicArticleById(ctx context.Context, id int64) (domain.Article, error) {

	cachedArticle, err := c.cache.GetPub(ctx, id)
	if err == nil && cachedArticle.ID > 0 {
		fmt.Println("Cache hit for public article:", cachedArticle.ID)
		return cachedArticle, nil
	}

	article, err := c.dao.FindPublicArticleById(ctx, id)
	if err != nil {
		return domain.Article{}, err
	}
	usr, err := c.userRepo.GetByID(ctx, article.AuthorID)
	if err != nil {
		return domain.Article{}, err
	}
	res := domain.Article{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Status:    domain.ArticleStatus(article.Status),
		Author:    domain.Author{ID: article.AuthorID, Name: usr.Name},
		CreatedAt: time.UnixMilli(article.CreatedAt),
		UpdatedAt: time.UnixMilli(article.UpdatedAt),
	}

	go func() {
		cacheErr := c.cache.SetPub(ctx, res)
		if cacheErr != nil {
			fmt.Println("Failed to cache public article:", cacheErr)
		}
	}()

	return res, nil
}

// ListPublic retrieves a list of public articles within 7 days
func (c *CachedArticleRepository) ListPublic(ctx context.Context, startTime time.Time, offset, limit int) ([]domain.Article, error) {
	res, err := c.dao.ListPublic(ctx, startTime, offset, limit)
	if err != nil {
		return nil, err
	}

	// turn the result to domain.Article
	articles := make([]domain.Article, len(res))
	for i, article := range res {
		articles[i] = domain.Article{
			ID:        article.ID,
			Title:     article.Title,
			Content:   article.Content,
			Status:    domain.ArticleStatus(article.Status),
			CreatedAt: time.UnixMilli(article.CreatedAt),
			UpdatedAt: time.UnixMilli(article.UpdatedAt),
		}
	}

	return articles, nil
}
