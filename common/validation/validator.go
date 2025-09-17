package validation

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// Simple Request Validator using github.com/go-playground/validator/v10 lib.
type RequestValidator struct {
	Validator *validator.Validate
}
 // Middleware for validating request.
func (cv *RequestValidator) Validate(i interface{}) error {
	if err := cv.Validator.Struct(i); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}
