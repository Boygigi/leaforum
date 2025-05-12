package web

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/pkg/elasticsearch"
)

// SearchHandler handles search requests
type SearchHandler struct {
	svc service.SearchService
}

// NewSearchHandler creates a new SearchHandler
func NewSearchHandler(svc service.SearchService) *SearchHandler {
	return &SearchHandler{
		svc: svc,
	}
}

// RegisterRoutes registers search routes
func (h *SearchHandler) RegisterRoutes(server *gin.Engine) {
	group := server.Group("/search")
	group.GET("/users", h.SearchUsers)
	group.GET("/articles", h.SearchArticles)
	group.GET("/articles/author/:id", h.SearchArticlesByAuthor)
}

// SearchUsers searches users
func (h *SearchHandler) SearchUsers(ctx *gin.Context) {
	query := ctx.Query("query")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "search query is required",
		})
		return
	}

	// Parse pagination parameters
	page, pageSize := h.parsePagination(ctx)

	users, total, err := h.svc.SearchUsers(ctx, query, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "failed to search users: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Code: 200,
		Data: gin.H{
			"total": total,
			"users": users,
		},
	})
}

// SearchArticles searches articles
func (h *SearchHandler) SearchArticles(ctx *gin.Context) {
	query := ctx.Query("query")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "search query is required",
		})
		return
	}

	// Parse pagination parameters
	page, pageSize := h.parsePagination(ctx)

	articles, total, err := h.svc.SearchArticles(ctx, query, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "failed to search articles: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Code: 200,
		Data: gin.H{
			"total":    total,
			"articles": h.convertArticleResults(articles),
		},
	})
}

// SearchArticlesByAuthor searches articles by author
func (h *SearchHandler) SearchArticlesByAuthor(ctx *gin.Context) {
	idStr := ctx.Param("id")
	authorID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid author ID",
		})
		return
	}

	query := ctx.Query("query")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "search query is required",
		})
		return
	}

	// Parse pagination parameters
	page, pageSize := h.parsePagination(ctx)

	articles, total, err := h.svc.SearchArticlesByAuthor(ctx, query, authorID, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "failed to search articles: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Code: 200,
		Data: gin.H{
			"total":    total,
			"articles": h.convertArticleResults(articles),
		},
	})
}

// parsePagination parses pagination parameters
func (h *SearchHandler) parsePagination(ctx *gin.Context) (int, int) {
	pageStr := ctx.DefaultQuery("page", "1")
	pageSizeStr := ctx.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10 // Default page size
	}

	return page, pageSize
}

// ArticleSearchVO is the view object for article search results
type ArticleSearchVO struct {
	ID         int64               `json:"id"`
	Title      string              `json:"title"`
	Abstract   string              `json:"abstract"`
	Author     AuthorVO            `json:"author"`
	Status     string              `json:"status"`
	CreatedAt  int64               `json:"created_at"`
	UpdatedAt  int64               `json:"updated_at"`
	Highlights map[string][]string `json:"highlights"`
}

// AuthorVO is the view object for author
type AuthorVO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// convertArticleResults converts article search results to VOs
func (h *SearchHandler) convertArticleResults(articles []elasticsearch.ArticleSearchResult) []ArticleSearchVO {
	result := make([]ArticleSearchVO, 0, len(articles))

	for _, article := range articles {
		vo := ArticleSearchVO{
			ID:       article.ID,
			Title:    article.Title,
			Abstract: article.Abstract,
			Author: AuthorVO{
				ID:   article.Author.ID,
				Name: article.Author.Name,
			},
			Status:     article.Status.String(),
			CreatedAt:  article.CreatedAt.Unix(),
			UpdatedAt:  article.UpdatedAt.Unix(),
			Highlights: article.Highlights,
		}

		result = append(result, vo)
	}

	return result
}
