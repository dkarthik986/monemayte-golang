package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/karthik986/moneymate-go/internal/config"
	"github.com/karthik986/moneymate-go/internal/models"
	"github.com/karthik986/moneymate-go/internal/store"
)

type AuthMiddleware struct {
	cfg   config.Config
	repos store.Repositories
}

func NewAuthMiddleware(cfg config.Config, repos store.Repositories) AuthMiddleware {
	return AuthMiddleware{cfg: cfg, repos: repos}
}

func (m AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(header, "Bearer ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return m.cfg.JWTSecretBytes, nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		var session models.SessionTracking
		if err := m.repos.DB.
			Where("jwt_token = ? AND session_expiry_time > ?", tokenString, time.Now()).
			First(&session).Error; err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Set("jwtClaims", claims)
		c.Next()
	}
}
