package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/noxtag/post-service/internal/config"
)

// UserInfo represents the user information from the auth service
type UserInfo struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	Roles    []string  `json:"roles,omitempty"`
}

// AuthMiddleware validates the authentication token and sets the user in the context
func AuthMiddleware(cfg *config.AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			return
		}

		// Check if the header has the Bearer prefix
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			return
		}

		token := parts[1]

		// Call the user service to validate the token and get user info
		userInfo, err := validateToken(cfg.UserServiceURL, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("Invalid token: %v", err)})
			return
		}

		// Set user info in context
		c.Set("user", userInfo)
		c.Next()
	}
}

// OptionalAuthMiddleware tries to validate the token but doesn't abort if it fails
func OptionalAuthMiddleware(cfg *config.AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		// Check if the header has the Bearer prefix
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		token := parts[1]

		// Call the user service to validate the token and get user info
		userInfo, err := validateToken(cfg.UserServiceURL, token)
		if err != nil {
			c.Next()
			return
		}

		// Set user info in context
		c.Set("user", userInfo)
		c.Next()
	}
}

// validateToken calls the user service to validate the token and get user info
func validateToken(_ string, token string) (*UserInfo, error) {
	// In a real implementation, this would call the user service API
	// For now, we'll simulate it for development purposes

	// TODO: Replace with actual HTTP call to user service
	// Example:
	// req, err := http.NewRequest("GET", userServiceURL+"/validate", nil)
	// if err != nil {
	//     return nil, err
	// }
	// req.Header.Set("Authorization", "Bearer "+token)
	// client := &http.Client{}
	// resp, err := client.Do(req)
	// if err != nil {
	//     return nil, err
	// }
	// defer resp.Body.Close()
	// if resp.StatusCode != http.StatusOK {
	//     return nil, errors.New("invalid token")
	// }
	// var userInfo UserInfo
	// if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
	//     return nil, err
	// }
	// return &userInfo, nil

	// Simulated validation for development
	if token == "invalid" {
		return nil, errors.New("invalid token")
	}

	// Parse the token as UUID for simulation purposes
	userID, err := uuid.Parse(token)
	if err != nil {
		// For testing, use a fixed UUID if token is not a valid UUID
		userID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	}

	return &UserInfo{
		ID:       userID,
		Username: "testuser",
		Email:    "test@example.com",
	}, nil
}

// GetUserFromContext gets the user info from the context
func GetUserFromContext(c *gin.Context) (*UserInfo, bool) {
	user, exists := c.Get("user")
	if !exists {
		return nil, false
	}

	userInfo, ok := user.(*UserInfo)
	return userInfo, ok
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// RespondWithError responds with an error message
func RespondWithError(c *gin.Context, code int, message string) {
	c.JSON(code, ErrorResponse{Error: message})
}

// RequestLogger logs the request details
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Log request details
		fmt.Printf("[%s] %s %s\n", c.Request.Method, c.Request.URL.Path, c.ClientIP())
		c.Next()
	}
}

// CORSMiddleware handles CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
