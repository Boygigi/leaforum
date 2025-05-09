package elasticsearch

import (
	"context"
)

// Indexable 可索引的对象接口
type Indexable interface {
	// GetID 获取唯一标识符
	GetID() string
	// GetIndexName 获取索引名称
	GetIndexName() string
	// ToIndexDoc 转换为索引文档
	ToIndexDoc() map[string]interface{}
}

// Searchable 可搜索接口
type Searchable interface {
	// BuildSearchRequest 构建搜索请求
	BuildSearchRequest(query string, from, size int) map[string]interface{}
	// GetIndexName 获取索引名称
	GetIndexName() string
}

// IndexService 索引服务接口
type IndexService interface {
	// Index 索引单个文档
	Index(ctx context.Context, doc Indexable) error
	// BulkIndex 批量索引文档
	BulkIndex(ctx context.Context, docs []Indexable) error
	// Delete 删除文档
	Delete(ctx context.Context, indexName, id string) error
	// CreateIndex 创建索引
	CreateIndex(ctx context.Context, indexName string, mapping map[string]interface{}) error
	// IndexExists 检查索引是否存在
	IndexExists(ctx context.Context, indexName string) (bool, error)
}

// SearchService 搜索服务接口
type SearchService interface {
	// Search 执行搜索
	Search(ctx context.Context, searchable Searchable, query string, from, size int) (map[string]interface{}, error)
	// MultiSearch 多索引搜索
	MultiSearch(ctx context.Context, searchables []Searchable, query string, from, size int) (map[string]interface{}, error)
}

// SearchQuery 搜索查询参数
type SearchQuery struct {
	// Query 查询关键字
	Query string
	// Filters 过滤条件
	Filters map[string]interface{}
	// From 起始位置
	From int
	// Size 返回条数
	Size int
	// Sort 排序字段
	Sort []SortField
}

// SortField 排序字段
type SortField struct {
	// Field 字段名
	Field string
	// Order 排序方向 asc/desc
	Order string
}

// SearchResult 搜索结果接口
type SearchResult interface {
	// TotalHits 获取命中总数
	TotalHits() int64
	// Hits 获取命中结果
	Hits() []interface{}
}
