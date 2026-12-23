package inventory

import "github.com/labstack/echo/v4"

func RegisterRoutes(
	api *echo.Group,
	h *Handler,
	authMW echo.MiddlewareFunc,
	requireRole func(...string) echo.MiddlewareFunc,
) {
	admin := api.Group("/admin/inventory", authMW, requireRole("admin", "manager"))
	admin.GET("/:variant_id", h.Get)
	admin.POST("/adjustments", h.Adjust)
	admin.GET("/movements", h.Movements)
}