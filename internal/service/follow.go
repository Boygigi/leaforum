package service

import (
	"context"
	"fmt"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/events/feed"
	"github.com/inannan423/leaforum/internal/repository"
)

type FollowService interface {
	// Follow 关注用户
	Follow(ctx context.Context, follower, followee int64) error
	// CancelFollow 取消关注
	CancelFollow(ctx context.Context, follower, followee int64) error
	// GetFollowInfo 获取关注信息
	GetFollowInfo(ctx context.Context, follower, followee int64) (bool, error)
	// GetFolloweeList 获取关注列表
	GetFolloweeList(ctx context.Context, follower, offset, limit int64) ([]domain.FollowRelation, error)
	// GetFollowerList 获取粉丝列表
	GetFollowerList(ctx context.Context, followee, offset, limit int64) ([]domain.FollowRelation, error)
	// GetFollowStatistics 获取统计数据
	GetFollowStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error)
}

type followService struct {
	repo     repository.FollowRepository
	feedProd feed.Producer // Feed 事件生产者
}

func NewFollowService(repo repository.FollowRepository, feedProd feed.Producer) FollowService {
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

	// 发送 Feed 事件
	if s.feedProd != nil {
		go func() {
			feedErr := s.feedProd.ProduceUserFollowedEvent(ctx, follower, followee)
			if feedErr != nil {
				fmt.Println("Failed to send user followed feed event:", feedErr)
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
