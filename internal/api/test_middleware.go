package api

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TestAuthMiddleware is a simplified middleware for testing that sets both user ID and UserInfo object
// NOTE: This should ONLY be used for testing and never in production!
func TestAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// For testing purposes, we'll create a fixed test user ID
		testUserID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
		
		// Set user ID directly in context (for tag handler)
		c.Set("userID", testUserID)
		
		// Set UserInfo object (for post handler)
		userInfo := &UserInfo{
			ID:       testUserID,
			Username: "testuser",
			Email:    "test@example.com",
			Roles:    []string{"user", "admin"}, // Adding admin role for testing admin-only endpoints
		}
		c.Set("user", userInfo)
		
		c.Next()
	}
}
