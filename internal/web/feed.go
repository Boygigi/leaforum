package web

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/service"
)

type FeedHandler struct {
	svc service.FeedServiceInterface
}

func NewFeedHandler(svc service.FeedServiceInterface) *FeedHandler {
	return &FeedHandler{
		svc: svc,
	}
}

func (h *FeedHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/feeds")

	g.GET("", h.GetUserFeed)
}

// GetUserFeed godoc
// @Summary 获取用户的 Feed 流
// @Description 获取当前用户的个性化 Feed 流
// @Tags feed
// @Accept json
// @Produce json
// @Param offset query int false "分页偏移量，默认0"
// @Param limit query int false "每页条数，默认20"
// @Success 200 {object} Result{data=[]domain.RenderedFeedItem} "成功"
// @Failure 401 {object} Result "未授权"
// @Failure 500 {object} Result "服务器错误"
// @Router /feeds [get]
func (h *FeedHandler) GetUserFeed(ctx *gin.Context) {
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
