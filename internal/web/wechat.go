package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/internal/service/oauth2/wechat"
)

// OAuth2WechatHandler handles OAuth2 WeChat login
type OAuth2WechatHandler struct {
	svc     wechat.Service
	userSvc service.UserServiceInterface
	jwtHandler
}

func NewOAuth2WechatHandler(svc wechat.Service, userSvc service.UserServiceInterface) *OAuth2WechatHandler {
	return &OAuth2WechatHandler{
		svc:     svc,
		userSvc: userSvc,
	}
}

// AuthURL generates the authorization URL for WeChat login
func (h *OAuth2WechatHandler) AuthURL(ctx *gin.Context) {
	url, err := h.svc.AuthURL(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"auth_url": url,
	})
}

// RegisterRoutes registers the routes for WeChat OAuth2
func (h *OAuth2WechatHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/oauth2/wechat/authurl", h.AuthURL)
	r.Any("/oauth2/wechat/callback", h.Callback)
}

// Callback handles the callback from WeChat after authorization
func (h *OAuth2WechatHandler) Callback(ctx *gin.Context) {
	code := ctx.Query("code")
	state := ctx.Query("state")
	info, err := h.svc.VerifyCode(ctx, code, state)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	u, err := h.userSvc.FindOrCreateUserByWeChat(ctx, info)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	tokenString, err := h.setJWTToken(u.ID, ctx)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.Header("x-jwt-token", tokenString)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "success",
		"user":    u,
	})
}
