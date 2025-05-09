package elasticsearch

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
)

const (
	// ArticleIndexName 文章索引名称
	ArticleIndexName = "articles"
)

// ArticleDocument 文章索引文档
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

// GetID 获取唯一标识符
func (a *ArticleDocument) GetID() string {
	return a.ID
}

// GetIndexName 获取索引名称
func (a *ArticleDocument) GetIndexName() string {
	return ArticleIndexName
}

// ToIndexDoc 转换为索引文档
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

// FromDomain 从领域模型转换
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

// ArticleIndexMapping 文章索引映射
var ArticleIndexMapping = map[string]interface{}{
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

// ArticleSearchable 文章搜索实现
type ArticleSearchable struct {
	// 可以添加搜索过滤条件
	onlyPublished bool
	authorID      int64
}

// NewArticleSearchable 创建文章搜索
func NewArticleSearchable() *ArticleSearchable {
	return &ArticleSearchable{
		onlyPublished: true, // 默认只搜索已发布的文章
	}
}

// WithAuthorFilter 添加作者过滤
func (s *ArticleSearchable) WithAuthorFilter(authorID int64) *ArticleSearchable {
	s.authorID = authorID
	return s
}

// WithStatusFilter 设置是否只搜索已发布的文章
func (s *ArticleSearchable) WithStatusFilter(onlyPublished bool) *ArticleSearchable {
	s.onlyPublished = onlyPublished
	return s
}

// BuildSearchRequest 构建搜索请求
func (s *ArticleSearchable) BuildSearchRequest(query string, from, size int) map[string]interface{} {
	// 构建过滤条件
	filters := make([]map[string]interface{}, 0)

	// 只搜索已发布的文章
	if s.onlyPublished {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"status": domain.ArticleStatusPublished.ToUint8(),
			},
		})
	}

	// 按作者过滤
	if s.authorID > 0 {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"author_id": strconv.FormatInt(s.authorID, 10),
			},
		})
	}

	// 构建搜索条件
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

	// 添加过滤条件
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

// GetIndexName 获取索引名称
func (s *ArticleSearchable) GetIndexName() string {
	return ArticleIndexName
}

// ArticleSearchService 文章搜索服务
type ArticleSearchService struct {
	indexService  IndexService
	searchService SearchService
}

// NewArticleSearchService 创建文章搜索服务
func NewArticleSearchService(indexService IndexService, searchService SearchService) *ArticleSearchService {
	return &ArticleSearchService{
		indexService:  indexService,
		searchService: searchService,
	}
}

// IndexArticle 索引文章
func (s *ArticleSearchService) IndexArticle(ctx context.Context, article domain.Article) error {
	doc := &ArticleDocument{}
	doc.FromDomain(article)
	return s.indexService.Index(ctx, doc)
}

// BulkIndexArticles 批量索引文章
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

// DeleteArticle 删除文章索引
func (s *ArticleSearchService) DeleteArticle(ctx context.Context, articleID int64) error {
	return s.indexService.Delete(ctx, ArticleIndexName, strconv.FormatInt(articleID, 10))
}

// Search 搜索文章
func (s *ArticleSearchService) Search(ctx context.Context, query string, from, size int) (map[string]interface{}, error) {
	searchable := NewArticleSearchable()
	return s.searchService.Search(ctx, searchable, query, from, size)
}

// SearchByAuthor 按作者搜索文章
func (s *ArticleSearchService) SearchByAuthor(ctx context.Context, query string, authorID int64, from, size int) (map[string]interface{}, error) {
	searchable := NewArticleSearchable().WithAuthorFilter(authorID)
	return s.searchService.Search(ctx, searchable, query, from, size)
}

// SearchWithAllStatus 搜索所有状态的文章（包括草稿和私有）
func (s *ArticleSearchService) SearchWithAllStatus(ctx context.Context, query string, from, size int) (map[string]interface{}, error) {
	searchable := NewArticleSearchable().WithStatusFilter(false)
	return s.searchService.Search(ctx, searchable, query, from, size)
}

// ArticleSearchResult 文章搜索结果
type ArticleSearchResult struct {
	// ID 文章ID
	ID int64 `json:"id"`
	// Title 标题
	Title string `json:"title"`
	// Abstract 摘要
	Abstract string `json:"abstract"`
	// Author 作者
	Author domain.Author `json:"author"`
	// Status 状态
	Status domain.ArticleStatus `json:"status"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updated_at"`
	// Highlights 高亮片段
	Highlights map[string][]string `json:"highlights"`
}

// ProcessSearchResult 处理搜索结果
func (s *ArticleSearchService) ProcessSearchResult(result map[string]interface{}) ([]ArticleSearchResult, int64, error) {
	// 解析总数
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})["value"].(float64)

	// 解析结果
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

		// 解析高亮结果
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

		// 创建搜索结果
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

		// 解析时间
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

// EnsureIndex 确保索引存在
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
