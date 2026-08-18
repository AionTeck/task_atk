package auth

import (
	"net/http"
	"strings"
	"task_atk/internal/domain"

	"github.com/gin-gonic/gin"
)

const UserIDKey = "userId"

func AuthMiddleware(service domain.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			writeUnauthorized(c, "unauthorized")
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")
		if token == header {
			writeUnauthorized(c, "unauthorized")
			return
		}

		userId, err := service.ValidateToken(token)
		if err != nil {
			writeUnauthorized(c, err.Error())
			return
		}

		c.Set(UserIDKey, userId)
		c.Next()
	}
}

func writeUnauthorized(c *gin.Context, err string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
}
