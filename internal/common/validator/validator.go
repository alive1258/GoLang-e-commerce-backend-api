package validator

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"

	"github.com/alive1258/commercecore/internal/common/response"
)

type CustomValidator struct {
	validator *validator.Validate
}

func New() *CustomValidator {
	v := validator.New()
	return &CustomValidator{validator: v}
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok {
			out := make([]map[string]string, 0, len(errs))
			for _, fe := range errs {
				out = append(out, map[string]string{
					"field":   fe.Field(),
					"message": msgForTag(fe.Tag(), fe.Param()),
				})
			}
			return echo.NewHTTPError(http.StatusUnprocessableEntity, response.APIResponse{
				Success: false,
				Message: "Validation failed",
				Errors:  out,
			})
		}
		return err
	}
	return nil
}

func msgForTag(tag, param string) string {
	switch tag {
	case "required":
		return "This field is required"
	case "email":
		return "A valid email address is required"
	case "min":
		return "Value is too short (minimum " + param + ")"
	case "max":
		return "Value is too long (maximum " + param + ")"
	case "gt":
		return "Value must be greater than " + param
	case "gte":
		return "Value must be greater than or equal to " + param
	case "oneof":
		return "Value must be one of: " + param
	case "uuid":
		return "Must be a valid UUID"
	default:
		return "Invalid value"
	}
}