package middleware

import (
	"net/http"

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
		c.Set("userID", userID)
		c.Next()
	}
}
