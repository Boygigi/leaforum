package web

import (
	"fmt"
	"regexp"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/service"
)

const biz = "sms"

type UserHandlerInterface interface {
	RegisterUser(c *gin.Context)
	LoginUser(c *gin.Context)
	LoginUserJWT(c *gin.Context)
	LoginUserSMS(c *gin.Context)
	SendSMS(c *gin.Context)
	GetUserProfile(c *gin.Context)
	UpdateUserProfile(c *gin.Context)
	DeleteUser(c *gin.Context)
	DeleteUserJWT(c *gin.Context)
	LogoutUser(c *gin.Context)
	RegisterUserRoutes(server *gin.Engine)
}

// UserHandler is a struct that handles user-related requests
type UserHandler struct {
	codeSvc *service.CodeService
	svc     *service.UserService
}

// NewUserHandler creates a new UserHandler instance
func NewUserHandler(svc *service.UserService, codeSvc *service.CodeService) *UserHandler {
	return &UserHandler{svc: svc, codeSvc: codeSvc}
}

func (u *UserHandler) RegisterUserRoutes(server *gin.Engine) {
	// Register user-related routes
	users := server.Group("/users")
	users.POST("/register", u.RegisterUser)
	users.POST("/login", u.LoginUserJWT)
	users.GET("/profile", u.GetUserProfile)
	users.POST("/edit", u.UpdateUserProfile)
	users.POST("/delete", u.DeleteUserJWT)
	users.GET("/logout", u.LogoutUser)
	// Send a sms code
	users.POST("/sms/send", u.SendSMS)
	// Login sms
	users.POST("/login/sms", u.LoginUserSMS)
}

// LoginUserSMS handles user login with SMS
func (u *UserHandler) LoginUserSMS(c *gin.Context) {
	type LoginRequest struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}

	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return
	}

	// Validate phone number format
	const phoneRegexPattern = `^\+?[1-9]\d{1,14}$`
	if ok, err := regexp.MatchString(phoneRegexPattern, req.Phone); err == nil && !ok {
		c.JSON(400, gin.H{"error": "Invalid phone number format"})
		return
	}

	// Validate code format
	ok, err := u.codeSvc.Verify(c, req.Phone, req.Code, biz)
	if err != nil {
		fmt.Println("Error verifying code:", err)
		c.JSON(500, gin.H{"error": "Failed to verify code"})
		return
	}

	user, err := u.svc.FindOrCreateUserByPhone(c, req.Phone)
	if err != nil {
		fmt.Println("Error finding or creating user:", err)
		c.JSON(500, gin.H{"error": "Failed to find or create user"})
		return
	}

	token, err := u.setJWTToken(user, c)
	// If the user is created, set the JWT token
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate token"})
		return
	}

	// Set the token in the response header
	c.Header("x-jwt-token", token)

	if !ok {
		c.JSON(400, gin.H{"error": "Invalid code"})
		return
	}

	// Successful login
	c.JSON(200, gin.H{"message": "Verification successful"})
}

// SendSMS handles sending an SMS code
func (u *UserHandler) SendSMS(c *gin.Context) {

	type SendSMSRequest struct {
		Phone string `json:"phone"`
	}

	var req SendSMSRequest

	// Bind will parse the req according to the body type
	// If error occurs, it will return a 400 Bad Request
	if err := c.Bind(&req); err != nil {
		return
	}

	// Validate phone number format
	const phoneRegexPattern = `^\+?[1-9]\d{1,14}$`
	if ok, err := regexp.MatchString(phoneRegexPattern, req.Phone); err == nil && !ok {
		c.JSON(400, gin.H{"error": "Invalid phone number format"})
		return
	}

	// Send the SMS code
	err := u.codeSvc.Send(c, req.Phone, biz)
	if err != nil {
		if err == service.ErrCodeSentTooManyTimes {
			c.JSON(429, gin.H{"error": "Too many requests"})
			return
		}
		fmt.Println("Error sending SMS:", err)
		c.JSON(500, gin.H{"error": "Failed to send SMS"})
		return
	}
	c.JSON(200, gin.H{"message": "SMS code sent successfully"})
}

// RegisterUser handles user registration
func (u *UserHandler) RegisterUser(c *gin.Context) {
	type RegisterRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req RegisterRequest
	// Bind will parse the req according to the body type
	// If error occurs, it will return a 400 Bad Request
	if err := c.Bind(&req); err != nil {
		return
	}

	const emailRegexPattern = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`

	// Validate email
	if ok, err := regexp.MatchString(emailRegexPattern, req.Email); err == nil && !ok {
		c.JSON(400, gin.H{"error": "Invalid email format"})
		return
	} else if err != nil {
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}
	// Validate password length and character requirements
	if len(req.Password) < 8 || !containsUppercase(req.Password) || !containsLowercase(req.Password) || !containsDigit(req.Password) {
		c.JSON(400, gin.H{"error": "Invalid password format, must be at least 8 characters long and contain at least one uppercase letter, one lowercase letter, and one digit"})
		return
	}

	err := u.svc.RegisterUser(c, domain.User{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if err == service.ErrUserDuplicateEntry {
			c.JSON(400, gin.H{"error": "Email already exists"})
			return
		}
		c.JSON(500, gin.H{"error": "Failed to register user"})
		return
	}

	c.JSON(200, gin.H{"message": "User registered successfully"})
}

// Helper functions for password validation
func containsUppercase(s string) bool {
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			return true
		}
	}
	return false
}

func containsLowercase(s string) bool {
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			return true
		}
	}
	return false
}

func containsDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

// LoginUser handles user login
func (u *UserHandler) LoginUser(c *gin.Context) {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return
	}

	// Validate email and password
	if req.Email == "" || req.Password == "" {
		c.JSON(400, gin.H{"error": "Email and password are required"})
		return
	}

	user, err := u.svc.LoginUser(c, domain.User{
		Email:    req.Email,
		Password: req.Password,
	})
	if err == service.ErrUserInvalidEmailOrPassword {
		c.JSON(401, gin.H{"error": "Invalid email or password"})
		return
	} else if err != nil {
		c.JSON(500, gin.H{"error": "Failed to login"})
		return
	}

	// If login is successful, set session or token here
	session := sessions.Default(c)
	session.Set("userID", user.ID)
	session.Options(sessions.Options{
		MaxAge: 60 * 1000, // Session expiration time in seconds
	})
	if err := session.Save(); err != nil {
		c.JSON(500, gin.H{"error": "Failed to save session"})
		return
	}

	c.JSON(200, gin.H{"message": "Login successful"})
}

// LoginUserJWT handles user login with JWT
func (u *UserHandler) LoginUserJWT(c *gin.Context) {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return
	}

	user, err := u.svc.LoginUser(c, domain.User{
		Email:    req.Email,
		Password: req.Password,
	})
	if err == service.ErrUserInvalidEmailOrPassword {
		c.JSON(401, gin.H{"error": "Invalid email or password"})
		return
	} else if err != nil {
		c.JSON(500, gin.H{"error": "Failed to login"})
		return
	}

	tokenString, err := u.setJWTToken(user, c)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate token"})
		return
	}
	// Set the token in the response header
	c.Header("x-jwt-token", tokenString)
	c.JSON(200, gin.H{"message": "Login successful"})
}

// setJWTToken generates a JWT token for the user
func (*UserHandler) setJWTToken(user domain.User, c *gin.Context) (string, error) {
	claims := UserClaims{
		UserID:    user.ID,
		UserAgent: c.Request.UserAgent(), // User agent string for additional security
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Token expiration time
		},
	}

	// If login is successful, generate JWT token
	// Create a new JWT token with the user ID as a claim
	// The signing method is HMAC SHA256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with a secret key
	tokenString, err := token.SignedString([]byte("sqTrBn9qzW5zxK18fQhOS1cfKOt1HtgR"))
	return tokenString, err
}

// GetUserProfile retrieves user profile information
func (u *UserHandler) GetUserProfile(c *gin.Context) {
	userID := c.MustGet("userID")
	if userID == nil {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}
	user, err := u.svc.GetUserProfile(c, userID.(int64))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve user profile"})
		return
	}

	type UserProfileResponse struct {
		ID       int64  `json:"id"`
		Email    string `json:"email"`
		CreateAt int64  `json:"createAt"`
		UpdateAt int64  `json:"updateAt"`
	}

	c.JSON(200, UserProfileResponse{
		ID:       user.ID,
		Email:    user.Email,
		CreateAt: user.CreateAt,
		UpdateAt: user.UpdateAt,
	})
}

// UpdateUserProfile updates user profile information
func (u *UserHandler) UpdateUserProfile(c *gin.Context) {
	type UpdateRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return
	}

	userID := c.MustGet("userID")
	if userID == nil {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	err := u.svc.UpdateUserProfile(c, domain.User{
		ID:       userID.(int64),
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to update user profile"})
		return
	}

	c.JSON(200, gin.H{"message": "User profile updated successfully"})
}

// DeleteUser deletes a user account
func (u *UserHandler) DeleteUser(c *gin.Context) {
	userID := c.MustGet("userID")
	if userID == nil {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	err := u.svc.DeleteUser(c, userID.(int64))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete user"})
		return
	}

	session := sessions.Default(c)
	session.Delete("userID")
	if err := session.Save(); err != nil {
		c.JSON(500, gin.H{"error": "Failed to save session"})
		return
	}

	c.JSON(200, gin.H{"message": "User account deleted successfully"})
}

// DeleteUserJWT deletes a user account using JWT
func (u *UserHandler) DeleteUserJWT(c *gin.Context) {
	userID := c.MustGet("userID")
	if userID == nil {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	err := u.svc.DeleteUser(c, userID.(int64))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete user"})
		return
	}

	c.JSON(200, gin.H{"message": "User account deleted successfully"})
}

// LogoutUser handles user logout
func (u *UserHandler) LogoutUser(c *gin.Context) {
	session := sessions.Default(c)
	session.Delete("userID")
	if err := session.Save(); err != nil {
		c.JSON(500, gin.H{"error": "Failed to save session"})
		return
	}

	c.JSON(200, gin.H{"message": "Logout successful"})
}

type UserClaims struct {
	UserID    int64
	UserAgent string // User agent string, to be used for additional security
	jwt.RegisteredClaims
}
