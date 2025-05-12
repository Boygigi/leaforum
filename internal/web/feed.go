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

// FeedHandler handles Feed related HTTP requests
type FeedHandler struct {
	svc service.FeedServiceInterface
}

// NewFeedHandler creates a new FeedHandler
func NewFeedHandler(svc service.FeedServiceInterface) *FeedHandler {
	return &FeedHandler{
		svc: svc,
	}
}

// RegisterRoutes registers routes
func (h *FeedHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/feeds")
	g.GET("", h.GetFeed)
	g.POST("/rebuild", h.RebuildFeed)
}

// GetFeed gets the Feed list
func (h *FeedHandler) GetFeed(ctx *gin.Context) {
	// Get user ID from context
	userID := ctx.GetInt64("userID")
	if userID <= 0 {
		ctx.JSON(http.StatusUnauthorized, Result{
			Code: 401,
			Msg:  "not logged in",
		})
		return
	}

	// Get pagination parameters
	offset, err := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	if err != nil {
		offset = 0
	}

	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if err != nil {
		limit = 20
	}

	// Limit maximum items per page
	if limit > 100 {
		limit = 100
	}

	// Get Feed stream
	feeds, err := h.svc.GetUserFeed(ctx, userID, offset, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Result{
			Code: 500,
			Msg:  "failed to get feed: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, Result{
		Code: 200,
		Msg:  "feed retrieved successfully",
		Data: feeds,
	})
}

// RebuildFeed rebuilds the user's Feed
func (h *FeedHandler) RebuildFeed(ctx *gin.Context) {
	// Get user ID from token
	userID := ctx.GetInt64("userID")
	if userID <= 0 {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "unauthorized",
		})
		return
	}

	// Get the date range for rebuilding
	var req struct {
		SinceDays int `json:"since_days"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid parameters",
		})
		return
	}

	// Default to rebuilding the last 30 days of Feed
	if req.SinceDays <= 0 {
		req.SinceDays = 30
	}

	// Limit maximum days to 90
	if req.SinceDays > 90 {
		req.SinceDays = 90
	}

	// Execute rebuild task asynchronously in the background
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		if err := h.svc.RebuildUserFeed(bgCtx, userID, req.SinceDays); err != nil {
			fmt.Printf("failed to rebuild feed for user %d: %v\n", userID, err)
		}
	}()

	ctx.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "feed rebuild task started, please refresh later to see the results",
	})
}
