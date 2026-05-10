package util

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// ValidateStruct валидирует структуру на основе тегов validate
func ValidateStruct(data any) error {
	err := validate.Struct(data)
	if err == nil {
		return nil
	}

	var errors []string
	for _, err := range err.(validator.ValidationErrors) {
		field := err.Field()
		tag := err.Tag()
		param := err.Param()

		switch tag {
		case "required":
			errors = append(errors, field+" is required")
		case "email":
			errors = append(errors, field+" must be a valid email address")
		case "min":
			errors = append(errors, fmt.Sprintf("%s must be at least %s characters", field, param))
		case "max":
			errors = append(errors, fmt.Sprintf("%s must not exceed %s characters", field, param))
		case "gt":
			errors = append(errors, fmt.Sprintf("%s must be greater than %s", field, param))
		}
	}

	return fmt.Errorf(strings.Join(errors, "; "))
}
