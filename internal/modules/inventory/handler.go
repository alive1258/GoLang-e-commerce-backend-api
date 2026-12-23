package inventory

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/alive1258/commercecore/internal/common/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Get(c echo.Context) error {
	inv, err := h.svc.Get(c.Request().Context(), c.Param("variant_id"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "Inventory not found")
	}
	return response.OK(c, "Inventory", inv)
}

func (h *Handler) Adjust(c echo.Context) error {
	var req AdjustmentRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	inv, err := h.svc.Adjust(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, http.StatusUnprocessableEntity, "Could not adjust inventory")
	}
	return response.OK(c, "Inventory adjusted", inv)
}

func (h *Handler) Movements(c echo.Context) error {
	variantID := c.QueryParam("variant_id")
	ms, err := h.svc.Movements(c.Request().Context(), variantID)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not load movements")
	}
	return response.OK(c, "Inventory movements", ms)
}