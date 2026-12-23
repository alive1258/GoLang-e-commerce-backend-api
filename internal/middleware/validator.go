package middleware

import "github.com/alive1258/commercecore/internal/common/validator"

func NewValidator() *validator.CustomValidator {
	return validator.New()
}