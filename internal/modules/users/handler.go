package users

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/alive1258/commercecore/internal/common/response"
	"github.com/alive1258/commercecore/internal/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Me godoc
// @Summary Get my profile
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.APIResponse
// @Router /users/me [get]
func (h *Handler) Me(c echo.Context) error {
	userID, _ := c.Get(middleware.ContextUserID).(string)
	u, err := h.svc.Get(c.Request().Context(), userID)
	if err != nil {
		return response.Error(c, http.StatusNotFound, "User not found")
	}
	return response.OK(c, "Profile", u)
}

// Update godoc
// @Summary Update my profile
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.APIResponse
// @Router /users/me [patch]
func (h *Handler) Update(c echo.Context) error {
	userID, _ := c.Get(middleware.ContextUserID).(string)
	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	u, err := h.svc.Update(c.Request().Context(), userID, req)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not update profile")
	}
	return response.OK(c, "Updated", u)
}

// Delete godoc
// @Summary Delete my account
// @Tags Users
// @Security BearerAuth
// @Success 204
// @Router /users/me [delete]
func (h *Handler) Delete(c echo.Context) error {
	userID, _ := c.Get(middleware.ContextUserID).(string)
	if err := h.svc.Delete(c.Request().Context(), userID); err != nil {
		return response.Error(c, http.StatusInternalServerError, "Could not delete account")
	}
	return response.NoContent(c)
}