package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/internal/service/oauth2/wechat"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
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

type WeChatPaymentHandler struct {
	handler   *notify.Handler
	nativeSvc *service.NativePaymentService
}

func NewWeChatPaymentHandler(handler *notify.Handler, nativeSvc *service.NativePaymentService) *WeChatPaymentHandler {
	return &WeChatPaymentHandler{
		handler:   handler,
		nativeSvc: nativeSvc,
	}
}

func (h *WeChatPaymentHandler) RegisterRoutes(r *gin.Engine) {
	r.Any("/pay/callback", h.HandleNative)
}

func (h *WeChatPaymentHandler) HandleNative(ctx *gin.Context) {
	txn := new(payments.Transaction)

	// 从 HTTP 请求中解析微信支付通知
	_, err := h.handler.ParseNotifyRequest(ctx.Request.Context(), ctx.Request, txn)
	if err != nil {
		// 可能有人正在伪造微信支付的回调
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = h.nativeSvc.HandleCallback(ctx, txn)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 向微信支付返回成功的通知
	ctx.JSON(http.StatusOK, gin.H{
		"message": "success",
	})
}
