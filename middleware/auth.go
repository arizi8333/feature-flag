package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const API_KEY = "secret-api-key"

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key != API_KEY {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	}
}
