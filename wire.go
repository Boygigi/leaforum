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

var commentServiceSet = wire.NewSet(
	dao.NewGORMCommentDAO,
	cache.NewRedisCommentCache,
	repository.NewCachedCommentRepository,
	ProvideDependentCommentService,
	web.NewCommentHandler,
)

var followServiceSet = wire.NewSet(
	dao.NewFollowRelationDAO,
	cache.NewRedisFollowCache,
	repository.NewFollowRepository,
	ProvideDependentFollowService,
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

var interactionServiceSet = wire.NewSet(
	dao.NewGormInteractionDAO,
	cache.NewRedisInteractionCache,
	repository.NewInteractionRepository,
	ProvideDependentInteractionService,
)

var ossServiceSet = wire.NewSet(
	service.NewOSSService,
	web.NewUploadHandler,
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
		ossServiceSet,
		ioc.InitRankingJob,
		ioc.InitJobs,

		cache.NewCodeCache,

		interactionServiceSet,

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

func ProvideDependentCommentService(
	repo repository.CommentRepository,
	feedProd feedevents.Producer,
	articleSvc service.ArticleServiceInterface,
) service.CommentService {
	return service.NewCommentService(repo, feedProd, articleSvc)
}

func ProvideDependentFollowService(
	repo repository.FollowRepository,
	feedProd feedevents.Producer,
) service.FollowService {
	return service.NewFollowService(repo, feedProd)
}

func ProvideDependentInteractionService(
	repo repository.InteractionRepositoryInterface,
	feedProd feedevents.Producer,
	articleSvc service.ArticleServiceInterface,
) service.InteractionServiceInterface {
	return service.NewInteractionService(repo, feedProd, articleSvc)
}
