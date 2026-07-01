package utils

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

// ValidateRequest validates the provided struct using the validate package.
func ValidateRequest[T any](body T) error {
	if reflect.TypeOf(body).Kind() != reflect.Struct {
		return errors.New(" ValidateRequest only accepts structs")
	}

	return validate.Struct(body)
}

func SanitizeValidationErrors(err error) error {

	// Check if the error is a validation error
	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		// Aggregate validation error messages into a single string
		var errMsg string
		for _, validationErr := range validationErrs {
			errMsg += fmt.Sprintf("%s: %s;", validationErr.Field(), validationErr.ActualTag())
		}
		return errors.New(errMsg)
	}

	fmt.Println("Validation not ok")
	return err // Return the original error if it's not a validation error
}
