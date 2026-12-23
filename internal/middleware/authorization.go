package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/alive1258/commercecore/internal/common/response"
)

// RequireRole restricts access to users whose role is in allowedRoles.
func RequireRole(allowedRoles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, ok := c.Get(ContextRole).(string)
			if !ok {
				return response.Error(c, http.StatusForbidden, "Access denied")
			}
			for _, allowed := range allowedRoles {
				if role == allowed {
					return next(c)
				}
			}
			return response.Error(c, http.StatusForbidden, "Insufficient permissions")
		}
	}
}