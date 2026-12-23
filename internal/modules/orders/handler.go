package orders

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
	"github.com/alive1258/commercecore/internal/common/response"
	"github.com/alive1258/commercecore/internal/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Checkout godoc
// @Summary Place an order
// @Tags Orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body CheckoutRequest true "Checkout"
// @Success 201 {object} response.APIResponse
// @Router /checkout [post]
func (h *Handler) Checkout(c echo.Context) error {
	userID, _ := c.Get(middleware.ContextUserID).(string)
	var req CheckoutRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	order, err := h.svc.Checkout(c.Request().Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrInsufficientStock):
			return response.Error(c, http.StatusUnprocessableEntity, "Insufficient stock")
		case errors.Is(err, apperrors.ErrProductNotFound):
			return response.Error(c, http.StatusUnprocessableEntity, "Product unavailable")
		default:
			return response.Error(c, http.StatusInternalServerError, "Could not place order")
		}
	}
	return response.Created(c, "Order created", order)
}

func (h *Handler) List(c echo.Context) error {
	userID, _ := c.Get(middleware.ContextUserID).(string)
	orders, err := h.svc.ListByUser(c.Request().Context(), userID)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not load orders")
	}
	return response.OK(c, "Orders", orders)
}

func (h *Handler) Get(c echo.Context) error {
	o, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "Order not found")
	}
	return response.OK(c, "Order", o)
}