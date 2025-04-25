package ioc

import (
	"github.com/inannan423/leaforum/internal/service/oauth2/wechat"
	"github.com/spf13/viper"
)

func InitOauth2WeChat() wechat.Service {
	type Config struct {
		AppId     string `yaml:"app_id"`
		AppSecret string `yaml:"app_secret"`
	}

	var cfg = Config{
		// default value
		AppId:     "wx426b3015558a9601",
		AppSecret: "your_app_secret",
	}
	err := viper.UnmarshalKey("wechat", &cfg)

	if err != nil {
		panic(err)
	}

	return wechat.NewService(cfg.AppId, cfg.AppSecret)
}
