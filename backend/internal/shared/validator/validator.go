package validator

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// DecodeAndValidate reads JSON body and enforces struct validation tags
func DecodeAndValidate(r io.Reader, v interface{}) error {
	if err := json.NewDecoder(r).Decode(v); err != nil {
		return fmt.Errorf("malformed JSON body: %w", err)
	}

	if err := validate.Struct(v); err != nil {
		var validationErrors []string
		for _, err := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, fmt.Sprintf("field '%s' failed validation on '%s'", err.Field(), err.Tag()))
		}
		return fmt.Errorf("validation error: %s", strings.Join(validationErrors, ", "))
	}

	return nil
}

// ValidateStruct validates an existing populated struct
func ValidateStruct(v interface{}) error {
	return validate.Struct(v)
}
