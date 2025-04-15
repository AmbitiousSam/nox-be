package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminOnlyMiddleware creates a middleware that only allows admin users
func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by JWT middleware)
		userInfo, exists := GetUserFromContext(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		// Check if user has admin role
		if !userInfo.HasRole("admin") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}

		c.Next()
	}
}
