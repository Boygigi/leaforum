package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/inannan423/leaforum/internal/web"
	"github.com/spf13/viper"
)

// Use Builder Pattern to create a middleware
// Builder Pattern is a creational design pattern that provides a flexible solution to various object creation problems in object-oriented programming.
// It is a design pattern that allows for the step-by-step creation of complex objects.
// For example, if we want to add a new feature to the middleware, we can do so without changing the existing code.
// e.g. NewLoginMiddlewareBuilder().SetFeatureX(true).Build()
// e.g. NewLoginMiddlewareBuilder().IgnorePaths("/users/login").Build()

type LoginJWTMiddlewareBuilder struct {
	paths []string
}

func NewLoginJWTMiddlewareBuilder() *LoginJWTMiddlewareBuilder {
	return &LoginJWTMiddlewareBuilder{}
}

// IgnorePaths sets the paths to ignore for the middleware
func (b *LoginJWTMiddlewareBuilder) IgnorePaths(paths ...string) *LoginJWTMiddlewareBuilder {
	b.paths = paths
	return b
}

// Build creates a new instance of LoginJWTMiddlewareBuilder
func (b *LoginJWTMiddlewareBuilder) Build() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println(b.paths, "=====")
		fmt.Println("Processing request for path:", c.Request.URL.Path)
		if contains(b.paths, c.Request.URL.Path) {
			fmt.Println("Skipping JWT middleware for path:", c.Request.URL.Path)
			c.Next()
			return
		}

		tokenHeader := c.GetHeader("Authorization")

		if tokenHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token is required"})
			c.Abort()
			return
		}

		// Make sure the header starts with "Bearer "
		if len(tokenHeader) < 7 || tokenHeader[:7] != "Bearer " {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must start with Bearer"})
			c.Abort()
			return
		}

		tokenString := tokenHeader[7:]

		// Use ParseWithClaims instead of Parse
		claims := &web.UserClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// Validate the algorithm
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			// Return the secret key for validation
			return []byte("sqTrBn9qzW5zxK18fQhOS1cfKOt1HtgR"), nil
		})

		if err != nil {
			fmt.Println("Error parsing token:", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization token", "details": err.Error()})
			c.Abort()
			return
		}

		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is not valid"})
			c.Abort()
			return
		}

		// Check if the user agent matches, this is an additional security measure
		// to prevent token theft and replay attacks
		if claims.UserAgent != c.Request.UserAgent() {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User agent does not match"})
			c.Abort()
			return
		}

		// Set userID in the context for later use
		c.Set("userID", claims.UserID)
		c.Set("claims", claims)

		now := time.Now()
		// Check if the token is expired, if so, prolong the expiration time
		if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Sub(now) < 60*time.Second {
			// Prolong the expiration time of the token
			newClaims := &web.UserClaims{
				UserID: claims.UserID,
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
				},
			}

			type Config struct {
				Secret string `yaml:"secret"`
			}

			cfg := Config{
				Secret: "secret", // default value
			}

			err := viper.UnmarshalKey("jwt", &cfg)
			if err != nil {
				return
			}

			newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaims)
			newTokenString, err := newToken.SignedString([]byte(cfg.Secret))

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate new token"})
				c.Abort()
				return
			}

			c.Header("x-jwt-token", newTokenString)
		}

		c.Next()
	}
}
