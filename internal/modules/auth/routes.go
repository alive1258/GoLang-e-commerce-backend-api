package auth

import (
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(
	api *echo.Group,
	h *Handler,
	authMW echo.MiddlewareFunc,
	requireRole func(...string) echo.MiddlewareFunc,
) {
	group := api.Group("/auth")
	group.POST("/register", h.Register)
	group.POST("/login", h.Login)
	group.POST("/refresh", h.Refresh)
	group.GET("/me", h.Me, authMW)
}