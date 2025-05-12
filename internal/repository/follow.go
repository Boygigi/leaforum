package repository

import (
	"context"
	"errors"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrFollowSelf = errors.New("cannot follow oneself")
)

type FollowRepository interface {
	// Follow follows a user
	Follow(ctx context.Context, follower, followee int64) error
	// CancelFollow unfollows a user
	CancelFollow(ctx context.Context, follower, followee int64) error
	// IsFollowing checks if a user is following another user
	IsFollowing(ctx context.Context, follower, followee int64) (bool, error)
	// GetFolloweeList gets the list of users someone is following
	GetFolloweeList(ctx context.Context, follower, offset, limit int64) ([]domain.FollowRelation, error)
	// GetFollowerList gets the list of someone's followers
	GetFollowerList(ctx context.Context, followee, offset, limit int64) ([]domain.FollowRelation, error)
	// GetStatistics gets follow statistics
	GetStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error)
}

type CachedFollowRepository struct {
	dao   dao.FollowRelationDAO
	cache cache.FollowCache
}

func NewFollowRepository(dao dao.FollowRelationDAO, cache cache.FollowCache) FollowRepository {
	return &CachedFollowRepository{
		dao:   dao,
		cache: cache,
	}
}

func (r *CachedFollowRepository) Follow(ctx context.Context, follower, followee int64) error {
	if follower == followee {
		return ErrFollowSelf
	}

	// First, check if already following
	rel, err := r.dao.FindFollowRelation(ctx, follower, followee)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// Update or create follow relationship
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Create new follow
		err = r.dao.CreateFollowRelation(ctx, dao.FollowRelation{
			Follower: follower,
			Followee: followee,
			Status:   dao.FollowRelationStatusActive,
		})
	} else if rel.Status == dao.FollowRelationStatusInactive {
		// Reactivate a previously canceled follow
		err = r.dao.UpdateStatus(ctx, followee, follower, dao.FollowRelationStatusActive)
	} else {
		// Already in following state
		return nil
	}

	if err != nil {
		return err
	}

	// Update cache
	err = r.cache.AddFollow(ctx, follower, followee)
	if err != nil {
		// Cache update failed, but does not affect the main process
		// TODO: Log error
	}

	// Update statistics
	r.updateStatistics(ctx, follower)
	r.updateStatistics(ctx, followee)

	return nil
}

func (r *CachedFollowRepository) CancelFollow(ctx context.Context, follower, followee int64) error {
	// First, check if already following
	rel, err := r.dao.FindFollowRelation(ctx, follower, followee)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// No follow record, return success directly
			return nil
		}
		return err
	}

	if rel.Status == dao.FollowRelationStatusActive {
		// Update status to inactive
		err = r.dao.UpdateStatus(ctx, followee, follower, dao.FollowRelationStatusInactive)
		if err != nil {
			return err
		}

		// Update cache
		err = r.cache.RemoveFollow(ctx, follower, followee)
		if err != nil {
			// Cache update failed, but does not affect the main process
			// TODO: Log error
		}

		// Update statistics
		r.updateStatistics(ctx, follower)
		r.updateStatistics(ctx, followee)
	}

	return nil
}

func (r *CachedFollowRepository) IsFollowing(ctx context.Context, follower, followee int64) (bool, error) {
	// Check cache first
	isFollowing, err := r.cache.IsFollowing(ctx, follower, followee)
	if err == nil {
		return isFollowing, nil
	}
	if err != redis.Nil {
		// Log cache error but continue processing
		// TODO: Log error
	}

	// Check database
	rel, err := r.dao.FindFollowRelation(ctx, follower, followee)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}

	return rel.Status == dao.FollowRelationStatusActive, nil
}

func (r *CachedFollowRepository) GetFolloweeList(ctx context.Context, follower, offset, limit int64) ([]domain.FollowRelation, error) {
	// Query database directly
	daos, err := r.dao.FindFolloweeList(ctx, follower, offset, limit)
	if err != nil {
		return nil, err
	}

	// Convert to domain model
	res := make([]domain.FollowRelation, 0, len(daos))
	for _, item := range daos {
		res = append(res, domain.FollowRelation{
			Follower: item.Follower,
			Followee: item.Followee,
		})
	}

	return res, nil
}

func (r *CachedFollowRepository) GetFollowerList(ctx context.Context, followee, offset, limit int64) ([]domain.FollowRelation, error) {
	// Query database directly
	daos, err := r.dao.FindFollowerList(ctx, followee, offset, limit)
	if err != nil {
		return nil, err
	}

	// Convert to domain model
	res := make([]domain.FollowRelation, 0, len(daos))
	for _, item := range daos {
		res = append(res, domain.FollowRelation{
			Follower: item.Follower,
			Followee: item.Followee,
		})
	}

	return res, nil
}

func (r *CachedFollowRepository) GetStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error) {
	// Check cache first
	stats, err := r.cache.GetStatistics(ctx, uid)
	if err == nil {
		return stats, nil
	}
	if err != redis.Nil {
		// Log cache error but continue processing
		// TODO: Log error
	}

	// Check database
	dbStats, err := r.dao.FindStatistics(ctx, uid)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.FollowStatistics{}, err
		}
		// If statistics record does not exist, recalculate
		return r.updateStatistics(ctx, uid)
	}

	// Convert to domain model
	res := domain.FollowStatistics{
		Followers: dbStats.Followers,
		Followees: dbStats.Followees,
	}

	// Update cache
	r.cache.SetStatistics(ctx, uid, res)

	return res, nil
}

// updateStatistics updates the user's follow statistics
func (r *CachedFollowRepository) updateStatistics(ctx context.Context, uid int64) (domain.FollowStatistics, error) {
	// Calculate number of followers
	followers, err := r.dao.CountFollowers(ctx, uid)
	if err != nil {
		return domain.FollowStatistics{}, err
	}

	// Calculate number of followees
	followees, err := r.dao.CountFollowees(ctx, uid)
	if err != nil {
		return domain.FollowStatistics{}, err
	}

	// Update database
	err = r.dao.UpsertStatistics(ctx, uid, followers, followees)
	if err != nil {
		return domain.FollowStatistics{}, err
	}

	// Create statistics result
	stats := domain.FollowStatistics{
		Followers: followers,
		Followees: followees,
	}

	// Update cache
	r.cache.SetStatistics(ctx, uid, stats)

	return stats, nil
}
