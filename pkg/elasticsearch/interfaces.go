package elasticsearch

import (
	"context"
)

// Indexable interface for objects that can be indexed
type Indexable interface {
	// GetID returns the unique identifier
	GetID() string
	// GetIndexName returns the index name
	GetIndexName() string
	// ToIndexDoc converts to an indexable document
	ToIndexDoc() map[string]interface{}
}

// Searchable interface for objects that can be searched
type Searchable interface {
	// BuildSearchRequest constructs a search request
	BuildSearchRequest(query string, from, size int) map[string]interface{}
	// GetIndexName returns the index name
	GetIndexName() string
}

// IndexService interface for indexing operations
type IndexService interface {
	// Index indexes a single document
	Index(ctx context.Context, doc Indexable) error
	// BulkIndex indexes multiple documents in batch
	BulkIndex(ctx context.Context, docs []Indexable) error
	// Delete removes a document from the index
	Delete(ctx context.Context, indexName, id string) error
	// CreateIndex creates a new index with the specified mapping
	CreateIndex(ctx context.Context, indexName string, mapping map[string]interface{}) error
	// IndexExists checks if an index exists
	IndexExists(ctx context.Context, indexName string) (bool, error)
}

// SearchService interface for search operations
type SearchService interface {
	// Search performs a search query
	Search(ctx context.Context, searchable Searchable, query string, from, size int) (map[string]interface{}, error)
	// MultiSearch performs searches across multiple indices
	MultiSearch(ctx context.Context, searchables []Searchable, query string, from, size int) (map[string]interface{}, error)
}

// SearchQuery parameters for search operations
type SearchQuery struct {
	// Query keyword for searching
	Query string
	// Filters additional filtering conditions
	Filters map[string]interface{}
	// From starting position for pagination
	From int
	// Size number of results to return
	Size int
	// Sort fields for ordering results
	Sort []SortField
}

// SortField defines a field to sort by
type SortField struct {
	// Field name to sort on
	Field string
	// Order direction: asc/desc
	Order string
}

// SearchResult interface for search results
type SearchResult interface {
	// TotalHits returns the total number of matching documents
	TotalHits() int64
	// Hits returns the matched documents
	Hits() []interface{}
}
