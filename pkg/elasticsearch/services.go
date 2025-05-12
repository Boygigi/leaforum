package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/inannan423/leaforum/config"
)

// BaseIndexService basic index service implementation
type BaseIndexService struct {
	client      *elasticsearch.Client
	indexPrefix string
}

// NewBaseIndexService creates an index service
func NewBaseIndexService(client *elasticsearch.Client, cfg *config.ElasticSearchConfig) IndexService {
	return &BaseIndexService{
		client:      client,
		indexPrefix: cfg.IndexPrefix,
	}
}

// Index indexes a single document
func (s *BaseIndexService) Index(ctx context.Context, doc Indexable) error {
	indexName := s.getFullIndexName(doc.GetIndexName())

	// Check if the index exists, create it if it doesn't
	exists, err := s.IndexExists(ctx, indexName)
	if err != nil {
		return err
	}

	if !exists {
		// Create different mappings based on document type
		var mapping map[string]interface{}
		if doc.GetIndexName() == UserIndexName {
			mapping = UserIndexMapping
		} else if doc.GetIndexName() == ArticleIndexName {
			mapping = ArticleIndexMapping
		}
		if mapping == nil {
			return fmt.Errorf("unknown index name: %s", doc.GetIndexName())
		}
		err = s.CreateIndex(ctx, indexName, mapping)
		if err != nil {
			return err
		}
	}

	body, err := json.Marshal(doc.ToIndexDoc())
	if err != nil {
		return err
	}

	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: doc.GetID(),
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, s.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		var e map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			return err
		}
		return fmt.Errorf("error indexing document ID=%s: %s", doc.GetID(), res.Status())
	}

	return nil
}

// BulkIndex bulk indexes documents
func (s *BaseIndexService) BulkIndex(ctx context.Context, docs []Indexable) error {
	if len(docs) == 0 {
		return nil
	}

	var buf bytes.Buffer

	// Group by index
	indexGroups := make(map[string][]Indexable)
	for _, doc := range docs {
		indexName := doc.GetIndexName()
		indexGroups[indexName] = append(indexGroups[indexName], doc)
	}

	// Ensure all indexes exist
	for indexName := range indexGroups {
		fullIndexName := s.getFullIndexName(indexName)
		exists, err := s.IndexExists(ctx, fullIndexName)
		if err != nil {
			return err
		}

		if !exists {
			err = s.CreateIndex(ctx, fullIndexName, nil)
			if err != nil {
				return err
			}
		}
	}

	// Build bulk request
	for _, doc := range docs {
		meta := []byte(fmt.Sprintf(`{ "index" : { "_index" : "%s", "_id" : "%s" } }%s`,
			s.getFullIndexName(doc.GetIndexName()),
			doc.GetID(),
			"\n"))
		data, err := json.Marshal(doc.ToIndexDoc())
		if err != nil {
			return err
		}
		data = append(data, "\n"...)

		buf.Grow(len(meta) + len(data))
		buf.Write(meta)
		buf.Write(data)
	}

	res, err := s.client.Bulk(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		var raw map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
			return err
		}
		return fmt.Errorf("bulk indexing failed: %s", res.Status())
	}

	var response map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		return err
	}

	// Check for errors in items
	if errorsFlag, ok := response["errors"].(bool); ok && errorsFlag {
		var errorDetails strings.Builder
		errorDetails.WriteString("error: ")

		// Extract specific error details
		if items, ok := response["items"].([]interface{}); ok {
			for i, item := range items {
				itemMap, ok := item.(map[string]interface{})
				if !ok {
					continue
				}

				// Each operation type in bulk (index, create, update, delete)
				for opType, value := range itemMap {
					valueMap, ok := value.(map[string]interface{})
					if !ok {
						continue
					}
					// Check if this operation has an error
					if errorVal, hasError := valueMap["error"]; hasError {
						docID := valueMap["_id"]
						index := valueMap["_index"]

						// Extract detailed error information
						errorInfo, _ := json.Marshal(errorVal)

						errorDetails.WriteString(fmt.Sprintf(
							"document #%d: [%s] %s in %s operation failed: %s\n",
							i, index, docID, opType, string(errorInfo),
						))
					}
				}
			}
		}

		return fmt.Errorf("%s", errorDetails.String())
	}

	return nil
}

// Delete deletes a document
func (s *BaseIndexService) Delete(ctx context.Context, indexName, id string) error {
	fullIndexName := s.getFullIndexName(indexName)

	req := esapi.DeleteRequest{
		Index:      fullIndexName,
		DocumentID: id,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, s.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error deleting document ID=%s: %s", id, res.Status())
	}

	return nil
}

// CreateIndex creates an index
func (s *BaseIndexService) CreateIndex(ctx context.Context, indexName string, mapping map[string]interface{}) error {
	fullIndexName := s.getFullIndexName(indexName)

	var body io.Reader = nil
	if mapping != nil {
		jsonBody, err := json.Marshal(mapping)
		if err != nil {
			return err
		}
		body = bytes.NewReader(jsonBody)
	}

	req := esapi.IndicesCreateRequest{
		Index: fullIndexName,
		Body:  body,
	}

	res, err := req.Do(ctx, s.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		var e map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			return err
		}
		// Index already exists is not considered an error
		if strings.Contains(res.Status(), "resource_already_exists_exception") {
			return nil
		}
		return fmt.Errorf("error creating index [%s]: %s", fullIndexName, res.Status())
	}

	return nil
}

// IndexExists checks if an index exists
func (s *BaseIndexService) IndexExists(ctx context.Context, indexName string) (bool, error) {
	fullIndexName := s.getFullIndexName(indexName)

	req := esapi.IndicesExistsRequest{
		Index: []string{fullIndexName},
	}

	res, err := req.Do(ctx, s.client)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}

// getFullIndexName gets the full index name, adding a prefix
func (s *BaseIndexService) getFullIndexName(indexName string) string {
	if s.indexPrefix == "" {
		return indexName
	}
	return fmt.Sprintf("%s_%s", s.indexPrefix, indexName)
}

// BaseSearchService basic search service implementation
type BaseSearchService struct {
	client      *elasticsearch.Client
	indexPrefix string
}

// NewBaseSearchService creates a search service
func NewBaseSearchService(client *elasticsearch.Client, cfg *config.ElasticSearchConfig) SearchService {
	return &BaseSearchService{
		client:      client,
		indexPrefix: cfg.IndexPrefix,
	}
}

// Search executes a search
func (s *BaseSearchService) Search(ctx context.Context, searchable Searchable, query string, from, size int) (map[string]interface{}, error) {
	indexName := s.getFullIndexName(searchable.GetIndexName())

	// Build search request
	searchBody := searchable.BuildSearchRequest(query, from, size)

	body, err := json.Marshal(searchBody)
	if err != nil {
		return nil, err
	}

	res, err := s.client.Search(
		s.client.Search.WithContext(ctx),
		s.client.Search.WithIndex(indexName),
		s.client.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		var e map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("error searching index [%s]: %s", indexName, res.Status())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

// MultiSearch multi-index search
func (s *BaseSearchService) MultiSearch(ctx context.Context, searchables []Searchable, query string, from, size int) (map[string]interface{}, error) {
	if len(searchables) == 0 {
		return map[string]interface{}{
			"hits": map[string]interface{}{
				"total": map[string]interface{}{
					"value": 0,
				},
				"hits": []interface{}{},
			},
		}, nil
	}

	// Build multi-search request
	var buf bytes.Buffer

	for _, searchable := range searchables {
		indexName := s.getFullIndexName(searchable.GetIndexName())

		// Add metadata
		meta := []byte(fmt.Sprintf(`{"index": "%s"}%s`, indexName, "\n"))
		buf.Write(meta)

		// Add search request
		body := searchable.BuildSearchRequest(query, from, size)
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyBytes = append(bodyBytes, "\n"...)
		buf.Write(bodyBytes)
	}

	// Execute multi-search request
	res, err := s.client.Msearch(
		bytes.NewReader(buf.Bytes()),
		s.client.Msearch.WithContext(ctx),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		var e map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("error during multi-search: %s", res.Status())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

// getFullIndexName gets the full index name, adding a prefix
func (s *BaseSearchService) getFullIndexName(indexName string) string {
	if s.indexPrefix == "" {
		return indexName
	}
	return fmt.Sprintf("%s_%s", s.indexPrefix, indexName)
}
