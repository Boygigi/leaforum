package service

import (
	"context"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	feedevents "github.com/inannan423/leaforum/internal/events/feed"
	"github.com/inannan423/leaforum/internal/repository"
)

type FollowService interface {
	// Follow follows a user
	Follow(ctx context.Context, follower, followee int64) error
	// CancelFollow cancels following a user
	CancelFollow(ctx context.Context, follower, followee int64) error
	// GetFollowInfo gets follow information
	GetFollowInfo(ctx context.Context, follower, followee int64) (bool, error)
	// GetFolloweeList gets the list of users being followed
	GetFolloweeList(ctx context.Context, follower, offset, limit int64) ([]domain.FollowRelation, error)
	// GetFollowerList gets the list of followers
	GetFollowerList(ctx context.Context, followee, offset, limit int64) ([]domain.FollowRelation, error)
	// GetFollowStatistics gets follow statistics
	GetFollowStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error)
}

type followService struct {
	repo     repository.FollowRepository
	feedProd feedevents.Producer // feed event producer
}

func NewFollowService(
	repo repository.FollowRepository,
	feedProd feedevents.Producer,
) FollowService {
	return &followService{
		repo:     repo,
		feedProd: feedProd,
	}
}

func (s *followService) Follow(ctx context.Context, follower, followee int64) error {
	err := s.repo.Follow(ctx, follower, followee)
	if err != nil {
		return err
	}

	// Send feed event
	if s.feedProd != nil {
		go func() {
			// Create new context to avoid premature cancellation from parent context
			ctxTimeout, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			if err := s.feedProd.ProduceUserFollowedEvent(ctxTimeout, follower, followee); err != nil {
				fmt.Println("failed to send user followed feed event:", err)
			}
		}()
	}

	return nil
}

func (s *followService) CancelFollow(ctx context.Context, follower, followee int64) error {
	return s.repo.CancelFollow(ctx, follower, followee)
}

func (s *followService) GetFollowInfo(ctx context.Context, follower, followee int64) (bool, error) {
	return s.repo.IsFollowing(ctx, follower, followee)
}

func (s *followService) GetFolloweeList(ctx context.Context, follower, offset, limit int64) ([]domain.FollowRelation, error) {
	return s.repo.GetFolloweeList(ctx, follower, offset, limit)
}

func (s *followService) GetFollowerList(ctx context.Context, followee, offset, limit int64) ([]domain.FollowRelation, error) {
	return s.repo.GetFollowerList(ctx, followee, offset, limit)
}

func (s *followService) GetFollowStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error) {
	return s.repo.GetStatistics(ctx, uid)
}
