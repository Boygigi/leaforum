package ioc

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/inannan423/leaforum/internal/web"
	"github.com/inannan423/leaforum/internal/web/middleware"
	"github.com/inannan423/leaforum/pkg/ratelimit"
)

// InitGin initializes the Gin server with middleware and user routes.
func InitGin(middleware []gin.HandlerFunc, handler *web.UserHandler, oauth2WechatHandler *web.OAuth2WechatHandler, articleHandler *web.ArticleHandler, commentHandler *web.CommentHandler, followHandler *web.FollowHandler, searchHandler *web.SearchHandler, feedHandler *web.FeedHandler, uploadHandler *web.UploadHandler) *gin.Engine {
	server := gin.Default()
	server.Use(middleware...)
	handler.RegisterUserRoutes(server)
	oauth2WechatHandler.RegisterRoutes(server)
	articleHandler.RegisterRoutes(server)
	commentHandler.RegisterRoutes(server)
	followHandler.RegisterRoutes(server)
	searchHandler.RegisterRoutes(server)
	feedHandler.RegisterRoutes(server)
	uploadHandler.RegisterRoutes(server)
	return server
}

func InitMiddlewares(redisClient redis.Cmdable) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		corsMiddleware(),
		jwtMiddleware(),
		limiterMiddleware(redisClient),
	}
}

func corsMiddleware() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowCredentials: true,                                         // Allow user to send cookies
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"}, // Allow headers
		AllowOriginFunc: func(origin string) bool {
			// If the origin is localhost, allow it
			if strings.HasPrefix(origin, "http://localhost:") {
				return true
			}
			// If the origin is my domain, allow it
			return strings.Contains(origin, "jetzihan.com")
		}, // Allow origins
		ExposeHeaders: []string{"x-jwt-token"}, // Expose headers, if don't set, the browser will not be able to access the headers
		MaxAge:        300,
	})
}

func jwtMiddleware() gin.HandlerFunc {
	// UPDATE: Use the new JWT middleware instead of the session middleware
	// Set up session management, 16 is the maximum number of connections
	// tcp is the protocol, localhost:6379 is the address of the Redis server
	// "" is the password, "" is the database name, and the last two are the secret keys
	// The secret keys are used to encrypt the session data: Authentication Key、Encryption Key
	// The session data is stored in Redis, which is a key-value store
	// store, err := redis.NewStore(16, "tcp", "localhost:6379", "", "", []byte("Dg1d3KROzSj8xU38wgX4iwafeKeeoab6"), []byte("G3OU5HfQh0PR1o3gJxTL2URBySxSkhrx"))
	// if err != nil {
	// 	panic("failed to create redis store")
	// }
	// server.Use(sessions.Sessions("leaforum_sessions", store))
	// server.Use(middleware.NewLoginMiddlewareBuilder().IgnorePaths("/users/login", "/users/register").Build())
	return middleware.NewLoginJWTMiddlewareBuilder().IgnorePaths(
		"/users/login",
		"/users/login/sms",
		"/users/register",
		"/users/sms/send",
		"/oauth2/wechat/authurl",
		"/oauth2/wechat/callback",
	).Build()
}

func limiterMiddleware(redisClient redis.Cmdable) gin.HandlerFunc {
	// Set up rate limiting middleware
	// Create a sliding window rate limiter that allows a maximum of 100 requests per minute per IP
	limiter := ratelimit.NewRedisSlidingWindowLimiter(redisClient, time.Minute, 200)

	return func(c *gin.Context) {
		// Get the client IP address as the key for rate limiting
		key := c.ClientIP()
		// Apply the rate limiting logic
		limited, err := limiter.Limit(c.Request.Context(), key)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Rate limit check failed"})
			c.Abort()
			return
		}
		if limited {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			c.Abort()
			return
		}
		c.Next()
	}
}
