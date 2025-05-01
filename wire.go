//go:build wireinject

package main

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/inannan423/leaforum/internal/repository"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/inannan423/leaforum/internal/repository/dao/article"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/internal/web"
	"github.com/inannan423/leaforum/ioc"
)

// InitApp will generate a new gin.Engine instance.
func InitApp() *gin.Engine {
	wire.Build(
		ioc.InitDB,
		ioc.InitRedis,
		dao.NewUserDAO,
		article.NewArticleDAO,
		provideDuration,
		cache.NewUserCache,
		cache.NewCodeCache,
		cache.NewRedisArticleCache,
		dao.NewGormInteractionDAO,
		cache.NewRedisInteractionCache,
		repository.NewInteractionRepository,
		service.NewInteractionService,
		repository.NewUserRepository,
		repository.NewCodeRepository,
		repository.NewCachedArticleRepository,
		service.NewUserService,
		service.NewCodeService,
		service.NewArticleService,
		ioc.InitSMS,
		web.NewUserHandler,
		web.NewArticleHandler,
		ioc.InitOauth2WeChat,
		web.NewOAuth2WechatHandler,
		ioc.InitGin,
		ioc.InitMiddlewares,
	)

	return new(gin.Engine)
}

// provideDuration provides the cache expiration duration
func provideDuration() time.Duration {
	return time.Minute * 15 // 15 minutes cache expiration
}
