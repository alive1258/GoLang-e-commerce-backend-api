package products

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
	"github.com/alive1258/commercecore/internal/common/pagination"
	"github.com/alive1258/commercecore/internal/common/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	pg := pagination.New(page, limit)

	var minPrice, maxPrice *float64
	if v := c.QueryParam("min_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			minPrice = &f
		}
	}
	if v := c.QueryParam("max_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			maxPrice = &f
		}
	}

	allowedSort := []string{"price", "created_at", "name"}
	sortBy := pagination.AllowedSort(c.QueryParam("sort_by"), allowedSort)

	f := ProductFilter{
		Search:    c.QueryParam("search"),
		Category:  c.QueryParam("category"),
		Brand:     c.QueryParam("brand"),
		Status:    c.QueryParam("status"),
		MinPrice:  minPrice,
		MaxPrice:  maxPrice,
		SortBy:    sortBy,
		SortOrder: c.QueryParam("sort_order"),
		Page:      pg.Page,
		Limit:     pg.Limit,
	}

	items, total, err := h.svc.List(c.Request().Context(), f)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not load products")
	}
	return response.Success(c, http.StatusOK, "Products retrieved successfully", items, pg.BuildMeta(total))
}

func (h *Handler) Get(c echo.Context) error {
	p, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "Product not found")
	}
	return response.OK(c, "Product", p)
}

func (h *Handler) GetBySlug(c echo.Context) error {
	p, err := h.svc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "Product not found")
	}
	return response.OK(c, "Product", p)
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	p, err := h.svc.Create(c.Request().Context(), req)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidInput) {
			return response.Error(c, http.StatusUnprocessableEntity, "Invalid input")
		}
		return response.Error(c, http.StatusInternalServerError, "Could not create product")
	}
	return response.Created(c, "Product created", p)
}

func (h *Handler) Update(c echo.Context) error {
	var req UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	p, err := h.svc.Update(c.Request().Context(), c.Param("id"), req)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not update product")
	}
	return response.OK(c, "Product updated", p)
}

func (h *Handler) Delete(c echo.Context) error {
	if err := h.svc.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not delete product")
	}
	return response.NoContent(c)
}

func (h *Handler) AddVariant(c echo.Context) error {
	var req CreateVariantRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	v, err := h.svc.AddVariant(c.Request().Context(), c.Param("id"), req)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not add variant")
	}
	return response.Created(c, "Variant created", v)
}

func (h *Handler) ListVariants(c echo.Context) error {
	vs, err := h.svc.ListVariants(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not load variants")
	}
	return response.OK(c, "Variants", vs)
}