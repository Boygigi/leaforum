package web

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/service"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

// ArticleHandler handles article-related requests
type ArticleHandler struct {
	svc            service.ArticleServiceInterface
	interactionSvc service.InteractionServiceInterface
	biz            string
}

// NewArticleHandler creates a new ArticleHandler
func NewArticleHandler(svc service.ArticleServiceInterface, interactionSvc service.InteractionServiceInterface) *ArticleHandler {
	return &ArticleHandler{
		svc:            svc,
		interactionSvc: interactionSvc,
		biz:            "article",
	}
}

// RegisterRoutes registers the article-related routes
func (a *ArticleHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/article")
	// Edit can create and edit articles
	g.POST("/edit", a.Edit)
	// Publish publishes an article
	g.POST("/publish", a.Publish)
	// Withdraw withdraws an article
	g.POST("/withdraw", a.Withdraw)
	g.POST("/list", a.List)
	g.GET("/detail/:id", a.Detail)
	pub := g.Group("/pub")
	pub.GET("/:id", a.PubDetail)
	// Like or dislike an article
	pub.POST("/like", a.Like)
	// Collect or cancel collection
	pub.POST("/collect", a.Collect)
}

type CollectRequest struct {
	ID      int64 `json:"id"`
	Collect bool  `json:"collect"`
}

// Collect handles the collect/uncollect request
func (a *ArticleHandler) Collect(c *gin.Context) {
	var req CollectRequest

	if err := c.Bind(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	if req.ID == 0 {
		c.JSON(400, gin.H{"error": "Article ID is required"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var err error
	if req.Collect {
		err = a.interactionSvc.Collect(c, a.biz, req.ID, 0, userID.(int64))
	} else {
		err = a.interactionSvc.CancelCollect(c, a.biz, req.ID, 0, userID.(int64))
	}

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to collect/uncollect article"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Success",
	})
}

type LikeRequest struct {
	ID   int64 `json:"id"`
	Like bool  `json:"like"`
}

// Like handles the like/dislike request
func (a *ArticleHandler) Like(c *gin.Context) {
	var req LikeRequest

	if err := c.Bind(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	if req.ID == 0 {
		c.JSON(400, gin.H{"error": "Article ID is required"})
		return
	}

	// Get the user ID from the context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		// Should Log the error
		fmt.Println("User ID not found in context")
		return
	}

	// First get the current state
	interaction, err := a.interactionSvc.Get(c, a.biz, req.ID, userID.(int64))
	if err != nil {
		// If the interaction doesn't exist yet, that's fine
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(500, gin.H{"error": "Failed to get article interaction status"})
			return
		}
	}

	// Check if the current state matches the requested state
	if req.Like && interaction.Liked {
		// Already liked, just return success
		c.JSON(200, gin.H{
			"message": "Already liked",
			"liked":   true,
		})
		return
	} else if !req.Like && !interaction.Liked {
		// Already not liked, just return success
		c.JSON(200, gin.H{
			"message": "Already not liked",
			"liked":   false,
		})
		return
	}

	// States don't match, need to update
	if req.Like {
		err = a.interactionSvc.Like(c, a.biz, req.ID, userID.(int64))
	} else {
		err = a.interactionSvc.CancelLike(c, a.biz, req.ID, userID.(int64))
	}

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to like/dislike article"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Success",
		"liked":   req.Like,
	})
}

// PubDetail handles the public article detail request
func (a *ArticleHandler) PubDetail(c *gin.Context) {
	idstr := c.Param("id")

	id, err := strconv.ParseInt(idstr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid article ID"})
		return
	}

	if id == 0 {
		c.JSON(400, gin.H{"error": "Article ID is required"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		// Should Log the error
		fmt.Println("User ID not found in context")
		return
	}

	var eg errgroup.Group
	var art domain.Article

	eg.Go(func() error {
		var err error
		art, err = a.svc.FindPublicArticleById(c, id, userID.(int64))
		return err
	})

	var interaction domain.Interaction
	eg.Go(func() error {
		interaction, err = a.interactionSvc.Get(c, a.biz, id, userID.(int64))

		fmt.Println("interaction:", interaction)

		return err
	})

	err = eg.Wait()

	// Corrected error handling:
	if err != nil {
		// Check specifically for gorm.ErrRecordNotFound
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If the article or interaction wasn't found, return 404
			c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		} else {
			// For any other error, return 500
			fmt.Println("Error retrieving article details:", err) // Log the actual error
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve article"})
		}
		return // Stop processing after handling the error
	}

	c.JSON(200, gin.H{
		"article": ArticleVO{
			ID:         art.ID,
			Title:      art.Title,
			Abstract:   art.Abstract(),
			Content:    art.Content,
			ImageURLs:  art.ImageURLs,
			AuthorID:   art.Author.ID,
			AuthorName: art.Author.Name,
			Status:     art.Status.ToUint8(),
			CreatedAt:  art.CreatedAt.Format(time.DateTime),
			UpdatedAt:  art.UpdatedAt.Format(time.DateTime),

			ViewCount:    interaction.ViewCnt,
			LikeCount:    interaction.LikeCnt,
			CollectCount: interaction.CollectCnt,
			Collected:    interaction.Collected,
			Liked:        interaction.Liked,
		},
	})
}

// Detail handles the article detail request
func (a *ArticleHandler) Detail(c *gin.Context) {
	idstr := c.Param("id")

	id, err := strconv.ParseInt(idstr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid article ID"})
		return
	}

	if id == 0 {
		c.JSON(400, gin.H{"error": "Article ID is required"})
		return
	}

	// Get the user ID from the context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		// Should Log the error
		fmt.Println("User ID not found in context")
		return
	}

	article, err := a.svc.FindById(c, id, userID.(int64))
	if err != nil {
		if err.Error() == "record not found" {
			c.JSON(404, gin.H{"error": "Article not found"})
			return
		}
		c.JSON(500, gin.H{"error": "Failed to retrieve article"})
		return
	}

	c.JSON(200, gin.H{
		"article": toArticleVO(article),
	})
}

// Edit handles the article edit request
func (a *ArticleHandler) Edit(c *gin.Context) {

	var req ArticleRequest

	if err := c.Bind(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	if req.Title == "" || req.Content == "" {
		c.JSON(400, gin.H{"error": "Title and content are required"})
		return
	}

	// Get the user ID from the context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		// Should Log the error
		fmt.Println("User ID not found in context")
		return
	}

	id, err := a.svc.Save(c, req.toDomain(userID.(int64)))

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to save article"})
		return
	}
	c.JSON(200, gin.H{
		"message": "Article saved successfully",
		"id":      id,
	})
}

// Publish handles the article publish request
// It can create and publish an article
func (a *ArticleHandler) Publish(c *gin.Context) {
	var req ArticleRequest

	if err := c.Bind(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	if req.ID == 0 {
		c.JSON(400, gin.H{"error": "Article ID is required"})
		return
	}

	if req.Title == "" || req.Content == "" {
		c.JSON(400, gin.H{"error": "Title and content are required"})
		return
	}

	// Get the user ID from the context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		// Should Log the error
		fmt.Println("User ID not found in context")
		return
	}

	id, err := a.svc.Publish(c, req.toDomain(userID.(int64)))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to publish article"})
		return
	}
	c.JSON(200, gin.H{
		"message": "Article published successfully",
		"id":      id,
	})
}

// Withdraw handles the article withdrawal request
// It can withdraw an article
func (a *ArticleHandler) Withdraw(c *gin.Context) {
	type Req struct {
		ID int64 `json:"id"`
	}

	var req Req

	if err := c.Bind(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	if req.ID == 0 {
		c.JSON(400, gin.H{"error": "Article ID is required"})
		return
	}

	// Get the user ID from the context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		// Should Log the error
		fmt.Println("User ID not found in context")
		return
	}

	err := a.svc.Withdraw(c, domain.Article{
		ID:     req.ID,
		Author: domain.Author{ID: userID.(int64)},
	})

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to withdraw article"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Article withdrawn successfully",
		"id":      req.ID,
	})
}

type ListReq struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// ArticleVO represents the view object for an article at the web layer
type ArticleVO struct {
	ID           int64    `json:"id"`
	Title        string   `json:"title"`
	Abstract     string   `json:"abstract"`
	Content      string   `json:"content"`
	ImageURLs    []string `json:"image_urls"`
	AuthorID     int64    `json:"author_id"`
	AuthorName   string   `json:"author_name"`
	Status       uint8    `json:"status"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
	ViewCount    int64    `json:"view_count"`
	LikeCount    int64    `json:"like_count"`
	CollectCount int64    `json:"collect_count"`
	Collected    bool     `json:"collected"`
	Liked        bool     `json:"liked"`
}

// List handles the article list request
func (a *ArticleHandler) List(c *gin.Context) {
	var req ListReq

	if err := c.Bind(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	// Set default values if needed
	if req.Limit <= 0 {
		req.Limit = 10 // default limit
	}

	// Get the user ID from the context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		// Should Log the error
		fmt.Println("User ID not found in context")
		return
	}

	articles, err := a.svc.List(c, req.Offset, req.Limit, userID.(int64))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve articles"})
		return
	}

	// Convert articles to ArticleVO
	articleVOs := make([]ArticleVO, 0, len(articles))
	for _, article := range articles {
		articleVOs = append(articleVOs, toArticleVO(article))
	}

	c.JSON(200, gin.H{
		"articles": articleVOs,
		"count":    len(articleVOs),
	})
}

type ArticleRequest struct {
	ID        int64    `json:"id"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
	ImageURLs []string `json:"image_urls"`
}

func (a *ArticleRequest) toDomain(userID int64) domain.Article {
	return domain.Article{
		ID:        a.ID,
		Title:     a.Title,
		Content:   a.Content,
		ImageURLs: a.ImageURLs,
		Author: domain.Author{
			ID: userID,
		},
	}
}

// toArticleVO converts a domain.Article to an ArticleVO
func toArticleVO(article domain.Article) ArticleVO {
	return ArticleVO{
		ID:           article.ID,
		Title:        article.Title,
		Abstract:     article.Abstract(),
		Content:      article.Content,
		ImageURLs:    article.ImageURLs,
		AuthorID:     article.Author.ID,
		AuthorName:   article.Author.Name,
		Status:       article.Status.ToUint8(),
		CreatedAt:    article.CreatedAt.Format(time.DateTime),
		UpdatedAt:    article.UpdatedAt.Format(time.DateTime),
		ViewCount:    0,
		LikeCount:    0,
		CollectCount: 0,
	}
}
