package repository

import (
	"context"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
)

type RewardRepositoryInterface interface {
	CreateReward(ctx context.Context, reward domain.Reward) (int64, error)
	GetReward(ctx context.Context, rid int64) (domain.Reward, error)
	GetCachedCodeURL(ctx context.Context, r domain.Reward) (domain.CodeURL, error)
	CacheCodeURL(ctx context.Context, cu domain.CodeURL, r domain.Reward) error
	UpdateStatus(ctx context.Context, rid int64, status domain.RewardStatus) error
}

type RewardRepository struct {
	dao   dao.RewardDAOInterface
	cache cache.RewardCacheInterface
}

func NewRewardRepository(dao dao.RewardDAOInterface, cache cache.RewardCacheInterface) RewardRepositoryInterface {
	return &RewardRepository{dao: dao, cache: cache}
}

func (r *RewardRepository) toDomain(rr dao.Reward) domain.Reward {
	return domain.Reward{
		ID:     rr.Id,
		UserID: rr.UserId,
		Target: domain.Target{
			Biz:     rr.Biz,
			BizId:   rr.BizId,
			BizName: rr.BizName,
		},
		Amt:    rr.Amount,
		Status: domain.RewardStatus(rr.Status),
	}
}

func (r *RewardRepository) toEntity(reward domain.Reward) dao.Reward {
	return dao.Reward{
		Id:      reward.ID,
		UserId:  reward.UserID,
		Biz:     reward.Target.Biz,
		BizId:   reward.Target.BizId,
		BizName: reward.Target.BizName,
		Amount:  reward.Amt,
		Status:  uint8(reward.Status),
	}
}

func (r *RewardRepository) CreateReward(ctx context.Context, reward domain.Reward) (int64, error) {
	entity := r.toEntity(reward)
	return r.dao.Insert(ctx, entity)
}

func (r *RewardRepository) GetReward(ctx context.Context, rid int64) (domain.Reward, error) {
	entity, err := r.dao.GetReward(ctx, rid)
	if err != nil {
		return domain.Reward{}, err
	}
	return r.toDomain(entity), nil
}

func (r *RewardRepository) GetCachedCodeURL(ctx context.Context, rr domain.Reward) (domain.CodeURL, error) {
	return r.cache.GetCachedCodeURL(ctx, rr)
}

func (r *RewardRepository) CacheCodeURL(ctx context.Context, cu domain.CodeURL, rr domain.Reward) error {
	return r.cache.CacheCodeURL(ctx, cu, rr)
}

func (r *RewardRepository) UpdateStatus(ctx context.Context, rid int64, status domain.RewardStatus) error {
	return r.dao.UpdateStatus(ctx, rid, uint8(status))
}
