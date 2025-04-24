package ioc

import (
	"os"

	"github.com/inannan423/leaforum/internal/service/oauth2/wechat"
)

func InitOauth2WeChat() wechat.Service {
	appId, ok := os.LookupEnv("WECHAT_APP_ID")
	if !ok {
		panic("WECHAT_APP_ID not set")
	}

	appSecret, ok := os.LookupEnv("WECHAT_APP_SECRET")
	if !ok {
		panic("WECHAT_APP_SECRET not set")
	}

	return wechat.NewService(appId, appSecret)
}
