package elasticsearch

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
)

const (
	// ArticleIndexName name of the article index
	ArticleIndexName = "articles"
)

// ArticleDocument document structure for article indexing
type ArticleDocument struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Abstract   string    `json:"abstract"`
	AuthorID   string    `json:"author_id"`
	AuthorName string    `json:"author_name"`
	Status     uint8     `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// GetID returns the unique identifier
func (a *ArticleDocument) GetID() string {
	return a.ID
}

// GetIndexName returns the index name
func (a *ArticleDocument) GetIndexName() string {
	return ArticleIndexName
}

// ToIndexDoc converts to an indexable document
func (a *ArticleDocument) ToIndexDoc() map[string]interface{} {
	return map[string]interface{}{
		"id":          a.ID,
		"title":       a.Title,
		"content":     a.Content,
		"abstract":    a.Abstract,
		"author_id":   a.AuthorID,
		"author_name": a.AuthorName,
		"status":      a.Status,
		"created_at":  a.CreatedAt,
		"updated_at":  a.UpdatedAt,
	}
}

// FromDomain converts from domain model
func (a *ArticleDocument) FromDomain(article domain.Article) {
	a.ID = strconv.FormatInt(article.ID, 10)
	a.Title = article.Title
	a.Content = article.Content
	a.Abstract = article.Abstract()
	a.AuthorID = strconv.FormatInt(article.Author.ID, 10)
	a.AuthorName = article.Author.Name
	a.Status = article.Status.ToUint8()
	a.CreatedAt = article.CreatedAt
	a.UpdatedAt = article.UpdatedAt
}

// ArticleIndexMapping mapping configuration for article index
var ArticleIndexMapping = map[string]interface{}{
	"settings": map[string]interface{}{
		"number_of_shards":   3,
		"number_of_replicas": 2,
	},
	"mappings": map[string]interface{}{
		"properties": map[string]interface{}{
			"id": map[string]interface{}{
				"type": "keyword",
			},
			"title": map[string]interface{}{
				"type":     "text",
				"analyzer": "standard",
				"fields": map[string]interface{}{
					"keyword": map[string]interface{}{
						"type":         "keyword",
						"ignore_above": 256,
					},
				},
			},
			"content": map[string]interface{}{
				"type":     "text",
				"analyzer": "standard",
			},
			"abstract": map[string]interface{}{
				"type":     "text",
				"analyzer": "standard",
			},
			"author_id": map[string]interface{}{
				"type": "keyword",
			},
			"author_name": map[string]interface{}{
				"type":     "text",
				"analyzer": "standard",
				"fields": map[string]interface{}{
					"keyword": map[string]interface{}{
						"type":         "keyword",
						"ignore_above": 256,
					},
				},
			},
			"status": map[string]interface{}{
				"type": "byte",
			},
			"created_at": map[string]interface{}{
				"type": "date",
			},
			"updated_at": map[string]interface{}{
				"type": "date",
			},
		},
	},
}

// ArticleSearchable implementation for article search functionality
type ArticleSearchable struct {
	// Additional search filter options
	onlyPublished bool
	authorID      int64
}

// NewArticleSearchable creates a new article search instance
func NewArticleSearchable() *ArticleSearchable {
	return &ArticleSearchable{
		onlyPublished: true, // Default to only search published articles
	}
}

// WithAuthorFilter adds author filtering
func (s *ArticleSearchable) WithAuthorFilter(authorID int64) *ArticleSearchable {
	s.authorID = authorID
	return s
}

// WithStatusFilter sets whether to only search published articles
func (s *ArticleSearchable) WithStatusFilter(onlyPublished bool) *ArticleSearchable {
	s.onlyPublished = onlyPublished
	return s
}

// BuildSearchRequest constructs the search request
func (s *ArticleSearchable) BuildSearchRequest(query string, from, size int) map[string]interface{} {
	// Build filter conditions
	filters := make([]map[string]interface{}, 0)

	// Only search published articles
	if s.onlyPublished {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"status": domain.ArticleStatusPublished.ToUint8(),
			},
		})
	}

	// Filter by author
	if s.authorID > 0 {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"author_id": strconv.FormatInt(s.authorID, 10),
			},
		})
	}

	// Build search query
	searchQuery := map[string]interface{}{
		"bool": map[string]interface{}{
			"must": map[string]interface{}{
				"multi_match": map[string]interface{}{
					"query":  query,
					"fields": []string{"title^3", "content", "abstract^2", "author_name"},
					"type":   "best_fields",
				},
			},
		},
	}

	// Add filter conditions
	if len(filters) > 0 {
		searchQuery["bool"].(map[string]interface{})["filter"] = filters
	}

	return map[string]interface{}{
		"query": searchQuery,
		"from":  from,
		"size":  size,
		"sort": []map[string]interface{}{
			{
				"_score": map[string]interface{}{
					"order": "desc",
				},
			},
			{
				"created_at": map[string]interface{}{
					"order": "desc",
				},
			},
		},
		"highlight": map[string]interface{}{
			"fields": map[string]interface{}{
				"title":    map[string]interface{}{},
				"content":  map[string]interface{}{},
				"abstract": map[string]interface{}{},
			},
			"pre_tags":            []string{"<em>"},
			"post_tags":           []string{"</em>"},
			"fragment_size":       150,
			"number_of_fragments": 3,
		},
	}
}

// GetIndexName returns the index name
func (s *ArticleSearchable) GetIndexName() string {
	return ArticleIndexName
}

// ArticleSearchService service for article search operations
type ArticleSearchService struct {
	indexService  IndexService
	searchService SearchService
}

// NewArticleSearchService creates a new article search service
func NewArticleSearchService(indexService IndexService, searchService SearchService) *ArticleSearchService {
	return &ArticleSearchService{
		indexService:  indexService,
		searchService: searchService,
	}
}

// IndexArticle indexes a single article
func (s *ArticleSearchService) IndexArticle(ctx context.Context, article domain.Article) error {
	doc := &ArticleDocument{}
	doc.FromDomain(article)
	return s.indexService.Index(ctx, doc)
}

// BulkIndexArticles indexes multiple articles in batch
func (s *ArticleSearchService) BulkIndexArticles(ctx context.Context, articles []domain.Article) error {
	if len(articles) == 0 {
		return nil
	}

	docs := make([]Indexable, 0, len(articles))
	for _, article := range articles {
		doc := &ArticleDocument{}
		doc.FromDomain(article)
		docs = append(docs, doc)
	}

	return s.indexService.BulkIndex(ctx, docs)
}

// DeleteArticle removes an article from the index
func (s *ArticleSearchService) DeleteArticle(ctx context.Context, articleID int64) error {
	return s.indexService.Delete(ctx, ArticleIndexName, strconv.FormatInt(articleID, 10))
}

// Search performs a search for articles
func (s *ArticleSearchService) Search(ctx context.Context, query string, from, size int) (map[string]interface{}, error) {
	searchable := NewArticleSearchable()
	return s.searchService.Search(ctx, searchable, query, from, size)
}

// SearchByAuthor searches for articles by a specific author
func (s *ArticleSearchService) SearchByAuthor(ctx context.Context, query string, authorID int64, from, size int) (map[string]interface{}, error) {
	searchable := NewArticleSearchable().WithAuthorFilter(authorID)
	return s.searchService.Search(ctx, searchable, query, from, size)
}

// SearchWithAllStatus searches for articles in all statuses (including drafts and private)
func (s *ArticleSearchService) SearchWithAllStatus(ctx context.Context, query string, from, size int) (map[string]interface{}, error) {
	searchable := NewArticleSearchable().WithStatusFilter(false)
	return s.searchService.Search(ctx, searchable, query, from, size)
}

// ArticleSearchResult represents a search result for articles
type ArticleSearchResult struct {
	// ID of the article
	ID int64 `json:"id"`
	// Title of the article
	Title string `json:"title"`
	// Abstract summary of the article
	Abstract string `json:"abstract"`
	// Author of the article
	Author domain.Author `json:"author"`
	// Status of the article
	Status domain.ArticleStatus `json:"status"`
	// CreatedAt creation timestamp
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt last update timestamp
	UpdatedAt time.Time `json:"updated_at"`
	// Highlights search highlighting fragments
	Highlights map[string][]string `json:"highlights"`
}

// ProcessSearchResult processes the search results into a structured format
func (s *ArticleSearchService) ProcessSearchResult(result map[string]interface{}) ([]ArticleSearchResult, int64, error) {
	// Parse total count
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})["value"].(float64)

	// Parse results
	hitsList := hits["hits"].([]interface{})
	articles := make([]ArticleSearchResult, 0, len(hitsList))

	for _, hit := range hitsList {
		hitMap := hit.(map[string]interface{})
		source := hitMap["_source"].(map[string]interface{})

		id, err := strconv.ParseInt(source["id"].(string), 10, 64)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to parse article id: %w", err)
		}

		authorID, err := strconv.ParseInt(source["author_id"].(string), 10, 64)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to parse author id: %w", err)
		}

		status := domain.ArticleStatusUnknown
		statusValue, ok := source["status"].(float64)
		if ok {
			status = domain.ArticleStatus(uint8(statusValue))
		}

		// Parse highlighting results
		highlights := make(map[string][]string)
		if highlightMap, ok := hitMap["highlight"].(map[string]interface{}); ok {
			for field, fragments := range highlightMap {
				if fragList, ok := fragments.([]interface{}); ok {
					highlightFragments := make([]string, 0, len(fragList))
					for _, frag := range fragList {
						if fragStr, ok := frag.(string); ok {
							highlightFragments = append(highlightFragments, fragStr)
						}
					}
					highlights[field] = highlightFragments
				}
			}
		}

		// Create search result
		article := ArticleSearchResult{
			ID:       id,
			Title:    source["title"].(string),
			Abstract: source["abstract"].(string),
			Author: domain.Author{
				ID:   authorID,
				Name: source["author_name"].(string),
			},
			Status:     status,
			Highlights: highlights,
		}

		// Parse timestamps
		if createdAtStr, ok := source["created_at"].(string); ok {
			if t, err := time.Parse(time.RFC3339, createdAtStr); err == nil {
				article.CreatedAt = t
			}
		}

		if updatedAtStr, ok := source["updated_at"].(string); ok {
			if t, err := time.Parse(time.RFC3339, updatedAtStr); err == nil {
				article.UpdatedAt = t
			}
		}

		articles = append(articles, article)
	}

	return articles, int64(total), nil
}

// EnsureIndex ensures the article index exists, creating it if necessary
func (s *ArticleSearchService) EnsureIndex(ctx context.Context) error {
	exists, err := s.indexService.IndexExists(ctx, ArticleIndexName)
	if err != nil {
		return err
	}

	if !exists {
		return s.indexService.CreateIndex(ctx, ArticleIndexName, ArticleIndexMapping)
	}

	return nil
}
