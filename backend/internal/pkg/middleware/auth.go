package middleware

import (
	"net/http"
	"strings"

	"github.com/ocuris/flux"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth/usecase"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/pkg/ctx"
)

func AuthMiddleware(authUsecase usecase.AuthUsecase) flux.MiddlewareFunc {
	return func(next flux.HandlerFunc) flux.HandlerFunc {
		return func(c *flux.Context) error {
			authHeader := c.Request.Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}

			tokenString := parts[1]
			claims, err := authUsecase.ValidateToken(tokenString)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}

			userID, ok := (*claims)["user_id"].(string)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}

			// Set user_id in flux context store
			c.Set(ctx.UserIDKey, userID)

			return next(c)
		}
	}
}
