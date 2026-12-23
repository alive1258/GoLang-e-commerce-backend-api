package products

import "github.com/labstack/echo/v4"

func RegisterRoutes(
	api *echo.Group,
	h *Handler,
	authMW echo.MiddlewareFunc,
	requireRole func(...string) echo.MiddlewareFunc,
) {
	public := api.Group("/products")
	public.GET("", h.List)
	public.GET("/:id", h.Get)
	public.GET("/slug/:slug", h.GetBySlug)
	public.GET("/:id/variants", h.ListVariants)

	admin := api.Group("/admin/products", authMW, requireRole("admin", "manager"))
	admin.POST("", h.Create)
	admin.PATCH("/:id", h.Update)
	admin.DELETE("/:id", h.Delete)
	admin.POST("/:id/variants", h.AddVariant)
}