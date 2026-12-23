package users

import (
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(api *echo.Group, h *Handler, authMW echo.MiddlewareFunc) {
	group := api.Group("/users", authMW)
	group.GET("/me", h.Me)
	group.PATCH("/me", h.Update)
	group.DELETE("/me", h.Delete)
}