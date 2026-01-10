// Package validation provides request validation utilities.
package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// EchoBuilder builds an Echo validator.
type EchoBuilder struct {
	customValidations map[string]validator.Func
}

// NewEchoBuilder creates a new Echo validator builder.
func NewEchoBuilder() *EchoBuilder {
	return &EchoBuilder{
		customValidations: make(map[string]validator.Func),
	}
}

// WithRule adds a custom validation rule.
func (b *EchoBuilder) WithRule(tag string, fn validator.Func) *EchoBuilder {
	b.customValidations[tag] = fn
	return b
}

// Build creates the Echo validator.
func (b *EchoBuilder) Build() *EchoValidator {
	v := validator.New()

	// Use JSON tags for error messages
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Register custom validations
	for tag, fn := range b.customValidations {
		_ = v.RegisterValidation(tag, fn)
	}

	return &EchoValidator{validator: v}
}

// EchoValidator is an Echo-compatible validator.
type EchoValidator struct {
	validator *validator.Validate
}

// Validate implements echo.Validator interface.
func (cv *EchoValidator) Validate(i any) error {
	if err := cv.validator.Struct(i); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			errorMessages := make([]string, 0, len(validationErrors))
			for _, e := range validationErrors {
				errorMessages = append(errorMessages, formatValidationError(e))
			}
			return errors.New(strings.Join(errorMessages, ", "))
		}
		return err
	}
	return nil
}

// GetValidator returns the underlying validator.
func (cv *EchoValidator) GetValidator() *validator.Validate {
	return cv.validator
}

// formatValidationError formats validation errors into readable messages.
func formatValidationError(err validator.FieldError) string {
	field := err.Field()
	switch err.Tag() {
	case "required":
		return field + " is required"
	case "min":
		return field + " must be at least " + err.Param() + " characters long"
	case "max":
		return field + " must not exceed " + err.Param() + " characters"
	case "email":
		return field + " must be a valid email address"
	case "url":
		return field + " must be a valid URL"
	case "uuid":
		return field + " must be a valid UUID"
	case "oneof":
		return field + " must be one of: " + err.Param()
	case "gte":
		return field + " must be greater than or equal to " + err.Param()
	case "lte":
		return field + " must be less than or equal to " + err.Param()
	case "gt":
		return field + " must be greater than " + err.Param()
	case "lt":
		return field + " must be less than " + err.Param()
	default:
		return field + " failed on " + err.Tag() + " validation"
	}
}

// BindAndValidate binds and validates the request.
func BindAndValidate(c echo.Context, req any) error {
	if err := c.Bind(req); err != nil {
		return fmt.Errorf("invalid request format: %w", err)
	}

	return c.Validate(req)
}

// ============================================================================
// COMMON VALIDATION FUNCTIONS
// ============================================================================

// Slug validates that a string is a valid slug.
var Slug validator.Func = func(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if s == "" {
		return true
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' {
			return false
		}
	}
	return true
}

// NoSpaces validates that a string has no spaces.
var NoSpaces validator.Func = func(fl validator.FieldLevel) bool {
	return !strings.Contains(fl.Field().String(), " ")
}

// AlphaNumeric validates that a string is alphanumeric.
// Empty strings are considered valid (use "required" tag to enforce non-empty).
var AlphaNumeric validator.Func = func(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if s == "" {
		return true
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// StrongPassword validates that a password is strong.
var StrongPassword validator.Func = func(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
	}

	var hasUpper, hasLower, hasNumber, hasSpecial bool
	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasNumber = true
		default:
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// Phone validates a phone number format.
var Phone validator.Func = func(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	if phone == "" {
		return true
	}
	// Basic phone validation: starts with + and has 10-15 digits
	if len(phone) < 10 || len(phone) > 16 {
		return false
	}
	for i, r := range phone {
		if i == 0 && r == '+' {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
