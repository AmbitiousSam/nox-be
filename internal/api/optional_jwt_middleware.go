package api

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// OptionalJWTAuthMiddleware creates a middleware that validates JWT tokens if present,
// but allows requests without authentication
func OptionalJWTAuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// No authentication provided, continue without user context
			c.Next()
			return
		}

		// Check if the header format is valid
		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			// Invalid authorization format, continue without user context
			c.Next()
			return
		}

		// Extract the token
		tokenString := headerParts[1]

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Validate signing algorithm
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			// Return the key used to sign the token
			return []byte(secret), nil
		})

		if err != nil {
			// Invalid token, continue without user context
			c.Next()
			return
		}

		// Check if token is valid
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// Extract user information from token claims
			userIDStr, ok := claims["sub"].(string)
			if !ok {
				// Missing user ID in token, continue without user context
				c.Next()
				return
			}

			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				// Invalid user ID in token, continue without user context
				c.Next()
				return
			}

			username, _ := claims["username"].(string)
			email, _ := claims["email"].(string)

			// Extract roles if present
			var roles []string
			if rolesInterface, ok := claims["roles"]; ok {
				if rolesArray, ok := rolesInterface.([]interface{}); ok {
					for _, role := range rolesArray {
						if roleStr, ok := role.(string); ok {
							roles = append(roles, roleStr)
						}
					}
				}
			}

			// Store user information in context
			c.Set("userID", userID)

			// Create UserInfo object
			userInfo := &UserInfo{
				ID:       userID,
				Username: username,
				Email:    email,
				Roles:    roles,
			}
			c.Set("user", userInfo)
		}

		c.Next()
	}
}
