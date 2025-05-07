package web

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/service"
)

type FollowHandler struct {
	svc service.FollowService
}

func NewFollowHandler(svc service.FollowService) *FollowHandler {
	return &FollowHandler{
		svc: svc,
	}
}

func (h *FollowHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/follow")
	g.POST("", h.Follow)
	g.DELETE("", h.CancelFollow)
	g.GET("/relation", h.GetFollowRelation)
	g.GET("/followees", h.GetFolloweeList)
	g.GET("/followers", h.GetFollowerList)
	g.GET("/statistics", h.GetFollowStatistics)
}

// Follow 关注用户
func (h *FollowHandler) Follow(ctx *gin.Context) {
	type FollowReq struct {
		Followee int64 `json:"followee"`
	}

	var req FollowReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 4,
			Msg:  "Invalid request parameters",
		})
		return
	}

	// 获取当前用户ID
	uid := ctx.GetInt64("userID")
	if uid <= 0 {
		ctx.JSON(http.StatusUnauthorized, Result{
			Code: 5,
			Msg:  "Not logged in",
		})
		return
	}

	err := h.svc.Follow(ctx, uid, req.Followee)
	if err != nil {
		ctx.JSON(http.StatusOK, Result{
			Code: 5,
			Msg:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Msg: "Successfully followed",
	})
}

// CancelFollow 取消关注
func (h *FollowHandler) CancelFollow(ctx *gin.Context) {
	type CancelFollowReq struct {
		Followee int64 `json:"followee"`
	}

	var req CancelFollowReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 4,
			Msg:  "Invalid request parameters",
		})
		return
	}

	// 获取当前用户ID
	uid := ctx.GetInt64("userID")
	if uid <= 0 {
		ctx.JSON(http.StatusUnauthorized, Result{
			Code: 5,
			Msg:  "Not logged in",
		})
		return
	}

	err := h.svc.CancelFollow(ctx, uid, req.Followee)
	if err != nil {
		ctx.JSON(http.StatusOK, Result{
			Code: 5,
			Msg:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Msg: "Successfully unfollowed",
	})
}

// GetFollowRelation 获取关注关系
func (h *FollowHandler) GetFollowRelation(ctx *gin.Context) {
	followeeStr := ctx.Query("followee")
	followee, err := strconv.ParseInt(followeeStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Result{
			Code: 4,
			Msg:  "Invalid request parameters",
		})
		return
	}

	// 获取当前用户ID
	uid := ctx.GetInt64("userID")
	if uid <= 0 {
		ctx.JSON(http.StatusUnauthorized, Result{
			Code: 5,
			Msg:  "Not logged in",
		})
		return
	}

	isFollowing, err := h.svc.GetFollowInfo(ctx, uid, followee)
	if err != nil {
		ctx.JSON(http.StatusOK, Result{
			Code: 5,
			Msg:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Data: gin.H{
			"is_following": isFollowing,
		},
	})
}

// GetFolloweeList 获取关注列表
func (h *FollowHandler) GetFolloweeList(ctx *gin.Context) {
	// 解析分页参数
	offset, limit := extractPaginationParams(ctx)

	// 获取用户ID，可以是当前用户也可以是查询的目标用户
	userIdStr := ctx.Query("user_id")
	var userId int64
	var err error
	if userIdStr == "" {
		userId = ctx.GetInt64("userID")
		if userId <= 0 {
			ctx.JSON(http.StatusUnauthorized, Result{
				Code: 5,
				Msg:  "Not logged in",
			})
			return
		}
	} else {
		userId, err = strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 4,
				Msg:  "Invalid request parameters",
			})
			return
		}
	}

	// 获取关注列表
	followees, err := h.svc.GetFolloweeList(ctx, userId, offset, limit)
	if err != nil {
		ctx.JSON(http.StatusOK, Result{
			Code: 5,
			Msg:  err.Error(),
		})
		return
	}

	// 返回结果
	ctx.JSON(http.StatusOK, Result{
		Data: followees,
	})
}

// GetFollowerList 获取粉丝列表
func (h *FollowHandler) GetFollowerList(ctx *gin.Context) {
	// 解析分页参数
	offset, limit := extractPaginationParams(ctx)

	// 获取用户ID，可以是当前用户也可以是查询的目标用户
	userIdStr := ctx.Query("user_id")
	var userId int64
	var err error
	if userIdStr == "" {
		userId = ctx.GetInt64("userID")
		if userId <= 0 {
			ctx.JSON(http.StatusUnauthorized, Result{
				Code: 5,
				Msg:  "Not logged in",
			})
			return
		}
	} else {
		userId, err = strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 4,
				Msg:  "Invalid request parameters",
			})
			return
		}
	}

	// 获取粉丝列表
	followers, err := h.svc.GetFollowerList(ctx, userId, offset, limit)
	if err != nil {
		ctx.JSON(http.StatusOK, Result{
			Code: 5,
			Msg:  err.Error(),
		})
		return
	}

	// 返回结果
	ctx.JSON(http.StatusOK, Result{
		Data: followers,
	})
}

// GetFollowStatistics 获取关注统计数据
func (h *FollowHandler) GetFollowStatistics(ctx *gin.Context) {
	// 获取用户ID，可以是当前用户也可以是查询的目标用户
	userIdStr := ctx.Query("user_id")
	var userId int64
	var err error
	if userIdStr == "" {
		userId = ctx.GetInt64("userID")
		if userId <= 0 {
			ctx.JSON(http.StatusUnauthorized, Result{
				Code: 5,
				Msg:  "Not logged in",
			})
			return
		}
	} else {
		userId, err = strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, Result{
				Code: 4,
				Msg:  "Invalid request parameters",
			})
			return
		}
	}

	// 获取统计数据
	statistics, err := h.svc.GetFollowStatistics(ctx, userId)
	if err != nil {
		ctx.JSON(http.StatusOK, Result{
			Code: 5,
			Msg:  err.Error(),
		})
		return
	}

	// 返回结果
	ctx.JSON(http.StatusOK, Result{
		Data: statistics,
	})
}

// 辅助函数：提取分页参数
func extractPaginationParams(ctx *gin.Context) (int64, int64) {
	pageStr := ctx.Query("page")
	pageSizeStr := ctx.Query("page_size")

	var page int64 = 1
	var pageSize int64 = 10

	if pageStr != "" {
		parsedPage, err := strconv.ParseInt(pageStr, 10, 64)
		if err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}

	if pageSizeStr != "" {
		parsedPageSize, err := strconv.ParseInt(pageSizeStr, 10, 64)
		if err == nil && parsedPageSize > 0 {
			pageSize = parsedPageSize
			if pageSize > 100 {
				pageSize = 100
			}
		}
	}

	offset := (page - 1) * pageSize
	return offset, pageSize
}
