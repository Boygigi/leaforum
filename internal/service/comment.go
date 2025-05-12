package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	feedevents "github.com/inannan423/leaforum/internal/events/feed"
	"github.com/inannan423/leaforum/internal/repository"
)

var (
	ErrInvalidComment  = errors.New("invalid comment")
	ErrCommentNotFound = errors.New("comment not found")
)

// CommentService comment service interface
type CommentService interface {
	// CreateComment creates a new comment
	CreateComment(ctx context.Context, comment domain.Comment) (int64, error)
	// GetComment retrieves a comment by ID
	GetComment(ctx context.Context, id int64) (domain.Comment, error)
	// GetComments gets a list of comments including child comments
	GetComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]domain.Comment, error)
	// GetChildrenComments gets a list of child comments
	GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]domain.Comment, error)
	// DeleteComment deletes a comment
	DeleteComment(ctx context.Context, id int64, userID int64) error
	// GetHotComments gets popular comments
	GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]domain.Comment, error)
}

// commentService implementation of comment service
type commentService struct {
	repo       repository.CommentRepository
	feedProd   feedevents.Producer
	articleSvc ArticleServiceInterface // Article service dependency
}

// NewCommentService creates a new comment service
func NewCommentService(
	repo repository.CommentRepository,
	feedProd feedevents.Producer,
	articleSvc ArticleServiceInterface,
) CommentService {
	return &commentService{
		repo:       repo,
		feedProd:   feedProd,
		articleSvc: articleSvc,
	}
}

// CreateComment creates a new comment
func (s *commentService) CreateComment(ctx context.Context, comment domain.Comment) (int64, error) {
	// Parameter validation
	if comment.Content == "" {
		return 0, ErrInvalidComment
	}

	if comment.Biz == "" || comment.BizID <= 0 {
		return 0, ErrInvalidComment
	}

	// If it's a child comment, validate the parent comment exists
	if comment.ParentID > 0 {
		parent, err := s.repo.GetComment(ctx, comment.ParentID)
		if err != nil {
			return 0, ErrCommentNotFound
		}

		// If the parent is already a child comment, use its root as the root
		if parent.RootID > 0 {
			comment.RootID = parent.RootID
		} else {
			// Otherwise the parent is the root comment
			comment.RootID = parent.ID
		}
	}

	// Create the comment
	commentID, err := s.repo.CreateComment(ctx, comment)
	if err != nil {
		return 0, err
	}

	// Send feed event (only for article comments)
	if comment.Biz == "article" && s.feedProd != nil {
		// Get article author ID
		var authorID int64

		// Get article information from article service
		article, err := s.articleSvc.FindPublicArticleById(ctx, comment.BizID, comment.UserID)
		if err != nil {
			// Log error but don't interrupt the main flow
			fmt.Printf("Failed to get article information: %v\n", err)
		} else {
			authorID = article.Author.ID
		}

		// Asynchronously send feed event to avoid blocking
		go func(aid int64) {
			ctxTimeout, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			// Truncate comment content if too long
			commentContent := comment.Content
			if len(commentContent) > 50 {
				commentContent = commentContent[:50] + "..."
			}

			if err := s.feedProd.ProduceArticleCommentedEvent(ctxTimeout, comment.UserID, comment.BizID, aid, commentID, commentContent); err != nil {
				// Log error but don't interrupt the main flow
				fmt.Printf("Failed to send comment feed event: %v\n", err)
			}
		}(authorID)
	}

	return commentID, nil
}

// GetComment retrieves a comment by ID
func (s *commentService) GetComment(ctx context.Context, id int64) (domain.Comment, error) {
	return s.repo.GetComment(ctx, id)
}

// GetComments gets a list of comments including child comments (paginated)
func (s *commentService) GetComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]domain.Comment, error) {
	// Default limit of 20 comments
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	// Get root comments
	comments, err := s.repo.GetRootComments(ctx, biz, bizID, minID, limit)
	if err != nil {
		return nil, err
	}

	// Load top 3 child comments for each root comment
	for i := range comments {
		children, err := s.repo.GetChildrenComments(ctx, comments[i].ID, 0, 3)
		if err != nil {
			continue
		}
		// Convert to pointer type
		ptrChildren := make([]*domain.Comment, 0, len(children))
		for j := range children {
			ptrChildren = append(ptrChildren, &children[j])
		}
		comments[i].Children = ptrChildren
	}

	return comments, nil
}

// GetChildrenComments gets a list of child comments (paginated)
func (s *commentService) GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]domain.Comment, error) {
	// Default limit of 20 comments
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.repo.GetChildrenComments(ctx, parentID, minID, limit)
}

// DeleteComment deletes a comment
func (s *commentService) DeleteComment(ctx context.Context, id int64, userID int64) error {
	// Check if comment exists and belongs to the current user
	comment, err := s.repo.GetComment(ctx, id)
	if err != nil {
		return ErrCommentNotFound
	}

	// Validate comment ownership
	if comment.UserID != userID {
		return errors.New("invalid user")
	}

	// Delete the comment and its child comments
	return s.repo.DeleteComment(ctx, id)
}

// GetHotComments gets popular comments
func (s *commentService) GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]domain.Comment, error) {
	// Default to 3 hot comments
	if limit <= 0 || limit > 10 {
		limit = 3
	}

	comments, err := s.repo.GetHotComments(ctx, biz, bizID, limit)
	if err != nil {
		return nil, err
	}

	// Load top 3 child comments for each hot comment
	for i := range comments {
		children, err := s.repo.GetChildrenComments(ctx, comments[i].ID, 0, 3)
		if err != nil {
			continue
		}
		// Convert to pointer type
		ptrChildren := make([]*domain.Comment, 0, len(children))
		for j := range children {
			ptrChildren = append(ptrChildren, &children[j])
		}
		comments[i].Children = ptrChildren
	}

	return comments, nil
}
