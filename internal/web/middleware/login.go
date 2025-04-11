package middleware

import (
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// Use Builder Pattern to create a middleware
// Builder Pattern is a creational design pattern that provides a flexible solution to various object creation problems in object-oriented programming.
// It is a design pattern that allows for the step-by-step creation of complex objects.
// For example, if we want to add a new feature to the middleware, we can do so without changing the existing code.
// e.g. NewLoginMiddlewareBuilder().SetFeatureX(true).Build()
// e.g. NewLoginMiddlewareBuilder().IgnorePaths("/users/login").Build()

type LoginMiddlewareBuilder struct {
	paths []string
}

func NewLoginMiddlewareBuilder() *LoginMiddlewareBuilder {
	return &LoginMiddlewareBuilder{}
}

// IgnorePaths sets the paths to ignore for the middleware
func (b *LoginMiddlewareBuilder) IgnorePaths(paths ...string) *LoginMiddlewareBuilder {
	b.paths = paths
	return b
}

// contains checks if a path is in the list of ignored paths
func contains(paths []string, path string) bool {
	for _, p := range paths {
		if p == path {
			return true
		}
	}
	return false
}

// Build creates a new instance of LoginMiddlewareBuilder
func (b *LoginMiddlewareBuilder) Build() gin.HandlerFunc {
	return func(c *gin.Context) {
		if contains(b.paths, c.Request.URL.Path) {
			c.Next()
			return
		}

		session := sessions.Default(c)
		userID := session.Get("userID")

		if userID == nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// Set userID in the context for later use
		c.Set("userID", userID)

		now := time.Now().UnixMilli()
		updateTime := session.Get("updateTime")

		// The first time the session is created, set the updateTime
		if updateTime == nil {
			session.Set("updateTime", now)
			session.Set("userID", userID)
			session.Options(sessions.Options{
				MaxAge: 60 * 1000, // Session expiration time in seconds
			})
			if err := session.Save(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session"})
				c.Abort()
				return
			}
			c.Next()
			return
		}

		// Check if updateTime is an int64
		updateTimeInt, ok := updateTime.(int64)
		if !ok {
			session.Set("updateTime", now)
			session.Set("userID", userID)
			if err := session.Save(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session"})
				c.Abort()
				return
			}
			c.Next()
			return
		}

		// Check if the session is expired
		if now-updateTimeInt > 60*1000 {
			session.Set("updateTime", now)
			session.Set("userID", userID)
			if err := session.Save(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session"})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
