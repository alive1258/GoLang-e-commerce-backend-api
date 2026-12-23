package categories

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
	"github.com/alive1258/commercecore/internal/common/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c echo.Context) error {
	items, err := h.svc.List(c.Request().Context())
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not load categories")
	}
	return response.OK(c, "Categories", items)
}

func (h *Handler) Get(c echo.Context) error {
	item, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "Category not found")
	}
	return response.OK(c, "Category", item)
}

func (h *Handler) GetBySlug(c echo.Context) error {
	item, err := h.svc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "Category not found")
	}
	return response.OK(c, "Category", item)
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	item, err := h.svc.Create(c.Request().Context(), req)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidInput) {
			return response.Error(c, http.StatusUnprocessableEntity, "Invalid input")
		}
		return response.Error(c, http.StatusInternalServerError, "Could not create category")
	}
	return response.Created(c, "Category created", item)
}

func (h *Handler) Update(c echo.Context) error {
	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	item, err := h.svc.Update(c.Request().Context(), c.Param("id"), req)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not update category")
	}
	return response.OK(c, "Category updated", item)
}

func (h *Handler) Delete(c echo.Context) error {
	if err := h.svc.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not delete category")
	}
	return response.NoContent(c)
}