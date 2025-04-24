package wechat

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"encoding/json"

	"github.com/google/uuid"
	"github.com/inannan423/leaforum/internal/domain"
)

type Service interface {
	AuthURL(ctx context.Context) (string, error)
	VerifyCode(ctx context.Context, code string, state string) (domain.WechatInfo, error)
}

type service struct {
	appId     string
	appSecret string
	client    *http.Client
}

// NewService creates a new WeChat service instance.
func NewService(appId string, appSecret string) Service {
	return &service{
		appId:     appId,
		appSecret: appSecret,
		client:    http.DefaultClient,
	}
}

// AuthURL generates the authorization URL for WeChat login
func (s *service) AuthURL(ctx context.Context) (string, error) {
	pattern_url := "https://open.weixin.qq.com/connect/qrconnect?appid=%s&redirect_uri=%s&response_type=code&scope=snsapi_login&state=%s#wechat_redirect"
	redirect_uri := url.PathEscape("https://leaforum.jetstudio.tech/oauth2/wechat/callback")
	state := uuid.New().String()
	return fmt.Sprintf(pattern_url, s.appId, redirect_uri, state), nil
}

// VerifyCode verifies the authorization code and retrieves user information from WeChat.
func (s *service) VerifyCode(ctx context.Context, code string, state string) (domain.WechatInfo, error) {
	const targetURL = "https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code"
	target := fmt.Sprintf(targetURL, s.appId, s.appSecret, code)

	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return domain.WechatInfo{}, fmt.Errorf("failed to create request: %w", err)
	}
	// Set the context for the request
	req = req.WithContext(ctx)
	resp, err := s.client.Do(req)

	if err != nil {
		return domain.WechatInfo{}, fmt.Errorf("failed to do request: %w", err)
	}
	defer resp.Body.Close()

	var res Result

	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return domain.WechatInfo{}, fmt.Errorf("failed to decode response: %w", err)
	}

	if res.ErrCode != 0 {
		return domain.WechatInfo{}, fmt.Errorf("error from WeChat API: %s", res.ErrMsg)
	}

	return domain.WechatInfo{
		OpenID:  res.OpenId,
		UnionID: res.UnionId,
	}, nil
}

type Result struct {
	ErrCode      int64  `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
	OpenId       string `json:"openid"`
	UnionId      string `json:"unionid"`
	AccessToken  string `json:"access_token"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}
