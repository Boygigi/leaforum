package elasticsearch

import (
	"context"
	"fmt"
	"strconv"

	"github.com/inannan423/leaforum/internal/domain"
)

const (
	// UserIndexName 用户索引名称
	UserIndexName = "users"
)

// UserDocument 用户索引文档
type UserDocument struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	CreateAt int64  `json:"create_at"`
	UpdateAt int64  `json:"update_at"`
}

// GetID 获取唯一标识符
func (u *UserDocument) GetID() string {
	return u.ID
}

// GetIndexName 获取索引名称
func (u *UserDocument) GetIndexName() string {
	return UserIndexName
}

// ToIndexDoc 转换为索引文档
func (u *UserDocument) ToIndexDoc() map[string]interface{} {
	return map[string]interface{}{
		"id":        u.ID,
		"name":      u.Name,
		"email":     u.Email,
		"phone":     u.Phone,
		"create_at": u.CreateAt,
		"update_at": u.UpdateAt,
	}
}

// FromDomain 从领域模型转换
func (u *UserDocument) FromDomain(user domain.User) {
	u.ID = strconv.FormatInt(user.ID, 10)
	u.Name = user.Name
	u.Email = user.Email
	u.Phone = user.Phone
	u.CreateAt = user.CreateAt
	u.UpdateAt = user.UpdateAt
}

// UserIndexMapping 用户索引映射
var UserIndexMapping = map[string]interface{}{
	"mappings": map[string]interface{}{
		"properties": map[string]interface{}{
			"id": map[string]interface{}{
				"type": "keyword",
			},
			"name": map[string]interface{}{
				"type":     "text",
				"analyzer": "standard",
				"fields": map[string]interface{}{
					"keyword": map[string]interface{}{
						"type":         "keyword",
						"ignore_above": 256,
					},
				},
			},
			"email": map[string]interface{}{
				"type": "keyword",
			},
			"phone": map[string]interface{}{
				"type": "keyword",
			},
			"create_at": map[string]interface{}{
				"type":   "date",
				"format": "epoch_second",
			},
			"update_at": map[string]interface{}{
				"type":   "date",
				"format": "epoch_second",
			},
		},
	},
}

// UserSearchable 用户搜索实现
type UserSearchable struct{}

// NewUserSearchable 创建用户搜索
func NewUserSearchable() *UserSearchable {
	return &UserSearchable{}
}

// BuildSearchRequest 构建搜索请求
func (s *UserSearchable) BuildSearchRequest(query string, from, size int) map[string]interface{} {
	// 主要搜索姓名、邮箱、手机号
	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{
						"match": map[string]interface{}{
							"name": query,
						},
					},
					{
						"term": map[string]interface{}{
							"email": query,
						},
					},
					{
						"term": map[string]interface{}{
							"phone": query,
						},
					},
				},
			},
		},
		"from": from,
		"size": size,
		"sort": []map[string]interface{}{
			{
				"_score": map[string]interface{}{
					"order": "desc",
				},
			},
			{
				"create_at": map[string]interface{}{
					"order": "desc",
				},
			},
		},
	}
}

// GetIndexName 获取索引名称
func (s *UserSearchable) GetIndexName() string {
	return UserIndexName
}

// UserSearchService 用户搜索服务
type UserSearchService struct {
	indexService  IndexService
	searchService SearchService
}

// NewUserSearchService 创建用户搜索服务
func NewUserSearchService(indexService IndexService, searchService SearchService) *UserSearchService {
	return &UserSearchService{
		indexService:  indexService,
		searchService: searchService,
	}
}

// IndexUser 索引用户
func (s *UserSearchService) IndexUser(ctx context.Context, user domain.User) error {
	doc := &UserDocument{}
	doc.FromDomain(user)
	return s.indexService.Index(ctx, doc)
}

// BulkIndexUsers 批量索引用户
func (s *UserSearchService) BulkIndexUsers(ctx context.Context, users []domain.User) error {
	if len(users) == 0 {
		return nil
	}

	docs := make([]Indexable, 0, len(users))
	for _, user := range users {
		doc := &UserDocument{}
		doc.FromDomain(user)
		docs = append(docs, doc)
	}

	return s.indexService.BulkIndex(ctx, docs)
}

// DeleteUser 删除用户索引
func (s *UserSearchService) DeleteUser(ctx context.Context, userID int64) error {
	return s.indexService.Delete(ctx, UserIndexName, strconv.FormatInt(userID, 10))
}

// Search 搜索用户
func (s *UserSearchService) Search(ctx context.Context, query string, from, size int) (map[string]interface{}, error) {
	searchable := NewUserSearchable()
	return s.searchService.Search(ctx, searchable, query, from, size)
}

// ProcessSearchResult 处理搜索结果
func (s *UserSearchService) ProcessSearchResult(result map[string]interface{}) ([]domain.User, int64, error) {
	// 解析总数
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})["value"].(float64)

	// 解析结果
	hitsList := hits["hits"].([]interface{})
	users := make([]domain.User, 0, len(hitsList))

	for _, hit := range hitsList {
		hitMap := hit.(map[string]interface{})
		source := hitMap["_source"].(map[string]interface{})

		id, err := strconv.ParseInt(source["id"].(string), 10, 64)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to parse user id: %w", err)
		}

		createAt, ok := source["create_at"].(float64)
		if !ok {
			createAt = 0
		}

		updateAt, ok := source["update_at"].(float64)
		if !ok {
			updateAt = 0
		}

		user := domain.User{
			ID:       id,
			Name:     source["name"].(string),
			Email:    source["email"].(string),
			Phone:    source["phone"].(string),
			CreateAt: int64(createAt),
			UpdateAt: int64(updateAt),
		}

		users = append(users, user)
	}

	return users, int64(total), nil
}

// EnsureIndex 确保索引存在
func (s *UserSearchService) EnsureIndex(ctx context.Context) error {
	exists, err := s.indexService.IndexExists(ctx, UserIndexName)
	if err != nil {
		return err
	}

	if !exists {
		return s.indexService.CreateIndex(ctx, UserIndexName, UserIndexMapping)
	}

	return nil
}
