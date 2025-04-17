package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/repository"
	"github.com/inannan423/leaforum/internal/repository/cache"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/internal/service/sms/memory"
	"github.com/inannan423/leaforum/internal/web"
	"github.com/inannan423/leaforum/internal/web/middleware"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Connect to the MySQL database (on Kubernetes, the service name is leaforum)
	db, err := gorm.Open(mysql.Open("root:root@tcp(localhost:3306)/leaforum"), &gorm.Config{})
	// db, err := gorm.Open(mysql.Open("root:root@tcp(mysql-service:3306)/leaforum"), &gorm.Config{})
	if err != nil {
		// If error occurs, panic and exit the program
		panic("failed to connect to database")
	}

	err = dao.InitTables(db)
	if err != nil {
		panic("failed to initialize database tables")
	}

	ud := dao.NewUserDAO(db)
	// Initialize the cache
	// Initialize Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		// Addr: "redis-service:6379", // Redis server address for Kubernetes
	})

	// Test Redis connection
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		panic("failed to connect to Redis: " + err.Error())
	}

	// Initialize the cache with a 15-minute expiration time
	userCache := cache.NewUserCache(redisClient, 15*time.Minute)

	codeCache := cache.NewCodeCache(redisClient)

	// // Initialize the Tencent Cloud SMS client
	// credential := common.NewCredential(
	// 	"YOUR_SECRET_ID",
	// 	"YOUR_SECRET_KEY",
	// )

	// // Create SMS client profile
	// clientProfile := profile.NewClientProfile()
	// clientProfile.HttpProfile.Endpoint = "sms.tencentcloudapi.com"

	// // Create Tencent Cloud SMS client
	// smsClient, err := tcSms.NewClient(credential, "ap-guangzhou", clientProfile)
	// if err != nil {
	// 	panic("failed to create SMS client: " + err.Error())
	// }

	// // Initialize SMS service with Tencent Cloud App ID and SMS signature
	// smsSvc := tencent.NewTencentSMSService(smsClient, "YOUR_SMS_SDK_APPID", "YOUR_SMS_SIGNATURE")

	// Use memory SMS service for testing
	smsSvc := memory.NewMemorySMSService()

	// Initialize verification code service
	codeSvc := service.NewCodeService(repository.NewCodeRepository(codeCache), smsSvc)

	repo := repository.NewUserRepository(ud, userCache)
	svc := service.NewUserService(repo)
	u := web.NewUserHandler(svc, codeSvc)

	server := gin.Default()

	server.Use(cors.New(cors.Config{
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
	}))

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
	server.Use(middleware.NewLoginJWTMiddlewareBuilder().IgnorePaths("/users/login").IgnorePaths("/users/register").IgnorePaths("/users/sms/send").Build())

	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		panic("failed to connect to Redis")
	}

	// // Set up rate limiting middleware
	// // Create a sliding window rate limiter that allows a maximum of 100 requests per minute per IP
	// limiter := ratelimit.NewRedisSlidingWindowLimiter(redisClient, time.Minute, 200)

	// // Register the rate limiting middleware
	// server.Use(func(c *gin.Context) {
	// 	// Get the client IP address as the key for rate limiting
	// 	key := c.ClientIP()
	// 	// Apply the rate limiting logic
	// 	limited, err := limiter.Limit(c.Request.Context(), key)
	// 	if err != nil {
	// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Rate limit check failed"})
	// 		c.Abort()
	// 		return
	// 	}
	// 	if limited {
	// 		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
	// 		c.Abort()
	// 		return
	// 	}
	// 	c.Next()
	// })

	// Register routes after setting up middleware
	u.RegisterUserRoutes(server)

	logo := `
                    ___           ___           ___           ___           ___           ___           ___     
                   /\__\         /\  \         /\__\         /\  \         /\  \         /\  \         /\  \    
                  /:/ _/_       /::\  \       /:/ _/_       /::\  \       /::\  \        \:\  \       |::\  \   
                 /:/ /\__\     /:/\:\  \     /:/ /\__\     /:/\:\  \     /:/\:\__\        \:\  \      |:|:\  \  
  ___     ___   /:/ /:/ _/_   /:/ /::\  \   /:/ /:/  /    /:/  \:\  \   /:/ /:/  /    ___  \:\  \   __|:|\:\  \ 
 /\  \   /\__\ /:/_/:/ /\__\ /:/_/:/\:\__\ /:/_/:/  /    /:/__/ \:\__\ /:/_/:/__/___ /\  \  \:\__\ /::::|_\:\__\
 \:\  \ /:/  / \:\/:/ /:/  / \:\/:/  \/__/ \:\/:/  /     \:\  \ /:/  / \:\/:::::/  / \:\  \ /:/  / \:\~~\  \/__/
  \:\  /:/  /   \::/_/:/  /   \::/__/       \::/__/       \:\  /:/  /   \::/~~/~~~~   \:\  /:/  /   \:\  \      
   \:\/:/  /     \:\/:/  /     \:\  \        \:\  \        \:\/:/  /     \:\~~\        \:\/:/  /     \:\  \     
    \::/  /       \::/  /       \:\__\        \:\__\        \::/  /       \:\__\        \::/  /       \:\__\    
     \/__/         \/__/         \/__/         \/__/         \/__/         \/__/         \/__/         \/__/    
`

	fmt.Println(logo)
	fmt.Println("🍂 Welcome to Leaforum 🚀")

	// Run the server on port 8080
	if err := server.Run(":8080"); err != nil {
		panic("failed to run server")
	}
}
