package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
)

type InteractionRepositoryInterface interface {
	IncrViewCount(ctx context.Context, biz string, bizId int64) error
	BatchIncrViewCount(ctx context.Context, biz []string, bizIds []int64) error
	IncrLikeCount(ctx context.Context, biz string, bizId, uid int64) error
	DecrLikeCount(ctx context.Context, biz string, bizId, uid int64) error
	AddCollectionItem(ctx context.Context, biz string, bizId, cid, uid int64) error
	Get(ctx context.Context, biz string, bizId int64) (domain.Interaction, error)
	Liked(ctx context.Context, biz string, bizId, uid int64) (bool, error)
	Collected(ctx context.Context, biz string, bizId, uid int64) (bool, error)
	RemoveCollectionItem(ctx context.Context, biz string, bizId, cid, uid int64) error
	GetByIds(ctx context.Context, biz string, ids []int64) (map[int64]domain.Interaction, error)
}

type InteractionRepository struct {
	dao   dao.InteractionDAOInterface
	cache cache.InteractionCacheInterface
}

func NewInteractionRepository(dao dao.InteractionDAOInterface, cache cache.InteractionCacheInterface) InteractionRepositoryInterface {
	return &InteractionRepository{
		dao:   dao,
		cache: cache,
	}
}

// IncrViewCount increments the view count for a specific business and ID
func (r *InteractionRepository) IncrViewCount(ctx context.Context, biz string, bizId int64) error {
	fmt.Println("Incrementing view count for biz:", biz, "and bizId:", bizId)
	// Increment the view count in the database and cache
	err := r.dao.IncrViewCount(ctx, biz, bizId)
	if err != nil {

		return err
	}
	return r.cache.IncrViewCntIfPresent(ctx, biz, bizId)
}

// IncrLikeCount increments the like count for a specific business and ID
func (r *InteractionRepository) IncrLikeCount(ctx context.Context, biz string, bizId, uid int64) error {
	err := r.dao.InsertLikeInfo(ctx, biz, bizId, uid)
	if err != nil {
		return err
	}
	return r.cache.IncrLikeCntIfPresent(ctx, biz, bizId)
}

// DecrLikeCount decrements the like count for a specific business and ID
func (r *InteractionRepository) DecrLikeCount(ctx context.Context, biz string, bizId, uid int64) error {
	err := r.dao.DeleteLikeInfo(ctx, biz, bizId, uid)
	if err != nil {
		return err
	}
	return r.cache.DecrLikeCntIfPresent(ctx, biz, bizId)
}

// AddCollectionItem adds a collection item for a specific business and ID
func (r *InteractionRepository) AddCollectionItem(ctx context.Context, biz string, bizId, cid, uid int64) error {
	err := r.dao.InsertCollectionBiz(ctx, dao.UserCollectionBiz{
		Biz:          biz,
		BizID:        bizId,
		Uid:          uid,
		CollectionID: cid,
		UpdatedAt:    time.Now().UnixMilli(),
	})
	if err != nil {
		return err
	}
	return r.cache.IncrCollectCntIfPresent(ctx, biz, bizId)
}

// Liked checks if a specific business and ID is liked by a user
func (r *InteractionRepository) Liked(ctx context.Context, biz string, bizId, uid int64) (bool, error) {
	// Check if the like exists in the database
	_, err := r.dao.GetLikeInfo(ctx, biz, bizId, uid)
	switch err {
	case nil:
		return true, nil
	case dao.ErrNotFound:
		return false, nil
	default:
		return false, err
	}
}

// Collected checks if a specific business and ID is collected by a user
func (r *InteractionRepository) Collected(ctx context.Context, biz string, bizId, uid int64) (bool, error) {
	// Check if the collection exists in the database
	_, err := r.dao.GetCollectionInfo(ctx, biz, bizId, uid)
	switch err {
	case nil:
		return true, nil
	case dao.ErrNotFound:
		return false, nil
	default:
		return false, err
	}
}

// Get retrieves the interaction information for a specific business and ID
func (r *InteractionRepository) Get(ctx context.Context, biz string, bizId int64) (domain.Interaction, error) {
	// Check if the interaction exists in the cache
	interaction, err := r.cache.Get(ctx, biz, bizId)
	if err == nil {
		return interaction, nil
	}

	// If not found in cache, retrieve from database
	interEntity, err := r.dao.Get(ctx, biz, bizId)
	if err != nil {
		return domain.Interaction{}, err
	}

	interaction = r.toDomain(interEntity)

	go func() {
		err := r.cache.Set(ctx, biz, bizId, interaction)
		if err != nil {
			fmt.Println("Failed to cache interaction:", err)
		}
	}()

	return interaction, nil
}

// RemoveCollectionItem removes a collection item for a specific business and ID
func (r *InteractionRepository) RemoveCollectionItem(ctx context.Context, biz string, bizId, cid, uid int64) error {
	err := r.dao.DeleteCollectionInfo(ctx, biz, bizId, uid)
	if err != nil {
		return err
	}
	return r.cache.DecrCollectCntIfPresent(ctx, biz, bizId)
}

// BatchIncrViewCount increments the view count for multiple businesses and IDs
func (r *InteractionRepository) BatchIncrViewCount(ctx context.Context, biz []string, bizIds []int64) error {
	err := r.dao.BatchIncrViewCount(ctx, biz, bizIds)
	if err != nil {
		return err
	}
	return r.cache.BatchIncrViewCntIfPresent(ctx, biz, bizIds)
}

func (r *InteractionRepository) toDomain(interaction dao.Interaction) domain.Interaction {
	return domain.Interaction{
		ViewCnt:    interaction.ViewCount,
		LikeCnt:    interaction.LikeCount,
		CollectCnt: interaction.CollectCount,
	}
}

// GetByIds retrieves interaction information for multiple businesses and IDs
func (r *InteractionRepository) GetByIds(ctx context.Context, biz string, ids []int64) (map[int64]domain.Interaction, error) {
	interactions, err := r.dao.GetByIds(ctx, biz, ids)
	if err != nil {
		return nil, err
	}

	res := make(map[int64]domain.Interaction)
	for _, interaction := range interactions {
		res[interaction.BizID] = r.toDomain(interaction)
	}

	return res, nil
}
