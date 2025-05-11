//go:build wireinject

package main

import (
	"time"

	"github.com/google/wire"
	events "github.com/inannan423/leaforum/internal/events/article"
	feedevents "github.com/inannan423/leaforum/internal/events/feed"
	"github.com/inannan423/leaforum/internal/repository"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/inannan423/leaforum/internal/repository/dao/article"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/internal/web"
	"github.com/inannan423/leaforum/ioc"
)

var rankingServiceSet = wire.NewSet(repository.NewCachedRankingRepository, cache.NewRedisRankingCache, service.NewBatchRankingService, cache.NewLocalRankingCache)

var commentServiceSet = wire.NewSet(dao.NewGORMCommentDAO, cache.NewRedisCommentCache, repository.NewCachedCommentRepository, service.NewCommentService, web.NewCommentHandler)

var followServiceSet = wire.NewSet(
	dao.NewFollowRelationDAO,
	cache.NewRedisFollowCache,
	repository.NewFollowRepository,
	service.NewFollowService,
	web.NewFollowHandler,
)

var searchServiceSet = wire.NewSet(
	ioc.ElasticsearchSet,
	ioc.SearchInitializerSet,
	service.NewSearchService,
	web.NewSearchHandler,
)

var userServiceSet = wire.NewSet(
	dao.NewUserDAO,
	cache.NewUserCache,
	repository.NewUserRepository,
	service.NewUserService,
	web.NewUserHandler,
)

var articleServiceSet = wire.NewSet(
	article.NewArticleDAO,
	cache.NewRedisArticleCache,
	repository.NewCachedArticleRepository,
	service.NewArticleService,
	web.NewArticleHandler,
)

var feedServiceSet = wire.NewSet(
	dao.NewGORMFeedDAO,
	cache.NewRedisFeedCache,
	repository.NewFeedRepository,
	feedevents.NewKafkaProducer,
	service.NewFeedService,
	web.NewFeedHandler,
)

// InitApp will generate a new gin.Engine instance.
func InitApp() (*App, error) {
	wire.Build(
		ioc.InitDB,
		ioc.InitRedis,
		ioc.InitKafka,
		ioc.NewSyncProducer,
		ioc.NewConsumers,

		events.NewKafkaInteractionBatchConsumer,
		events.NewKafkaProducer,
		feedevents.NewKafkaFeedConsumer,

		provideDuration,

		rankingServiceSet,
		commentServiceSet,
		followServiceSet,
		searchServiceSet,
		userServiceSet,
		articleServiceSet,
		feedServiceSet,
		ioc.InitRankingJob,
		ioc.InitJobs,

		cache.NewCodeCache,

		dao.NewGormInteractionDAO,
		cache.NewRedisInteractionCache,
		repository.NewInteractionRepository,
		service.NewInteractionService,

		repository.NewCodeRepository,
		service.NewCodeService,
		ioc.InitSMS,
		ioc.InitOauth2WeChat,
		web.NewOAuth2WechatHandler,
		ioc.InitGin,
		ioc.InitMiddlewares,
		wire.Struct(new(App), "*"),
	)

	return new(App), nil
}

// provideDuration provides the cache expiration duration
func provideDuration() time.Duration {
	return time.Minute * 15 // 15 minutes cache expiration
}
