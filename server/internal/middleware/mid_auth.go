package middleware

import (
	"net/http"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/victoryus84/gorders/internal/config"
	"github.com/victoryus84/gorders/internal/logger"
	"go.uber.org/zap"
)

// AuthMiddleware validates JWT tokens
func AuthJWT() gin.HandlerFunc {
	cfg := config.Load() // Singleton - called once, reused

	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString = strings.TrimSpace(strings.TrimPrefix(tokenString, "Bearer "))
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token required"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil || token == nil || !token.Valid {
			logger.LogWarn("Invalid token attempt",
				zap.String("trace_id", c.GetString("trace_id")),
				zap.Error(err),
			)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		// Extract user info from claims
		if rawUserID, ok := claims["user_id"].(float64); ok && rawUserID > 0 {
			c.Set("user_id", uint(rawUserID))
		}
		if rawClientID, ok := claims["client_id"].(float64); ok && rawClientID > 0 {
			c.Set("client_id", uint(rawClientID))
		}
		if role, ok := claims["role"].(string); ok {
			c.Set("role", role)
		}

		c.Next()
	}
}
