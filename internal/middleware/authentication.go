package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/alive1258/commercecore/internal/common/response"
	"github.com/alive1258/commercecore/internal/config"
	"github.com/alive1258/commercecore/internal/modules/auth"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "user_role"
)

// Auth validates the Bearer access token and stores user_id and role in context.
func Auth(cfg config.JWTConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get(echo.HeaderAuthorization)
			if !strings.HasPrefix(header, "Bearer ") {
				return response.Error(c, http.StatusUnauthorized, "Authentication required")
			}
			token := strings.TrimPrefix(header, "Bearer ")
			claims, err := auth.ParseAccessToken(token, cfg.AccessSecret)
			if err != nil {
				return response.Error(c, http.StatusUnauthorized, "Invalid or expired token")
			}

			c.Set(ContextUserID, claims.UserID)
			c.Set(ContextRole, claims.Role)
			return next(c)
		}
	}
}