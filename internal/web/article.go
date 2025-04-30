package web

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/service"
)

// ArticleHandler handles article-related requests
type ArticleHandler struct {
	svc service.ArticleServiceInterface
}

// NewArticleHandler creates a new ArticleHandler
func NewArticleHandler(svc service.ArticleServiceInterface) *ArticleHandler {
	return &ArticleHandler{
		svc: svc,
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

	article, err := a.svc.FindPublicArticleById(c, id)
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
	ID         int64
	Title      string
	Abstract   string
	Content    string
	AuthorID   int64
	AuthorName string
	Status     uint8
	CreatedAt  string
	UpdatedAt  string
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

	// Assume you have a service method for listing articles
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
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (a *ArticleRequest) toDomain(userID int64) domain.Article {
	return domain.Article{
		ID:      a.ID,
		Title:   a.Title,
		Content: a.Content,
		Author: domain.Author{
			ID: userID,
		},
	}
}

// toArticleVO converts a domain.Article to an ArticleVO
func toArticleVO(article domain.Article) ArticleVO {
	return ArticleVO{
		ID:         article.ID,
		Title:      article.Title,
		Content:    article.Content,
		AuthorID:   article.Author.ID,
		AuthorName: article.Author.Name,
		Status:     article.Status.ToUint8(),
		Abstract:   article.Abstract(),
		CreatedAt:  article.CreatedAt.Format(time.DateTime),
		UpdatedAt:  article.UpdatedAt.Format(time.DateTime),
	}
}
