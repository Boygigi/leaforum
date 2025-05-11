package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/events/feed"
	"github.com/inannan423/leaforum/internal/repository"
)

// FeedServiceInterface 定义了 Feed 服务的接口
type FeedServiceInterface interface {
	// GetUserFeed 获取用户的 Feed 流
	GetUserFeed(ctx context.Context, userID int64, offset, limit int) ([]domain.RenderedFeedItem, error)

	// PublishArticle 发布文章到 Feed
	PublishArticle(ctx context.Context, userID, articleID int64, title string) error

	// LikeArticle 点赞文章，产生 Feed 事件
	LikeArticle(ctx context.Context, userID, articleID, authorID int64) error

	// FollowUser 关注用户，产生 Feed 事件
	FollowUser(ctx context.Context, followerID, followeeID int64) error

	// 添加新的方法
	CommentArticle(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error
	CollectArticle(ctx context.Context, userID, articleID, authorID int64) error
}

// FeedService 实现 FeedServiceInterface
type FeedService struct {
	feedRepo      repository.FeedRepository
	followRepo    repository.FollowRepository
	articleSvc    ArticleServiceInterface
	userRepo      repository.UserRepositoryInterface
	feedProd      feed.Producer
	bigVThreshold int64 // 大V用户的粉丝阈值
	inboxMaxLen   int   // 收件箱最大长度
}

// NewFeedService 创建一个新的 FeedService
func NewFeedService(
	feedRepo repository.FeedRepository,
	followRepo repository.FollowRepository,
	articleSvc ArticleServiceInterface,
	userRepo repository.UserRepositoryInterface,
	feedProd feed.Producer,
) FeedServiceInterface {
	return &FeedService{
		feedRepo:      feedRepo,
		followRepo:    followRepo,
		articleSvc:    articleSvc,
		userRepo:      userRepo,
		feedProd:      feedProd,
		bigVThreshold: 10000, // 粉丝数 > 10000 视为大V
		inboxMaxLen:   1000,  // 每个用户收件箱最多保留1000条
	}
}

// GetUserFeed 获取用户的 Feed 流
func (s *FeedService) GetUserFeed(ctx context.Context, userID int64, offset, limit int) ([]domain.RenderedFeedItem, error) {
	// 1. 从收件箱中获取基础 Feed
	inboxItems, err := s.feedRepo.GetInboxForUser(ctx, userID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("获取收件箱失败: %w", err)
	}

	// 2. (拉模型部分) 获取用户关注的大V列表
	followeeList, err := s.followRepo.GetFolloweeList(ctx, userID, 0, 100) // 假设用户最多关注100个人
	if err != nil {
		return nil, fmt.Errorf("获取关注列表失败: %w", err)
	}

	// 找出大V用户
	var bigVIDs []int64
	for _, followee := range followeeList {
		stats, err := s.followRepo.GetStatistics(ctx, followee.Followee)
		if err != nil {
			continue
		}

		if stats.Followers > s.bigVThreshold {
			bigVIDs = append(bigVIDs, followee.Followee)
		}
	}

	// 3. 从大V的发件箱中拉取内容
	var bigVItems []domain.UserFeedItem
	for _, bigVID := range bigVIDs {
		// 从每个大V获取最近的10条Feed
		items, err := s.feedRepo.GetOutboxForUser(ctx, bigVID, 0, 10)
		if err != nil {
			continue
		}
		bigVItems = append(bigVItems, items...)
	}

	// 4. 合并收件箱和大V发件箱的内容
	allItems := append(inboxItems, bigVItems...)

	// 5. 将 Feed 项目转换为可展示的形式
	renderedItems := make([]domain.RenderedFeedItem, 0, len(allItems))
	for _, item := range allItems {
		rendered, err := s.renderFeedItem(ctx, item)
		if err != nil {
			continue // 渲染失败就跳过
		}
		renderedItems = append(renderedItems, rendered)
	}

	// 6. 整理用户的收件箱（异步进行）
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.feedRepo.TrimInbox(ctx, userID, s.inboxMaxLen); err != nil {
			// 记录错误但不影响主流程
			fmt.Printf("整理收件箱失败: %v\n", err)
		}
	}()

	return renderedItems, nil
}

// renderFeedItem 将 Feed 项转换为可展示的形式
func (s *FeedService) renderFeedItem(ctx context.Context, item domain.UserFeedItem) (domain.RenderedFeedItem, error) {
	// 解析内容
	var content map[string]interface{}
	if err := json.Unmarshal([]byte(item.Content), &content); err != nil {
		return domain.RenderedFeedItem{}, err
	}

	// 获取动作发起者信息
	actor, err := s.userRepo.GetByID(ctx, item.ActorID)
	if err != nil {
		return domain.RenderedFeedItem{}, err
	}

	rendered := domain.RenderedFeedItem{
		ID:        item.ItemID,
		ActorName: actor.Email, // 假设用户的邮箱作为显示名称
		ActorID:   actor.ID,
		Timestamp: item.Timestamp,
	}

	switch item.ItemType {
	case "article":
		// 文章发布事件
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("无效的文章ID")
		}

		// 获取文章详情
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), item.ActorID)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "published"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = truncateText(article.Content, 100) // 截取内容前100个字符作为摘要
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)

	case "like":
		// 点赞事件
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("无效的文章ID")
		}

		// 获取文章详情
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), 0)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "liked"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = fmt.Sprintf("%s 点赞了文章 《%s》", actor.Email, article.Title)
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)

	case "follow":
		// 关注事件
		followeeID, ok := content["followee_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("无效的被关注者ID")
		}

		// 获取被关注者信息
		followee, err := s.userRepo.GetByID(ctx, int64(followeeID))
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "followed"
		rendered.Object = "user"
		rendered.ObjectID = followee.ID
		rendered.Title = followee.Email // 用邮箱作为名称
		rendered.Summary = fmt.Sprintf("%s 关注了用户 %s", actor.Email, followee.Email)
		rendered.Link = fmt.Sprintf("/user/%d", followee.ID)

	case "comment":
		// 评论事件
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("无效的文章ID")
		}
		commentContent, _ := content["comment_content"].(string)

		// 获取文章详情
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), 0)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "commented"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = fmt.Sprintf("%s 评论了文章 《%s》: %s", actor.Email, article.Title, commentContent)
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)

	case "collect":
		// 收藏事件
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("无效的文章ID")
		}

		// 获取文章详情
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), 0)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "collected"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = fmt.Sprintf("%s 收藏了文章 《%s》", actor.Email, article.Title)
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)
	}

	return rendered, nil
}

// PublishArticle 发布文章到 Feed
func (s *FeedService) PublishArticle(ctx context.Context, userID, articleID int64, title string) error {
	return s.feedProd.ProduceArticlePublishedEvent(ctx, userID, articleID, title)
}

// LikeArticle 点赞文章，产生 Feed 事件
func (s *FeedService) LikeArticle(ctx context.Context, userID, articleID, authorID int64) error {
	return s.feedProd.ProduceArticleLikedEvent(ctx, userID, articleID, authorID)
}

// FollowUser 关注用户，产生 Feed 事件
func (s *FeedService) FollowUser(ctx context.Context, followerID, followeeID int64) error {
	return s.feedProd.ProduceUserFollowedEvent(ctx, followerID, followeeID)
}

// CommentArticle 评论文章，产生 Feed 事件
func (s *FeedService) CommentArticle(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error {
	return s.feedProd.ProduceArticleCommentedEvent(ctx, userID, articleID, authorID, commentID, commentContent)
}

// CollectArticle 收藏文章，产生 Feed 事件
func (s *FeedService) CollectArticle(ctx context.Context, userID, articleID, authorID int64) error {
	return s.feedProd.ProduceArticleCollectedEvent(ctx, userID, articleID, authorID)
}

// truncateText 截取字符串到指定长度，并添加省略号
func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}
