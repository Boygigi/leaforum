package ioc

import (
	"context"
	"fmt"
	"log"

	"github.com/google/wire"
	"github.com/inannan423/leaforum/config"
	"github.com/inannan423/leaforum/pkg/elasticsearch"
	"github.com/spf13/viper"
)

// SearchInitializer interface to replace the original Factory
type SearchInitializer interface {
	// InitializeIndices initializes all indices
	InitializeIndices(ctx context.Context) error
	// Close releases resources
	Close() error
}

// DefaultSearchInitializer default implementation of search initializer
type DefaultSearchInitializer struct {
	UserSearch    *elasticsearch.UserSearchService
	ArticleSearch *elasticsearch.ArticleSearchService
}

// InitializeIndices initializes all indices
func (i *DefaultSearchInitializer) InitializeIndices(ctx context.Context) error {
	// Initialize user index
	if err := i.UserSearch.EnsureIndex(ctx); err != nil {
		log.Printf("failed to initialize user index: %v", err)
		return fmt.Errorf("failed to initialize user index: %w", err)
	}

	// Initialize article index
	if err := i.ArticleSearch.EnsureIndex(ctx); err != nil {
		log.Printf("failed to initialize article index: %v", err)
		return fmt.Errorf("failed to initialize article index: %w", err)
	}

	return nil
}

// Close closes the search initializer
func (i *DefaultSearchInitializer) Close() error {
	// Currently ES client doesn't provide explicit close method, may be added in future versions
	return nil
}

// ProvideElasticSearchConfig provides Elasticsearch configuration
func ProvideElasticSearchConfig() *config.ElasticSearchConfig {
	var cfg config.ElasticSearchConfig
	if err := viper.UnmarshalKey("elasticsearch", &cfg); err != nil {
		log.Fatalf("failed to unmarshal elasticsearch config: %v", err)
	}
	return &cfg
}

// ProvideSearchInitializer provides search initializer
func ProvideSearchInitializer(userSearch *elasticsearch.UserSearchService, articleSearch *elasticsearch.ArticleSearchService) *DefaultSearchInitializer {
	return &DefaultSearchInitializer{
		UserSearch:    userSearch,
		ArticleSearch: articleSearch,
	}
}

// InitializeElasticsearchIndices initializes Elasticsearch indices
func InitializeElasticsearchIndices(initializer SearchInitializer) {
	if err := initializer.InitializeIndices(context.Background()); err != nil {
		log.Fatalf("failed to initialize elasticsearch indices: %v", err)
	}
}

// ElasticsearchSet defines dependency set for Elasticsearch services
var ElasticsearchSet = wire.NewSet(
	ProvideElasticSearchConfig,
	elasticsearch.NewClient,
	elasticsearch.NewBaseIndexService,
	elasticsearch.NewBaseSearchService,
	elasticsearch.NewUserSearchService,
	elasticsearch.NewArticleSearchService,
)

// SearchInitializerSet defines dependency set for search initializer
var SearchInitializerSet = wire.NewSet(
	ProvideSearchInitializer,
	wire.Bind(new(SearchInitializer), new(*DefaultSearchInitializer)),
)
