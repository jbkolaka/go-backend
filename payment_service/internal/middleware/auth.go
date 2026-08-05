package middleware

import (
	"net/http"
	"strings"

	"payment_service/internal/services"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authClient *services.AuthClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		userInfo, err := authClient.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token: " + err.Error()})
			c.Abort()
			return
		}

		c.Set("user_id", userInfo.ID)
		c.Set("email", userInfo.Email)
		c.Set("role", userInfo.Role)
		c.Next()
	}
}
