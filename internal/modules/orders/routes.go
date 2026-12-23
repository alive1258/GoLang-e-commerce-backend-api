package orders

import "github.com/labstack/echo/v4"

func RegisterRoutes(
	api *echo.Group,
	h *Handler,
	authMW echo.MiddlewareFunc,
	requireRole func(...string) echo.MiddlewareFunc,
) {
	customer := api.Group("", authMW, requireRole("customer"))
	customer.POST("/checkout", h.Checkout)
	customer.GET("/orders", h.List)
	customer.GET("/orders/:id", h.Get)
}