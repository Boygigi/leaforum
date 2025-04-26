package web

import (
	"fmt"
	"net/http"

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
}

// Edit handles the article edit request
func (a *ArticleHandler) Edit(c *gin.Context) {
	type Request struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}

	var req Request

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

	id, err := a.svc.Save(c, domain.Article{
		Title:   req.Title,
		Content: req.Content,
		Author: domain.Author{
			ID: userID.(int64),
		},
	})

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to save article"})
		return
	}
	c.JSON(200, gin.H{
		"message": "Article saved successfully",
		"id":      id,
	})
}
