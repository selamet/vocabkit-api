package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const userIDKey = "userID"

// Auth validates the JWT and sets userID in the context.
// Full implementation added in the auth step.
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "auth not yet implemented"})
	}
}

func GetUserID(c *gin.Context) string {
	id, _ := c.Get(userIDKey)
	s, _ := id.(string)
	return s
}

func SetUserID(c *gin.Context, id string) {
	c.Set(userIDKey, id)
}

// OptionalAuth reads the JWT if present and sets userID in context,
// but does not abort if the token is missing or invalid.
// Full implementation added in the auth step.
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: parse JWT if present, set userID via SetUserID
		c.Next()
	}
}
