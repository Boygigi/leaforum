//go:build wireinject

package main

import (
	"time"

	"github.com/google/wire"
	events "github.com/inannan423/leaforum/internal/events/article"
	"github.com/inannan423/leaforum/internal/repository"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/inannan423/leaforum/internal/repository/dao/article"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/internal/web"
	"github.com/inannan423/leaforum/ioc"
)

var rankingServiceSet = wire.NewSet(repository.NewCachedRankingRepository, cache.NewRedisRankingCache, service.NewBatchRankingService, cache.NewLocalRankingCache)

// 添加评论服务依赖注入集合
var commentServiceSet = wire.NewSet(dao.NewGORMCommentDAO, cache.NewRedisCommentCache, repository.NewCachedCommentRepository, service.NewCommentService, web.NewCommentHandler)

// InitApp will generate a new gin.Engine instance.
func InitApp() *App {
	wire.Build(
		ioc.InitDB,
		ioc.InitRedis,
		ioc.InitKafka,
		ioc.NewSyncProducer,
		ioc.NewConsumers,

		events.NewKafkaInteractionBatchConsumer,
		events.NewKafkaProducer,

		dao.NewUserDAO,
		article.NewArticleDAO,
		provideDuration,

		rankingServiceSet,
		commentServiceSet, // 添加评论服务集合
		ioc.InitRankingJob,
		ioc.InitJobs,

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
		wire.Struct(new(App), "*"),
	)

	return new(App)
}

// provideDuration provides the cache expiration duration
func provideDuration() time.Duration {
	return time.Minute * 15 // 15 minutes cache expiration
}
