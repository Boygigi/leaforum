package repository

import (
	"context"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/redis/go-redis/v9"
)

// CommentRepository 评论仓库接口
type CommentRepository interface {
	// CreateComment 创建评论
	CreateComment(ctx context.Context, comment domain.Comment) (int64, error)
	// GetComment 根据ID获取评论
	GetComment(ctx context.Context, id int64) (domain.Comment, error)
	// GetRootComments 获取根评论列表
	GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]domain.Comment, error)
	// GetChildrenComments 获取子评论列表
	GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]domain.Comment, error)
	// DeleteComment 删除评论及其所有子评论
	DeleteComment(ctx context.Context, id int64) error
	// GetHotComments 获取热门评论（按子评论数量降序）
	GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]domain.Comment, error)
	// PreloadArticleComments 预加载文章前三条评论及其子评论
	PreloadArticleComments(ctx context.Context, articleID int64) error
}

// CachedCommentRepository 带缓存的评论仓库实现
type CachedCommentRepository struct {
	dao   dao.CommentDAO
	cache cache.CommentCache
}

// NewCachedCommentRepository 创建带缓存的评论仓库
func NewCachedCommentRepository(dao dao.CommentDAO, redisClient redis.Cmdable) CommentRepository {
	return &CachedCommentRepository{
		dao:   dao,
		cache: cache.NewRedisCommentCache(redisClient),
	}
}

// CreateComment 创建评论
func (r *CachedCommentRepository) CreateComment(ctx context.Context, comment domain.Comment) (int64, error) {
	// 转换为DAO模型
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

	// 插入数据库
	id, err := r.dao.Insert(ctx, commentDAO)
	if err != nil {
		return 0, err
	}

	// 更新缓存
	commentDAO.ID = id
	_ = r.cache.SetComment(ctx, commentDAO, time.Minute*15)

	return id, nil
}

// GetComment 根据ID获取评论
func (r *CachedCommentRepository) GetComment(ctx context.Context, id int64) (domain.Comment, error) {
	// 先查缓存
	commentDAO, err := r.cache.GetComment(ctx, id)
	if err == nil {
		return r.convertToModel(commentDAO), nil
	}

	// 缓存未命中，查数据库
	commentDAO, err = r.dao.GetByID(ctx, id)
	if err != nil {
		return domain.Comment{}, err
	}

	// 设置缓存
	_ = r.cache.SetComment(ctx, commentDAO, time.Minute*15)

	return r.convertToModel(commentDAO), nil
}

// GetRootComments 获取根评论列表
func (r *CachedCommentRepository) GetRootComments(ctx context.Context, biz string, bizID int64, minID int64, limit int) ([]domain.Comment, error) {
	// 查询数据库
	commentsDAO, err := r.dao.GetRootComments(ctx, biz, bizID, minID, limit)
	if err != nil {
		return nil, err
	}

	// 转换为领域模型
	comments := make([]domain.Comment, 0, len(commentsDAO))
	for _, commentDAO := range commentsDAO {
		comments = append(comments, r.convertToModel(commentDAO))

		// 同时更新缓存
		_ = r.cache.SetComment(ctx, commentDAO, time.Minute*15)
	}

	return comments, nil
}

// GetChildrenComments 获取子评论列表
func (r *CachedCommentRepository) GetChildrenComments(ctx context.Context, parentID int64, minID int64, limit int) ([]domain.Comment, error) {
	// 查询数据库
	commentsDAO, err := r.dao.GetChildrenComments(ctx, parentID, minID, limit)
	if err != nil {
		return nil, err
	}

	// 转换为领域模型
	comments := make([]domain.Comment, 0, len(commentsDAO))
	for _, commentDAO := range commentsDAO {
		comments = append(comments, r.convertToModel(commentDAO))

		// 同时更新缓存
		_ = r.cache.SetComment(ctx, commentDAO, time.Minute*5)
	}

	return comments, nil
}

// DeleteComment 删除评论及其所有子评论
func (r *CachedCommentRepository) DeleteComment(ctx context.Context, id int64) error {
	// 先获取评论，确认存在并获取相关信息
	comment, err := r.dao.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 删除数据库中的评论及其子评论
	if err := r.dao.DeleteByID(ctx, id); err != nil {
		return err
	}

	// 删除缓存
	_ = r.cache.DelComment(ctx, id)

	// 如果是文章评论，清除热门评论缓存
	if comment.Biz == "article" {
		_ = r.cache.DelHotComments(ctx, comment.Biz, comment.BizID)
	}

	return nil
}

// GetHotComments 获取热门评论
func (r *CachedCommentRepository) GetHotComments(ctx context.Context, biz string, bizID int64, limit int) ([]domain.Comment, error) {
	// 先查缓存
	commentsDAO, err := r.cache.GetHotComments(ctx, biz, bizID)
	if err == nil && len(commentsDAO) > 0 {
		// 转换为领域模型
		comments := make([]domain.Comment, 0, len(commentsDAO))
		for _, commentDAO := range commentsDAO {
			comments = append(comments, r.convertToModel(commentDAO))
		}
		return comments, nil
	}

	// 缓存未命中，查数据库
	commentsDAO, err = r.dao.GetHotComments(ctx, biz, bizID, limit)
	if err != nil {
		return nil, err
	}

	// 更新缓存
	_ = r.cache.SetHotComments(ctx, biz, bizID, commentsDAO, time.Hour*2)

	// 转换为领域模型
	comments := make([]domain.Comment, 0, len(commentsDAO))
	for _, commentDAO := range commentsDAO {
		comments = append(comments, r.convertToModel(commentDAO))
	}

	return comments, nil
}

// PreloadArticleComments 预加载文章前三条评论及其子评论
func (r *CachedCommentRepository) PreloadArticleComments(ctx context.Context, articleID int64) error {
	// 获取文章前三条热门评论
	comments, err := r.dao.GetHotComments(ctx, "article", articleID, 3)
	if err != nil {
		return err
	}

	// 预加载到缓存
	return r.cache.PreloadComments(ctx, "article", articleID, comments)
}

// convertToModel 将DAO模型转换为领域模型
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
