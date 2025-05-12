package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	feedevents "github.com/inannan423/leaforum/internal/events/feed"
	"github.com/inannan423/leaforum/internal/repository"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

type InteractionServiceInterface interface {
	IncrViewCount(ctx context.Context, biz string, id int64) error
	Like(ctx context.Context, biz string, bizId int64, uid int64) error
	CancelLike(ctx context.Context, biz string, bizId int64, uid int64) error
	// Collect adds a collection for a specific business and ID
	// cid is the collection ID
	Collect(ctx context.Context, biz string, bizId int64, cid, uid int64) error
	CancelCollect(ctx context.Context, biz string, bizId int64, cid, uid int64) error
	Get(ctx context.Context, biz string, bizId, uid int64) (domain.Interaction, error)
	GetByIds(ctx context.Context, biz string, ids []int64) (map[int64]domain.Interaction, error)
}

type InteractionService struct {
	repo       repository.InteractionRepositoryInterface
	feedProd   feedevents.Producer
	articleSvc ArticleServiceInterface
}

// NewInteractionService creates a new InteractionService
func NewInteractionService(
	repo repository.InteractionRepositoryInterface,
	feedProd feedevents.Producer,
	articleSvc ArticleServiceInterface,
) InteractionServiceInterface {
	return &InteractionService{
		repo:       repo,
		feedProd:   feedProd,
		articleSvc: articleSvc,
	}
}

// IncrViewCount increments the view count for a specific business and ID
func (s *InteractionService) IncrViewCount(ctx context.Context, biz string, id int64) error {
	return s.repo.IncrViewCount(ctx, biz, id)
}

// Like adds a like for a specific business and ID
func (s *InteractionService) Like(ctx context.Context, biz string, bizId, uid int64) error {
	// First check if the user already liked the item
	liked, err := s.repo.Liked(ctx, biz, bizId, uid)
	if err != nil {
		return err
	}

	// If already liked, don't do anything (idempotent)
	if liked {
		return nil
	}

	// User hasn't liked yet, so add the like
	err = s.repo.IncrLikeCount(ctx, biz, bizId, uid)
	if err != nil {
		return err
	}

	// Send feed event (only for article likes)
	if biz == "article" && s.feedProd != nil {
		// Get article author ID
		var authorID int64

		// Get article info from article service
		article, err := s.articleSvc.FindPublicArticleById(ctx, bizId, uid)
		if err != nil {
			// Log error but don't affect main flow
			fmt.Printf("failed to get article information: %v\n", err)
		} else {
			authorID = article.Author.ID
		}

		// Send feed event asynchronously to avoid blocking
		go func(aid int64) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := s.feedProd.ProduceArticleLikedEvent(ctx, uid, bizId, aid); err != nil {
				// Log error but don't affect main flow
				fmt.Printf("failed to send like feed event: %v\n", err)
			}
		}(authorID)
	}

	return nil
}

// CancelLike removes a like for a specific business and ID
func (s *InteractionService) CancelLike(ctx context.Context, biz string, bizId, uid int64) error {
	// First check if the user already liked the item
	liked, err := s.repo.Liked(ctx, biz, bizId, uid)
	if err != nil {
		return err
	}

	// If not liked, don't do anything (idempotent)
	if !liked {
		return nil
	}

	// User has liked, so remove the like
	return s.repo.DecrLikeCount(ctx, biz, bizId, uid)
}

// Collect adds a collection for a specific business and ID
func (s *InteractionService) Collect(ctx context.Context, biz string, bizId, cid, uid int64) error {
	err := s.repo.AddCollectionItem(ctx, biz, bizId, cid, uid)
	if err != nil {
		return err
	}

	// Send feed event (only for article collections)
	if biz == "article" && s.feedProd != nil {
		// Get article author ID
		var authorID int64

		// Get article info from article service
		article, err := s.articleSvc.FindPublicArticleById(ctx, bizId, uid)
		if err != nil {
			// Log error but don't affect main flow
			fmt.Printf("failed to get article information: %v\n", err)
		} else {
			authorID = article.Author.ID
		}

		// Send feed event asynchronously to avoid blocking
		go func(aid int64) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := s.feedProd.ProduceArticleCollectedEvent(ctx, uid, bizId, aid); err != nil {
				// Log error but don't affect main flow
				fmt.Printf("failed to send collection feed event: %v\n", err)
			}
		}(authorID)
	}

	return nil
}

// Get retrieves the interaction information for a specific business and ID
func (s *InteractionService) Get(ctx context.Context, biz string, bizId, uid int64) (domain.Interaction, error) {
	var (
		eg          errgroup.Group
		interaction domain.Interaction
		liked       bool
		collected   bool
		getIntErr   error // Variable to store error specifically from s.repo.Get
	)

	// Get the interaction information from the repository
	eg.Go(func() error {
		// Assign the error to getIntErr first
		interaction, getIntErr = s.repo.Get(ctx, biz, bizId)
		// Return the error for errgroup processing
		return getIntErr
	})

	// Check if the user has liked the item
	eg.Go(func() error {
		var err error
		liked, err = s.repo.Liked(ctx, biz, bizId, uid)
		return err
	})

	// Check if the user has collected the item
	eg.Go(func() error {
		var err error
		collected, err = s.repo.Collected(ctx, biz, bizId, uid)
		return err
	})

	err := eg.Wait()

	// Check if the error is specifically gorm.ErrRecordNotFound from the Get call
	if err != nil {
		// If the error from Get was RecordNotFound, treat it as non-fatal for this operation
		if errors.Is(getIntErr, gorm.ErrRecordNotFound) {
			// Check if the overall error 'err' is ONLY the RecordNotFound from Get
			// This comparison works because errgroup wraps the first error it encounters.
			// If getIntErr was the first (and only) error, err will be equal to getIntErr.
			// If another goroutine errored first, or both errored, err might not be getIntErr.
			// A safer check might be to see if err IS gorm.ErrRecordNotFound,
			// implying that *at least* the Get call failed with RecordNotFound.
			// We proceed, returning the zero interaction struct but with correct liked/collected status.

			// Let's refine: If the overall error 'err' is specifically gorm.ErrRecordNotFound,
			// we assume it came from the Get call (as Liked/Collected usually return bool, not error for not found)
			// and suppress it.
			if errors.Is(err, gorm.ErrRecordNotFound) {
				interaction.Liked = liked
				interaction.Collected = collected
				return interaction, nil // Suppress the RecordNotFound error
			}
		}
		// Otherwise, it's a different error (DB connection, error from Liked/Collected, etc.)
		return interaction, err
	}

	// No error occurred
	interaction.Liked = liked
	interaction.Collected = collected

	return interaction, nil
}

// CancelCollect removes a collection for a specific business and ID
func (s *InteractionService) CancelCollect(ctx context.Context, biz string, bizId int64, cid, uid int64) error {
	return s.repo.RemoveCollectionItem(ctx, biz, bizId, cid, uid)
}

// GetByIds retrieves interactions for multiple IDs
func (s *InteractionService) GetByIds(ctx context.Context, biz string, ids []int64) (map[int64]domain.Interaction, error) {
	return s.repo.GetByIds(ctx, biz, ids)
}
