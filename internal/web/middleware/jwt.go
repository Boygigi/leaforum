package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/inannan423/leaforum/internal/web"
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
		if contains(b.paths, c.Request.URL.Path) {
			c.Next()
			return
		}

		tokenHeader := c.GetHeader("Authorization")

		if tokenHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token is required"})
			c.Abort()
			return
		}

		tokenString := tokenHeader[len("Bearer "):]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Validate the algorithm
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, http.ErrNotSupported
			}
			// Return the secret key for validation
			return []byte("sqTrBn9qzW5zxK18fQhOS1cfKOt1HtgR"), nil
		})
		if err != nil {
			fmt.Println("Error parsing token:", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization token"})
			c.Abort()
			return
		}
		var claims web.UserClaims
		// token.Valid is true if the token is valid including expiration
		if claims, ok := token.Claims.(web.UserClaims); ok && token.Valid {
			// Set userID in the context for later use
			c.Set("userID", claims.UserID)
			c.Set("claims", claims)
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization token"})
			c.Abort()
			return
		}

		now := time.Now()
		// Check if the token is expired, if so, prolong the expiration time
		if claims.ExpiresAt.Time.Sub(now) < 60*time.Second {
			// Prolong the expiration time of the token
			claims.ExpiresAt = jwt.NewNumericDate(claims.ExpiresAt.Time.Add(24 * time.Hour))
			tokenString, err = token.SignedString([]byte("sqTrBn9qzW5zxK18fQhOS1cfKOt1HtgR"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate new token"})
				c.Abort()
				return
			}
			c.Header("x-jwt-token", tokenString)
		}

		c.Next()
	}
}
