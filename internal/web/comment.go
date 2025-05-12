package web

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/service"
)

// Result is the unified response structure
type Result struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg,omitempty"`
	Data interface{} `json:"data,omitempty"`
}

// CommentHandler is the comment handler
type CommentHandler struct {
	svc service.CommentService
}

// NewCommentHandler creates a comment handler
func NewCommentHandler(svc service.CommentService) *CommentHandler {
	return &CommentHandler{
		svc: svc,
	}
}

// RegisterRoutes registers routes
func (h *CommentHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/comments")
	g.POST("", h.CreateComment)
	g.DELETE("/:id", h.DeleteComment)
	g.GET("/articles/:articleId", h.GetArticleComments)
	g.GET("/:id/children", h.GetChildrenComments)
	g.GET("/hot/articles/:articleId", h.GetHotComments)
}

// CreateCommentReq is the request for creating a comment
type CreateCommentReq struct {
	Content  string `json:"content" binding:"required"`
	ParentID int64  `json:"parent_id"` // Optional, parent comment ID, 0 means root comment
	Biz      string `json:"biz" binding:"required"`
	BizID    int64  `json:"biz_id" binding:"required"`
}

// CreateComment creates a comment
func (h *CommentHandler) CreateComment(ctx *gin.Context) {
	// Get current user
	claims := ctx.MustGet("claims").(*UserClaims)

	var req CreateCommentReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid parameters",
		})
		return
	}

	// Get user information
	userName := "User" + strconv.FormatInt(claims.UserID, 10) // Simple handling, should get from user service in practice

	// Construct domain model
	comment := domain.Comment{
		Content:   req.Content,
		UserID:    claims.UserID,
		UserName:  userName,
		Biz:       req.Biz,
		BizID:     req.BizID,
		ParentID:  req.ParentID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Create comment
	id, err := h.svc.CreateComment(ctx, comment)
	if err != nil {
		if errors.Is(err, service.ErrInvalidComment) {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "comment content cannot be empty",
			})
			return
		}
		if errors.Is(err, service.ErrCommentNotFound) {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "parent comment not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "internal server error",
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Data: id,
	})
}

// DeleteComment deletes a comment
func (h *CommentHandler) DeleteComment(ctx *gin.Context) {
	// Get current user
	claims := ctx.MustGet("claims").(*UserClaims)

	// Get comment ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid comment id",
		})
		return
	}

	// Delete comment
	err = h.svc.DeleteComment(ctx, id, claims.UserID)
	if err != nil {
		if errors.Is(err, service.ErrCommentNotFound) {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "comment not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "internal server error",
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Data: id,
	})
}

// CommentResp is the comment response
type CommentResp struct {
	ID        int64         `json:"id"`
	Content   string        `json:"content"`
	UserID    int64         `json:"user_id"`
	UserName  string        `json:"user_name"`
	ParentID  int64         `json:"parent_id,omitempty"`
	RootID    int64         `json:"root_id,omitempty"`
	CreatedAt int64         `json:"created_at"`
	Children  []CommentResp `json:"children,omitempty"`
}

// GetArticleComments gets article comments
func (h *CommentHandler) GetArticleComments(ctx *gin.Context) {
	// Get article ID
	articleIdStr := ctx.Param("articleId")
	articleId, err := strconv.ParseInt(articleIdStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid article id",
		})
		return
	}

	// Get pagination parameters
	minIDStr := ctx.Query("min_id")
	var minID int64 = 0
	if minIDStr != "" {
		minID, err = strconv.ParseInt(minIDStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "invalid min_id",
			})
			return
		}
	}

	limitStr := ctx.Query("limit")
	var limit int = 20
	if limitStr != "" {
		limit64, err := strconv.ParseInt(limitStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "invalid limit",
			})
			return
		}
		limit = int(limit64)
	}

	// Get comment list
	comments, err := h.svc.GetComments(ctx, "article", articleId, minID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "internal server error",
		})
		return
	}

	// Convert to response format
	resp := make([]CommentResp, 0, len(comments))
	for _, comment := range comments {
		commentResp := CommentResp{
			ID:        comment.ID,
			Content:   comment.Content,
			UserID:    comment.UserID,
			UserName:  comment.UserName,
			ParentID:  comment.ParentID,
			RootID:    comment.RootID,
			CreatedAt: comment.CreatedAt.Unix(),
		}

		// Handle child comments
		if len(comment.Children) > 0 {
			children := make([]CommentResp, 0, len(comment.Children))
			for _, child := range comment.Children {
				children = append(children, CommentResp{
					ID:        child.ID,
					Content:   child.Content,
					UserID:    child.UserID,
					UserName:  child.UserName,
					ParentID:  child.ParentID,
					RootID:    child.RootID,
					CreatedAt: child.CreatedAt.Unix(),
				})
			}
			commentResp.Children = children
		}

		resp = append(resp, commentResp)
	}

	ctx.JSON(http.StatusOK, Result{
		Data: resp,
	})
}

// GetChildrenComments gets child comments
func (h *CommentHandler) GetChildrenComments(ctx *gin.Context) {
	// Get comment ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid comment id",
		})
		return
	}

	// Get pagination parameters
	minIDStr := ctx.Query("min_id")
	var minID int64 = 0
	if minIDStr != "" {
		minID, err = strconv.ParseInt(minIDStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "invalid min_id",
			})
			return
		}
	}

	limitStr := ctx.Query("limit")
	var limit int = 20
	if limitStr != "" {
		limit64, err := strconv.ParseInt(limitStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "invalid limit",
			})
			return
		}
		limit = int(limit64)
	}

	// Get child comment list
	comments, err := h.svc.GetChildrenComments(ctx, id, minID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "internal server error",
		})
		return
	}

	// Convert to response format
	resp := make([]CommentResp, 0, len(comments))
	for _, comment := range comments {
		resp = append(resp, CommentResp{
			ID:        comment.ID,
			Content:   comment.Content,
			UserID:    comment.UserID,
			UserName:  comment.UserName,
			ParentID:  comment.ParentID,
			RootID:    comment.RootID,
			CreatedAt: comment.CreatedAt.Unix(),
		})
	}

	ctx.JSON(http.StatusOK, Result{
		Data: resp,
	})
}

// GetHotComments gets hot comments
func (h *CommentHandler) GetHotComments(ctx *gin.Context) {
	// Get article ID
	articleIdStr := ctx.Param("articleId")
	articleId, err := strconv.ParseInt(articleIdStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid article id",
		})
		return
	}

	// Get hot comments
	comments, err := h.svc.GetHotComments(ctx, "article", articleId, 3)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "internal server error",
		})
		return
	}

	// Convert to response format
	resp := make([]CommentResp, 0, len(comments))
	for _, comment := range comments {
		commentResp := CommentResp{
			ID:        comment.ID,
			Content:   comment.Content,
			UserID:    comment.UserID,
			UserName:  comment.UserName,
			ParentID:  comment.ParentID,
			RootID:    comment.RootID,
			CreatedAt: comment.CreatedAt.Unix(),
		}

		// Handle child comments
		if len(comment.Children) > 0 {
			children := make([]CommentResp, 0, len(comment.Children))
			for _, child := range comment.Children {
				children = append(children, CommentResp{
					ID:        child.ID,
					Content:   child.Content,
					UserID:    child.UserID,
					UserName:  child.UserName,
					ParentID:  child.ParentID,
					RootID:    child.RootID,
					CreatedAt: child.CreatedAt.Unix(),
				})
			}
			commentResp.Children = children
		}

		resp = append(resp, commentResp)
	}

	ctx.JSON(http.StatusOK, Result{
		Data: resp,
	})
}
