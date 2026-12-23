package categories

import "github.com/labstack/echo/v4"

func RegisterRoutes(
	api *echo.Group,
	h *Handler,
	authMW echo.MiddlewareFunc,
	requireRole func(...string) echo.MiddlewareFunc,
) {
	public := api.Group("/categories")
	public.GET("", h.List)
	public.GET("/:id", h.Get)
	public.GET("/slug/:slug", h.GetBySlug)

	admin := api.Group("/admin/categories", authMW, requireRole("admin", "manager"))
	admin.POST("", h.Create)
	admin.PATCH("/:id", h.Update)
	admin.DELETE("/:id", h.Delete)
}