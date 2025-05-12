package service

import (
	"context"
	"encoding/json"
	"errors"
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

	// CommentArticle 评论文章，产生 Feed 事件
	CommentArticle(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error

	// CollectArticle 收藏文章，产生 Feed 事件
	CollectArticle(ctx context.Context, userID, articleID, authorID int64) error

	// RebuildUserFeed 重建用户的Feed (包括收件箱和发件箱)
	RebuildUserFeed(ctx context.Context, userID int64, sinceDays int) error

	// GetArchivedFeed 获取用户的归档Feed
	GetArchivedFeed(ctx context.Context, userID int64, boxType string, startTime, endTime time.Time, offset, limit int) ([]domain.RenderedFeedItem, error)

	// ArchiveOldFeeds 归档指定用户的旧Feed
	ArchiveOldFeeds(ctx context.Context, userID int64) error

	// CleanOldArchives 清理指定时间之前的归档记录
	CleanOldArchives(ctx context.Context, before time.Time) error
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

// truncateText 截取字符串到指定长度，并添加省略号
func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}

// CollectArticle 收藏文章，产生 Feed 事件
func (s *FeedService) CollectArticle(ctx context.Context, userID, articleID, authorID int64) error {
	return s.feedProd.ProduceArticleCollectedEvent(ctx, userID, articleID, authorID)
}

// RebuildUserFeed 重建用户的Feed (包括收件箱和发件箱)
func (s *FeedService) RebuildUserFeed(ctx context.Context, userID int64, sinceDays int) error {
	// 1. 清空用户的收件箱和发件箱
	inboxKey := fmt.Sprintf("feed:inbox:%d", userID)
	outboxKey := fmt.Sprintf("feed:outbox:%d", userID)

	client := s.feedRepo.(*repository.CachedFeedRepository).GetRedisClient()
	if client == nil {
		return errors.New("无法获取Redis客户端")
	}

	// 删除收件箱和发件箱
	if err := client.Del(ctx, inboxKey, outboxKey).Err(); err != nil {
		return fmt.Errorf("清空收件箱和发件箱失败: %w", err)
	}

	// 2. 计算起始时间
	since := time.Now().AddDate(0, 0, -sinceDays)

	// 3. 重建发件箱 - 获取用户自己产生的事件
	userEvents, err := s.rebuildUserOutbox(ctx, userID, since)
	if err != nil {
		return fmt.Errorf("重建发件箱失败: %w", err)
	}

	// 4. 重建收件箱 - 获取用户关注的人的事件
	if err := s.rebuildUserInbox(ctx, userID, since, userEvents); err != nil {
		return fmt.Errorf("重建收件箱失败: %w", err)
	}

	return nil
}

// rebuildUserOutbox 重建用户的发件箱
func (s *FeedService) rebuildUserOutbox(ctx context.Context, userID int64, since time.Time) (map[int64]bool, error) {
	offset := 0
	limit := 100
	processedEvents := make(map[int64]bool)

	for {
		// 获取用户的Feed事件
		events, err := s.feedRepo.GetFeedEventsSince(ctx, since, offset, limit)
		if err != nil {
			return nil, err
		}

		// 如果没有更多事件，退出循环
		if len(events) == 0 {
			break
		}

		// 处理事件
		for _, event := range events {
			// 只处理该用户发起的事件
			if event.UserID != userID {
				continue
			}

			// 记录已处理的事件ID
			processedEvents[event.ID] = true

			// 根据事件类型生成FeedItem并添加到发件箱
			feedItem, err := s.createFeedItemFromEvent(event)
			if err != nil {
				// 记录错误但继续处理
				fmt.Printf("从事件创建Feed项失败 (ID:%d): %v\n", event.ID, err)
				continue
			}

			// 添加到发件箱
			if err := s.feedRepo.AddToOutbox(ctx, userID, feedItem); err != nil {
				// 记录错误但继续处理
				fmt.Printf("添加到发件箱失败 (ID:%d): %v\n", event.ID, err)
			}
		}

		// 更新偏移量
		offset += len(events)

		// 如果获取的事件数小于限制，说明已经没有更多事件
		if len(events) < limit {
			break
		}
	}

	return processedEvents, nil
}

// rebuildUserInbox 重建用户的收件箱
func (s *FeedService) rebuildUserInbox(ctx context.Context, userID int64, since time.Time, excludeEvents map[int64]bool) error {
	// 1. 获取用户关注的人
	followees, err := s.followRepo.GetFolloweeList(ctx, userID, 0, 1000) // 假设最多关注1000人
	if err != nil {
		return err
	}

	// 获取所有大V用户 (粉丝数超过阈值的用户)
	var bigVIDs []int64
	for _, followee := range followees {
		stats, err := s.followRepo.GetStatistics(ctx, followee.Followee)
		if err != nil {
			continue
		}

		// 是否为大V (大V通过拉模型获取)
		if stats.Followers > s.bigVThreshold {
			bigVIDs = append(bigVIDs, followee.Followee)
			continue
		}

		// 2. 为每个非大V的关注者获取自定起始时间以来的所有事件
		offset := 0
		limit := 100

		for {
			// 获取该关注者的Feed事件
			events, err := s.feedRepo.GetFeedEventsSince(ctx, since, offset, limit)
			if err != nil {
				// 记录错误但继续处理下一个关注者
				fmt.Printf("获取用户 %d 的Feed事件失败: %v\n", followee.Followee, err)
				break
			}

			// 如果没有更多事件，处理下一个关注者
			if len(events) == 0 {
				break
			}

			// 处理事件
			for _, event := range events {
				// 跳过已经处理过的事件 (避免重复)
				if excludeEvents[event.ID] {
					continue
				}

				// 只处理该关注者发起的事件
				if event.UserID != followee.Followee {
					continue
				}

				// 根据事件类型生成FeedItem并添加到收件箱
				feedItem, err := s.createFeedItemFromEvent(event)
				if err != nil {
					// 记录错误但继续处理
					fmt.Printf("从事件创建Feed项失败 (ID:%d): %v\n", event.ID, err)
					continue
				}

				// 添加到收件箱
				if err := s.feedRepo.AddToInbox(ctx, userID, feedItem); err != nil {
					// 记录错误但继续处理
					fmt.Printf("添加到收件箱失败 (ID:%d): %v\n", event.ID, err)
				}
			}

			// 更新偏移量
			offset += len(events)

			// 如果获取的事件数小于限制，说明已经没有更多事件
			if len(events) < limit {
				break
			}
		}
	}

	// 3. 对于大V用户，我们只需获取他们最近的10条Feed项即可 (拉模型)
	for _, bigVID := range bigVIDs {
		items, err := s.feedRepo.GetOutboxForUser(ctx, bigVID, 0, 10)
		if err != nil {
			// 记录错误但继续处理
			fmt.Printf("获取大V %d 的发件箱失败: %v\n", bigVID, err)
			continue
		}

		// 添加到当前用户的收件箱
		for _, item := range items {
			if err := s.feedRepo.AddToInbox(ctx, userID, item); err != nil {
				// 记录错误但继续处理
				fmt.Printf("添加大V项到收件箱失败: %v\n", err)
			}
		}
	}

	return nil
}

// createFeedItemFromEvent 从事件创建Feed项
func (s *FeedService) createFeedItemFromEvent(event domain.FeedEvent) (domain.UserFeedItem, error) {
	var itemType string
	var itemID int64

	switch event.EventType {
	case "article_published":
		itemType = "article"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("无效的文章ID")
		}

	case "article_liked":
		itemType = "like"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("无效的文章ID")
		}

	case "user_followed":
		itemType = "follow"
		if id, ok := event.Content["followee_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("无效的被关注者ID")
		}

	case "article_commented":
		itemType = "comment"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("无效的文章ID")
		}

	case "article_collected":
		itemType = "collect"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("无效的文章ID")
		}

	default:
		return domain.UserFeedItem{}, fmt.Errorf("不支持的事件类型: %s", event.EventType)
	}

	return domain.NewUserFeedItem(itemType, itemID, event.UserID, event.CreatedAt, event.Content)
}

// CommentArticle 评论文章，产生 Feed 事件
func (s *FeedService) CommentArticle(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error {
	return s.feedProd.ProduceArticleCommentedEvent(ctx, userID, articleID, authorID, commentID, commentContent)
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

// GetArchivedFeed 获取用户的归档Feed
func (s *FeedService) GetArchivedFeed(ctx context.Context, userID int64, boxType string, startTime, endTime time.Time, offset, limit int) ([]domain.RenderedFeedItem, error) {
	// 从MySQL获取归档的Feed项
	archivedItems, err := s.feedRepo.GetArchivedFeeds(ctx, userID, boxType, startTime, endTime, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("获取归档Feed失败: %w", err)
	}

	// 将Feed项转换为可渲染的形式
	renderedItems := make([]domain.RenderedFeedItem, 0, len(archivedItems))
	for _, item := range archivedItems {
		// 获取动作发起者信息
		actor, err := s.userRepo.GetByID(ctx, item.ActorID)
		if err != nil {
			continue
		}

		// 解析Feed项内容
		var content map[string]interface{}
		if err := json.Unmarshal([]byte(item.Content), &content); err != nil {
			continue
		}

		// 构建渲染项
		renderedItem := domain.RenderedFeedItem{
			ID:        item.ItemID,
			ActorName: actor.Name,
			ActorID:   actor.ID,
			Timestamp: item.Timestamp,
		}

		// 根据不同的Feed类型设置其他字段
		switch item.ItemType {
		case "article":
			renderedItem.Verb = "published"
			renderedItem.Object = "article"
			if id, ok := content["article_id"].(float64); ok {
				renderedItem.ObjectID = int64(id)
			}
			renderedItem.Title = content["title"].(string)
			renderedItem.Link = fmt.Sprintf("/articles/%d", renderedItem.ObjectID)
		case "like":
			renderedItem.Verb = "liked"
			renderedItem.Object = "article"
			if id, ok := content["article_id"].(float64); ok {
				renderedItem.ObjectID = int64(id)
			}
			renderedItem.Title = content["title"].(string)
			renderedItem.Link = fmt.Sprintf("/articles/%d", renderedItem.ObjectID)
		case "follow":
			renderedItem.Verb = "followed"
			renderedItem.Object = "user"
			if id, ok := content["followee_id"].(float64); ok {
				renderedItem.ObjectID = int64(id)
			}
			renderedItem.Link = fmt.Sprintf("/users/%d", renderedItem.ObjectID)
		case "comment":
			renderedItem.Verb = "commented"
			renderedItem.Object = "article"
			if id, ok := content["article_id"].(float64); ok {
				renderedItem.ObjectID = int64(id)
			}
			renderedItem.Title = content["title"].(string)
			renderedItem.Summary = content["comment"].(string)
			renderedItem.Link = fmt.Sprintf("/articles/%d", renderedItem.ObjectID)
		case "collect":
			renderedItem.Verb = "collected"
			renderedItem.Object = "article"
			if id, ok := content["article_id"].(float64); ok {
				renderedItem.ObjectID = int64(id)
			}
			renderedItem.Title = content["title"].(string)
			renderedItem.Link = fmt.Sprintf("/articles/%d", renderedItem.ObjectID)
		}

		renderedItems = append(renderedItems, renderedItem)
	}

	return renderedItems, nil
}

// ArchiveOldFeeds 归档指定用户的旧Feed
func (s *FeedService) ArchiveOldFeeds(ctx context.Context, userID int64) error {
	// 归档收件箱
	if err := s.feedRepo.ArchiveOldFeeds(ctx, userID, "inbox"); err != nil {
		return fmt.Errorf("归档收件箱失败: %w", err)
	}

	// 归档发件箱
	if err := s.feedRepo.ArchiveOldFeeds(ctx, userID, "outbox"); err != nil {
		return fmt.Errorf("归档发件箱失败: %w", err)
	}

	return nil
}

// CleanOldArchives 清理指定时间之前的归档记录
func (s *FeedService) CleanOldArchives(ctx context.Context, before time.Time) error {
	return s.feedRepo.CleanOldArchives(ctx, before)
}
