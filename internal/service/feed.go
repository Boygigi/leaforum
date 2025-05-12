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

// FeedServiceInterface defines the interface for Feed service
type FeedServiceInterface interface {
	// GetUserFeed retrieves user's feed stream
	GetUserFeed(ctx context.Context, userID int64, offset, limit int) ([]domain.RenderedFeedItem, error)

	// PublishArticle publishes an article to feed
	PublishArticle(ctx context.Context, userID, articleID int64, title string) error

	// LikeArticle generates feed event when liking an article
	LikeArticle(ctx context.Context, userID, articleID, authorID int64) error

	// FollowUser generates feed event when following a user
	FollowUser(ctx context.Context, followerID, followeeID int64) error

	// CommentArticle generates feed event when commenting on an article
	CommentArticle(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error

	// CollectArticle generates feed event when collecting an article
	CollectArticle(ctx context.Context, userID, articleID, authorID int64) error

	// RebuildUserFeed rebuilds user's feed (including inbox and outbox)
	RebuildUserFeed(ctx context.Context, userID int64, sinceDays int) error
}

// FeedService implements FeedServiceInterface
type FeedService struct {
	feedRepo      repository.FeedRepository
	followRepo    repository.FollowRepository
	articleSvc    ArticleServiceInterface
	userRepo      repository.UserRepositoryInterface
	feedProd      feed.Producer
	bigVThreshold int64 // Follower threshold for popular users
	inboxMaxLen   int   // Maximum length of inbox
}

// NewFeedService creates a new FeedService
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
		bigVThreshold: 10000, // Users with >10000 followers are considered big V
		inboxMaxLen:   1000,  // Keep max 1000 items in each user's inbox
	}
}

// GetUserFeed retrieves user's feed stream
func (s *FeedService) GetUserFeed(ctx context.Context, userID int64, offset, limit int) ([]domain.RenderedFeedItem, error) {
	// 1. Get base feed from inbox
	inboxItems, err := s.feedRepo.GetInboxForUser(ctx, userID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get inbox: %w", err)
	}

	// 2. (Pull model) Get list of popular users that this user follows
	followeeList, err := s.followRepo.GetFolloweeList(ctx, userID, 0, 100) // Assume max 100 followees
	if err != nil {
		return nil, fmt.Errorf("failed to get followee list: %w", err)
	}

	// Find popular users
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

	// 3. Pull content from popular users' outboxes
	var bigVItems []domain.UserFeedItem
	for _, bigVID := range bigVIDs {
		// Get latest 10 feeds from each popular user
		items, err := s.feedRepo.GetOutboxForUser(ctx, bigVID, 0, 10)
		if err != nil {
			continue
		}
		bigVItems = append(bigVItems, items...)
	}

	// 4. Merge inbox items with popular users' content
	allItems := append(inboxItems, bigVItems...)

	// 5. Convert feed items to renderable format
	renderedItems := make([]domain.RenderedFeedItem, 0, len(allItems))
	for _, item := range allItems {
		rendered, err := s.renderFeedItem(ctx, item)
		if err != nil {
			continue // Skip failed renders
		}
		renderedItems = append(renderedItems, rendered)
	}

	// 6. Trim user's inbox (async)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.feedRepo.TrimInbox(ctx, userID, s.inboxMaxLen); err != nil {
			// Log error but don't affect main flow
			fmt.Printf("failed to trim inbox: %v\n", err)
		}
	}()

	return renderedItems, nil
}

// renderFeedItem converts a feed item to displayable format
func (s *FeedService) renderFeedItem(ctx context.Context, item domain.UserFeedItem) (domain.RenderedFeedItem, error) {
	// Parse content
	var content map[string]interface{}
	if err := json.Unmarshal([]byte(item.Content), &content); err != nil {
		return domain.RenderedFeedItem{}, err
	}

	// Get actor info
	actor, err := s.userRepo.GetByID(ctx, item.ActorID)
	if err != nil {
		return domain.RenderedFeedItem{}, err
	}

	rendered := domain.RenderedFeedItem{
		ID:        item.ItemID,
		ActorName: actor.Email, // Use email as display name
		ActorID:   actor.ID,
		Timestamp: item.Timestamp,
	}

	switch item.ItemType {
	case "article":
		// Article publish event
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("invalid article ID")
		}

		// Get article details
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), item.ActorID)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "published"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = truncateText(article.Content, 100) // Use first 100 chars as summary
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)

	case "like":
		// Like event
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("invalid article ID")
		}

		// Get article details
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), 0)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "liked"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = fmt.Sprintf("%s liked the article '%s'", actor.Email, article.Title)
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)

	case "follow":
		// Follow event
		followeeID, ok := content["followee_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("invalid followee ID")
		}

		// Get followee info
		followee, err := s.userRepo.GetByID(ctx, int64(followeeID))
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "followed"
		rendered.Object = "user"
		rendered.ObjectID = followee.ID
		rendered.Title = followee.Email // Use email as name
		rendered.Summary = fmt.Sprintf("%s followed user %s", actor.Email, followee.Email)
		rendered.Link = fmt.Sprintf("/user/%d", followee.ID)

	case "comment":
		// Comment event
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("invalid article ID")
		}
		commentContent, _ := content["comment_content"].(string)

		// Get article details
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), 0)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "commented"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = fmt.Sprintf("%s commented on the article '%s': %s", actor.Email, article.Title, commentContent)
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)

	case "collect":
		// Collect event
		articleID, ok := content["article_id"].(float64)
		if !ok {
			return domain.RenderedFeedItem{}, fmt.Errorf("invalid article ID")
		}

		// Get article details
		article, err := s.articleSvc.FindPublicArticleById(ctx, int64(articleID), 0)
		if err != nil {
			return domain.RenderedFeedItem{}, err
		}

		rendered.Verb = "collected"
		rendered.Object = "article"
		rendered.ObjectID = article.ID
		rendered.Title = article.Title
		rendered.Summary = fmt.Sprintf("%s collected the article '%s'", actor.Email, article.Title)
		rendered.Link = fmt.Sprintf("/article/%d", article.ID)
	}

	return rendered, nil
}

// truncateText cuts string to specified length and adds ellipsis
func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}

// CollectArticle generates feed event when collecting an article
func (s *FeedService) CollectArticle(ctx context.Context, userID, articleID, authorID int64) error {
	return s.feedProd.ProduceArticleCollectedEvent(ctx, userID, articleID, authorID)
}

// RebuildUserFeed rebuilds user's feed (including inbox and outbox)
func (s *FeedService) RebuildUserFeed(ctx context.Context, userID int64, sinceDays int) error {
	// 1. Clear user's inbox and outbox
	inboxKey := fmt.Sprintf("feed:inbox:%d", userID)
	outboxKey := fmt.Sprintf("feed:outbox:%d", userID)

	client := s.feedRepo.(*repository.CachedFeedRepository).GetRedisClient()
	if client == nil {
		return errors.New("unable to get redis client")
	}

	// Delete inbox and outbox
	if err := client.Del(ctx, inboxKey, outboxKey).Err(); err != nil {
		return fmt.Errorf("failed to clear inbox and outbox: %w", err)
	}

	// 2. Calculate start time
	since := time.Now().AddDate(0, 0, -sinceDays)

	// 3. Rebuild outbox - get events generated by the user
	userEvents, err := s.rebuildUserOutbox(ctx, userID, since)
	if err != nil {
		return fmt.Errorf("failed to rebuild outbox: %w", err)
	}

	// 4. Rebuild inbox - get events from followed users
	if err := s.rebuildUserInbox(ctx, userID, since, userEvents); err != nil {
		return fmt.Errorf("failed to rebuild inbox: %w", err)
	}

	return nil
}

// rebuildUserOutbox rebuilds user's outbox
func (s *FeedService) rebuildUserOutbox(ctx context.Context, userID int64, since time.Time) (map[int64]bool, error) {
	offset := 0
	limit := 100
	processedEvents := make(map[int64]bool)

	for {
		// Get user's feed events
		events, err := s.feedRepo.GetFeedEventsSince(ctx, since, offset, limit)
		if err != nil {
			return nil, err
		}

		// Exit if no more events
		if len(events) == 0 {
			break
		}

		// Process events
		for _, event := range events {
			// Only process events from this user
			if event.UserID != userID {
				continue
			}

			// Record processed event ID
			processedEvents[event.ID] = true

			// Generate feed item from event and add to outbox
			feedItem, err := s.createFeedItemFromEvent(event)
			if err != nil {
				// Log error but continue processing
				fmt.Printf("failed to create feed item from event (ID:%d): %v\n", event.ID, err)
				continue
			}

			// Add to outbox
			if err := s.feedRepo.AddToOutbox(ctx, userID, feedItem); err != nil {
				// Log error but continue processing
				fmt.Printf("failed to add to outbox (ID:%d): %v\n", event.ID, err)
			}
		}

		// Update offset
		offset += len(events)

		// Break if fewer events than limit
		if len(events) < limit {
			break
		}
	}

	return processedEvents, nil
}

// rebuildUserInbox rebuilds user's inbox
func (s *FeedService) rebuildUserInbox(ctx context.Context, userID int64, since time.Time, excludeEvents map[int64]bool) error {
	// 1. Get user's followees
	followees, err := s.followRepo.GetFolloweeList(ctx, userID, 0, 1000) // Assume max 1000 followees
	if err != nil {
		return err
	}

	// Get all big V users (users with followers above threshold)
	var bigVIDs []int64
	for _, followee := range followees {
		stats, err := s.followRepo.GetStatistics(ctx, followee.Followee)
		if err != nil {
			continue
		}

		// Check if big V (pull model for big V)
		if stats.Followers > s.bigVThreshold {
			bigVIDs = append(bigVIDs, followee.Followee)
			continue
		}

		// 2. Get all events since start time for each non-big V followee
		offset := 0
		limit := 100

		for {
			// Get feed events for this followee
			events, err := s.feedRepo.GetFeedEventsSince(ctx, since, offset, limit)
			if err != nil {
				// Log error but continue with next followee
				fmt.Printf("failed to get feed events for user %d: %v\n", followee.Followee, err)
				break
			}

			// If no more events, process next followee
			if len(events) == 0 {
				break
			}

			// Process events
			for _, event := range events {
				// Skip already processed events (avoid duplicates)
				if excludeEvents[event.ID] {
					continue
				}

				// Only process events from this followee
				if event.UserID != followee.Followee {
					continue
				}

				// Generate FeedItem from event and add to inbox
				feedItem, err := s.createFeedItemFromEvent(event)
				if err != nil {
					// Log error but continue processing
					fmt.Printf("failed to create feed item from event (ID:%d): %v\n", event.ID, err)
					continue
				}

				// Add to inbox
				if err := s.feedRepo.AddToInbox(ctx, userID, feedItem); err != nil {
					// Log error but continue processing
					fmt.Printf("failed to add to inbox (ID:%d): %v\n", event.ID, err)
				}
			}

			// Update offset
			offset += len(events)

			// If fewer events than limit, no more events exist
			if len(events) < limit {
				break
			}
		}
	}

	// 3. For big V users, only get their latest 10 feed items (pull model)
	for _, bigVID := range bigVIDs {
		items, err := s.feedRepo.GetOutboxForUser(ctx, bigVID, 0, 10)
		if err != nil {
			// Log error but continue processing
			fmt.Printf("failed to get outbox for user %d: %v\n", bigVID, err)
			continue
		}

		// Add to current user's inbox
		for _, item := range items {
			if err := s.feedRepo.AddToInbox(ctx, userID, item); err != nil {
				// Log error but continue processing
				fmt.Printf("failed to add to inbox: %v\n", err)
			}
		}
	}

	return nil
}

// createFeedItemFromEvent creates a feed item from an event
func (s *FeedService) createFeedItemFromEvent(event domain.FeedEvent) (domain.UserFeedItem, error) {
	var itemType string
	var itemID int64

	switch event.EventType {
	case "article_published":
		itemType = "article"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("invalid article ID")
		}

	case "article_liked":
		itemType = "like"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("invalid article ID")
		}

	case "user_followed":
		itemType = "follow"
		if id, ok := event.Content["followee_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("invalid followee ID")
		}

	case "article_commented":
		itemType = "comment"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("invalid article ID")
		}

	case "article_collected":
		itemType = "collect"
		if id, ok := event.Content["article_id"].(float64); ok {
			itemID = int64(id)
		} else {
			return domain.UserFeedItem{}, fmt.Errorf("Invalid article ID")
		}

	default:
		return domain.UserFeedItem{}, fmt.Errorf("Unsupported event type: %s", event.EventType)
	}

	return domain.NewUserFeedItem(itemType, itemID, event.UserID, event.CreatedAt, event.Content)
}

// CommentArticle generates feed event when commenting on an article
func (s *FeedService) CommentArticle(ctx context.Context, userID, articleID, authorID, commentID int64, commentContent string) error {
	return s.feedProd.ProduceArticleCommentedEvent(ctx, userID, articleID, authorID, commentID, commentContent)
}

// PublishArticle publishes an article to feed
func (s *FeedService) PublishArticle(ctx context.Context, userID, articleID int64, title string) error {
	return s.feedProd.ProduceArticlePublishedEvent(ctx, userID, articleID, title)
}

// LikeArticle generates feed event when liking an article
func (s *FeedService) LikeArticle(ctx context.Context, userID, articleID, authorID int64) error {
	return s.feedProd.ProduceArticleLikedEvent(ctx, userID, articleID, authorID)
}

// FollowUser generates feed event when following a user
func (s *FeedService) FollowUser(ctx context.Context, followerID, followeeID int64) error {
	return s.feedProd.ProduceUserFollowedEvent(ctx, followerID, followeeID)
}
