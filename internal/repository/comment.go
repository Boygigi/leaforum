package repository

import (
	"context"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/redis/go-redis/v9"
)

// CommentRepository is the interface for comment repository
type CommentRepository interface {
	// CreateComment creates a comment
	CreateComment(ctx context.Context, comment domain.Comment) (int64, error)
	// GetComment gets a comment by ID
	GetComment(ctx context.Context, id int64) (domain.Comment, error)
	// GetRootComments gets a list of root comments
	GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]domain.Comment, error)
	// GetChildrenComments gets a list of child comments
	GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]domain.Comment, error)
	// DeleteComment deletes a comment and all its child comments
	DeleteComment(ctx context.Context, id int64) error
	// GetHotComments gets hot comments (sorted by the number of child comments in descending order)
	GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]domain.Comment, error)
	// PreloadArticleComments preloads the first three comments of an article and their sub-comments
	PreloadArticleComments(ctx context.Context, articleID int64) error
}

// CachedCommentRepository is a cached implementation of the comment repository
type CachedCommentRepository struct {
	dao   dao.CommentDAO
	cache cache.CommentCache
}

// NewCachedCommentRepository creates a new cached comment repository
func NewCachedCommentRepository(dao dao.CommentDAO, redisClient redis.Cmdable) CommentRepository {
	return &CachedCommentRepository{
		dao:   dao,
		cache: cache.NewRedisCommentCache(redisClient),
	}
}

// CreateComment creates a comment
func (r *CachedCommentRepository) CreateComment(ctx context.Context, comment domain.Comment) (int64, error) {
	// Convert to DAO model
	commentDAO := dao.Comment{
		Content:   comment.Content,
		UserID:    comment.UserID,
		UserName:  comment.UserName,
		Biz:       comment.Biz,
		BizID:     comment.BizID,
		ParentID:  comment.ParentID,
		RootID:    comment.RootID,
		Status:    uint8(domain.CommentStatusNormal),
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	// Insert into database
	id, err := r.dao.Insert(ctx, commentDAO)
	if err != nil {
		return 0, err
	}

	// Update cache
	commentDAO.ID = id
	_ = r.cache.SetComment(ctx, commentDAO, time.Minute*15)

	return id, nil
}

// GetComment gets a comment by ID
func (r *CachedCommentRepository) GetComment(ctx context.Context, id int64) (domain.Comment, error) {
	// Check cache first
	commentDAO, err := r.cache.GetComment(ctx, id)
	if err == nil {
		return r.convertToModel(commentDAO), nil
	}

	// Cache miss, query database
	commentDAO, err = r.dao.GetByID(ctx, id)
	if err != nil {
		return domain.Comment{}, err
	}

	// Set cache
	_ = r.cache.SetComment(ctx, commentDAO, time.Minute*15)

	return r.convertToModel(commentDAO), nil
}

// GetRootComments gets a list of root comments
func (r *CachedCommentRepository) GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]domain.Comment, error) {
	// Query database
	commentsDAO, err := r.dao.GetRootComments(ctx, biz, bizID, minID, limit)
	if err != nil {
		return nil, err
	}

	// Convert to domain model
	comments := make([]domain.Comment, 0, len(commentsDAO))
	for _, commentDAO := range commentsDAO {
		comments = append(comments, r.convertToModel(commentDAO))

		// Update cache at the same time
		_ = r.cache.SetComment(ctx, commentDAO, time.Minute*15)
	}

	return comments, nil
}

// GetChildrenComments gets a list of child comments
func (r *CachedCommentRepository) GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]domain.Comment, error) {
	// Query database
	commentsDAO, err := r.dao.GetChildrenComments(ctx, parentID, minID, limit)
	if err != nil {
		return nil, err
	}

	// Convert to domain model
	comments := make([]domain.Comment, 0, len(commentsDAO))
	for _, commentDAO := range commentsDAO {
		comments = append(comments, r.convertToModel(commentDAO))

		// Update cache at the same time
		_ = r.cache.SetComment(ctx, commentDAO, time.Minute*5)
	}

	return comments, nil
}

// DeleteComment deletes a comment and all its child comments
func (r *CachedCommentRepository) DeleteComment(ctx context.Context, id int64) error {
	// Get the comment first to confirm existence and get related information
	comment, err := r.dao.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Delete the comment and its child comments from the database
	if err := r.dao.DeleteByID(ctx, id); err != nil {
		return err
	}

	// Delete from cache
	_ = r.cache.DelComment(ctx, id)

	// If it's an article comment, clear the hot comments cache
	if comment.Biz == "article" {
		_ = r.cache.DelHotComments(ctx, comment.Biz, comment.BizID)
	}

	return nil
}

// GetHotComments gets hot comments
func (r *CachedCommentRepository) GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]domain.Comment, error) {
	// Check cache first
	commentsDAO, err := r.cache.GetHotComments(ctx, biz, bizID)
	if err == nil && len(commentsDAO) > 0 {
		// Convert to domain model
		comments := make([]domain.Comment, 0, len(commentsDAO))
		for _, commentDAO := range commentsDAO {
			comments = append(comments, r.convertToModel(commentDAO))
		}
		return comments, nil
	}

	// Cache miss, query database
	commentsDAO, err = r.dao.GetHotComments(ctx, biz, bizID, limit)
	if err != nil {
		return nil, err
	}

	// Update cache
	_ = r.cache.SetHotComments(ctx, biz, bizID, commentsDAO, time.Hour*2)

	// Convert to domain model
	comments := make([]domain.Comment, 0, len(commentsDAO))
	for _, commentDAO := range commentsDAO {
		comments = append(comments, r.convertToModel(commentDAO))
	}

	return comments, nil
}

// PreloadArticleComments preloads the first three comments of an article and their sub-comments
func (r *CachedCommentRepository) PreloadArticleComments(ctx context.Context, articleID int64) error {
	// Get the top three hot comments for the article
	comments, err := r.dao.GetHotComments(ctx, "article", articleID, 3)
	if err != nil {
		return err
	}

	// Preload to cache
	return r.cache.PreloadComments(ctx, "article", articleID, comments)
}

// convertToModel converts a DAO model to a domain model
func (r *CachedCommentRepository) convertToModel(comment dao.Comment) domain.Comment {
	return domain.Comment{
		ID:        comment.ID,
		Content:   comment.Content,
		UserID:    comment.UserID,
		UserName:  comment.UserName,
		Biz:       comment.Biz,
		BizID:     comment.BizID,
		ParentID:  comment.ParentID,
		RootID:    comment.RootID,
		CreatedAt: time.Unix(comment.CreatedAt, 0),
		UpdatedAt: time.Unix(comment.UpdatedAt, 0),
	}
}
