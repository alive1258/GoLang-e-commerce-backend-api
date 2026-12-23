package auth

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
	"github.com/alive1258/commercecore/internal/common/response"
	"github.com/alive1258/commercecore/internal/config"
	"github.com/alive1258/commercecore/internal/middleware"
)

type Handler struct {
	svc *Service
	cfg config.JWTConfig
}

func NewHandler(svc *Service, cfg config.JWTConfig) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

// Register godoc
// @Summary Register a new customer
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body RegisterRequest true "Registration"
// @Success 201 {object} response.APIResponse
// @Router /auth/register [post]
func (h *Handler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	res, err := h.svc.Register(c.Request().Context(), req)
	if err != nil {
		if errors.Is(err, apperrors.ErrEmailExists) {
			return response.Error(c, http.StatusConflict, "Email already registered")
		}
		return response.Error(c, http.StatusInternalServerError, "Could not register")
	}
	return response.Created(c, "Registered", res)
}

// Login godoc
// @Summary Login
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body LoginRequest true "Credentials"
// @Success 200 {object} response.APIResponse
// @Router /auth/login [post]
func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	res, err := h.svc.Login(c.Request().Context(), req)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			return response.Error(c, http.StatusUnauthorized, "Invalid credentials")
		}
		return response.Error(c, http.StatusInternalServerError, "Could not login")
	}
	return response.OK(c, "Logged in", res)
}

// Refresh godoc
// @Summary Refresh access token
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body RefreshRequest true "Refresh token"
// @Success 200 {object} response.APIResponse
// @Router /auth/refresh [post]
func (h *Handler) Refresh(c echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid request")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	res, err := h.svc.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return response.Error(c, http.StatusUnauthorized, "Invalid refresh token")
	}
	return response.OK(c, "Refreshed", res)
}

// Me godoc
// @Summary Current user
// @Tags Auth
// @Security BearerAuth
// @Success 200 {object} response.APIResponse
// @Router /auth/me [get]
func (h *Handler) Me(c echo.Context) error {
	userID, _ := c.Get(middleware.ContextUserID).(string)
	u, err := h.svc.Me(c.Request().Context(), userID)
	if err != nil {
		return response.Error(c, http.StatusNotFound, "User not found")
	}
	return response.OK(c, "User", u)
}