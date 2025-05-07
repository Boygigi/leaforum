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

// Result 是统一响应结构
type Result struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg,omitempty"`
	Data interface{} `json:"data,omitempty"`
}

// CommentHandler 评论处理器
type CommentHandler struct {
	svc service.CommentService
}

// NewCommentHandler 创建评论处理器
func NewCommentHandler(svc service.CommentService) *CommentHandler {
	return &CommentHandler{
		svc: svc,
	}
}

// RegisterRoutes 注册路由
func (h *CommentHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/comments")
	g.POST("", h.CreateComment)
	g.DELETE("/:id", h.DeleteComment)
	g.GET("/articles/:articleId", h.GetArticleComments)
	g.GET("/:id/children", h.GetChildrenComments)
	g.GET("/hot/articles/:articleId", h.GetHotComments)
}

// CreateCommentReq 创建评论请求
type CreateCommentReq struct {
	Content  string `json:"content" binding:"required"`
	ParentID int64  `json:"parent_id"` // 可选，父评论ID，0表示根评论
	Biz      string `json:"biz" binding:"required"`
	BizID    int64  `json:"biz_id" binding:"required"`
}

// CreateComment 创建评论
func (h *CommentHandler) CreateComment(ctx *gin.Context) {
	// 获取当前用户
	claims := ctx.MustGet("claims").(*UserClaims)

	var req CreateCommentReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "参数错误",
		})
		return
	}

	// 获取用户信息
	userName := "用户" + strconv.FormatInt(claims.UserID, 10) // 简单处理，实际中应该从用户服务获取

	// 构造领域模型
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

	// 创建评论
	id, err := h.svc.CreateComment(ctx, comment)
	if err != nil {
		if errors.Is(err, service.ErrInvalidComment) {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "评论内容不能为空",
			})
			return
		}
		if errors.Is(err, service.ErrCommentNotFound) {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 400,
				Msg:  "父评论不存在",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "系统错误",
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Data: id,
	})
}

// DeleteComment 删除评论
func (h *CommentHandler) DeleteComment(ctx *gin.Context) {
	// 获取当前用户
	claims := ctx.MustGet("claims").(*UserClaims)

	// 获取评论ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid comment id",
		})
		return
	}

	// 删除评论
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

// CommentResp 评论响应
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

// GetArticleComments 获取文章评论
func (h *CommentHandler) GetArticleComments(ctx *gin.Context) {
	// 获取文章ID
	articleIdStr := ctx.Param("articleId")
	articleId, err := strconv.ParseInt(articleIdStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid article id",
		})
		return
	}

	// 获取分页参数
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

	// 获取评论列表
	comments, err := h.svc.GetComments(ctx, "article", articleId, minID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "系统错误",
		})
		return
	}

	// 转换为响应格式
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

		// 处理子评论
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

// GetChildrenComments 获取子评论
func (h *CommentHandler) GetChildrenComments(ctx *gin.Context) {
	// 获取评论ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid comment id",
		})
		return
	}

	// 获取分页参数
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

	// 获取子评论列表
	comments, err := h.svc.GetChildrenComments(ctx, id, minID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "internal server error",
		})
		return
	}

	// 转换为响应格式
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

// GetHotComments 获取热门评论
func (h *CommentHandler) GetHotComments(ctx *gin.Context) {
	// 获取文章ID
	articleIdStr := ctx.Param("articleId")
	articleId, err := strconv.ParseInt(articleIdStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 400,
			Msg:  "invalid article id",
		})
		return
	}

	// 获取热门评论
	comments, err := h.svc.GetHotComments(ctx, "article", articleId, 3)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "internal server error",
		})
		return
	}

	// 转换为响应格式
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

		// 处理子评论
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
