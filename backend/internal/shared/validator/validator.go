package validator

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// FieldErrors is returned by DecodeAndValidate for struct-validation failures.
// Fields maps JSON-ish field name to a bilingual message.
type FieldErrors struct {
	Fields map[string]string
	msg    string
}

func (e *FieldErrors) Error() string { return e.msg }

func fieldMessage(tag, param string) string {
	switch tag {
	case "required":
		return "আবশ্যক | Required"
	case "uuid":
		return "সঠিক আইডি দিন | Must be a valid ID"
	case "oneof":
		return "অনুমোদিত মান: " + param + " | Allowed values: " + param
	case "min":
		return "সর্বনিম্ন মান " + param + " | Minimum is " + param
	case "max":
		return "সর্বোচ্চ মান " + param + " | Maximum is " + param
	case "email":
		return "সঠিক ইমেইল দিন | Must be a valid email"
	}
	return "অবৈধ মান | Invalid value"
}

func snake(s string) string {
	runes := []rune(s)
	isUpper := func(r rune) bool { return r >= 'A' && r <= 'Z' }
	isLower := func(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') }
	var b strings.Builder
	for i, r := range runes {
		if i > 0 && isUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
			if isLower(prev) || (isUpper(prev) && nextLower) {
				b.WriteByte('_')
			}
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

// DecodeAndValidate reads JSON body and enforces struct validation tags
func DecodeAndValidate(r io.Reader, v interface{}) error {
	if err := json.NewDecoder(r).Decode(v); err != nil {
		return fmt.Errorf("malformed JSON body: %w", err)
	}

	if err := validate.Struct(v); err != nil {
		var validationErrors []string
		fields := map[string]string{}
		for _, err := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, fmt.Sprintf("field '%s' failed validation on '%s'", err.Field(), err.Tag()))
			fields[snake(err.Field())] = fieldMessage(err.Tag(), err.Param())
		}
		return &FieldErrors{Fields: fields, msg: fmt.Sprintf("validation error: %s", strings.Join(validationErrors, ", "))}
	}

	return nil
}

// ValidateStruct validates an existing populated struct
func ValidateStruct(v interface{}) error {
	return validate.Struct(v)
}
