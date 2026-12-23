package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func Success(c echo.Context, status int, message string, data interface{}, meta interface{}) error {
	return c.JSON(status, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func OK(c echo.Context, message string, data interface{}) error {
	return Success(c, http.StatusOK, message, data, nil)
}

func Created(c echo.Context, message string, data interface{}) error {
	return Success(c, http.StatusCreated, message, data, nil)
}

func NoContent(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func Error(c echo.Context, status int, message string) error {
	return c.JSON(status, APIResponse{Success: false, Message: message})
}

func ValidationError(c echo.Context, message string, errs interface{}) error {
	return c.JSON(http.StatusUnprocessableEntity, APIResponse{
		Success: false,
		Message: message,
		Errors:  errs,
	})
}

func FieldError(c echo.Context, field, message string) error {
	return c.JSON(http.StatusBadRequest, APIResponse{
		Success: false,
		Message: "Validation failed",
		Errors:  []map[string]string{{"field": field, "message": message}},
	})
}