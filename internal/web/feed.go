package web

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/service"
)

// FeedHandler 处理Feed相关的HTTP请求
type FeedHandler struct {
	svc service.FeedServiceInterface
}

// NewFeedHandler 创建一个新的FeedHandler
func NewFeedHandler(svc service.FeedServiceInterface) *FeedHandler {
	return &FeedHandler{
		svc: svc,
	}
}

// RegisterRoutes 注册路由
func (h *FeedHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/feeds")
	g.GET("", h.GetFeed)
	g.POST("/rebuild", h.RebuildFeed)
}

// GetFeed 获取Feed列表
func (h *FeedHandler) GetFeed(ctx *gin.Context) {
	// 从上下文中获取用户 ID
	userID := ctx.GetInt64("userID")
	if userID <= 0 {
		ctx.JSON(http.StatusUnauthorized, Result{
			Code: 401,
			Msg:  "未登录",
		})
		return
	}

	// 获取分页参数
	offset, err := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	if err != nil {
		offset = 0
	}

	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if err != nil {
		limit = 20
	}

	// 限制最大每页条数
	if limit > 100 {
		limit = 100
	}

	// 获取 Feed 流
	feeds, err := h.svc.GetUserFeed(ctx, userID, offset, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "获取 Feed 失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Code: 200,
		Msg:  "获取 Feed 成功",
		Data: feeds,
	})
}

// RebuildFeed 重建用户的Feed
func (h *FeedHandler) RebuildFeed(ctx *gin.Context) {
	// 从token中获取用户ID
	userID := ctx.GetInt64("userID")
	if userID <= 0 {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "未授权",
		})
		return
	}

	// 获取重建的天数范围
	var req struct {
		SinceDays int `json:"since_days"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}

	// 默认重建最近30天的Feed
	if req.SinceDays <= 0 {
		req.SinceDays = 30
	}

	// 限制最大天数为90天
	if req.SinceDays > 90 {
		req.SinceDays = 90
	}

	// 在后台异步执行重建任务
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		if err := h.svc.RebuildUserFeed(ctx, userID, req.SinceDays); err != nil {
			fmt.Printf("重建用户 %d 的Feed失败: %v\n", userID, err)
		}
	}()

	ctx.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "Feed重建任务已启动，请稍后刷新查看结果",
	})
}
