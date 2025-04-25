package web

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

type jwtHandler struct{}

func (h jwtHandler) setJWTToken(uid int64, c *gin.Context) (string, error) {
	claims := UserClaims{
		UserID:    uid,                   // User ID
		UserAgent: c.Request.UserAgent(), // User agent string for additional security
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Token expiration time
		},
	}

	// If login is successful, generate JWT token
	// Create a new JWT token with the user ID as a claim
	// The signing method is HMAC SHA256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	type Config struct {
		Secret string `yaml:"secret"`
	}

	cfg := Config{
		Secret: "secret", // default value
	}

	err := viper.UnmarshalKey("jwt", &cfg)
	if err != nil {
		return "", err
	}

	// Sign the token with a secret key
	tokenString, err := token.SignedString([]byte(cfg.Secret))
	return tokenString, err
}
