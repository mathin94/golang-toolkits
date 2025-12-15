package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []*ValidationError

func (ve ValidationErrors) Error() string {
	var msgs []string
	for _, err := range ve {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

// Validator provides struct validation
type Validator struct {
	errors ValidationErrors
}

// New creates a new validator
func New() *Validator {
	return &Validator{
		errors: make(ValidationErrors, 0),
	}
}

// Validate validates a struct based on tags
//
// Example:
//
//	type User struct {
//	    Email string `validate:"required,email"`
//	    Age   int    `validate:"required,min=18,max=100"`
//	}
//	
//	v := validator.New()
//	err := v.Validate(user)
func (v *Validator) Validate(s interface{}) error {
	v.errors = make(ValidationErrors, 0)

	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return errors.New("validate requires a struct")
	}

	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := val.Field(i)
		tag := field.Tag.Get("validate")

		if tag == "" || tag == "-" {
			continue
		}

		v.validateField(field.Name, fieldValue, tag)
	}

	if len(v.errors) > 0 {
		return v.errors
	}

	return nil
}

// validateField validates a single field
func (v *Validator) validateField(fieldName string, fieldValue reflect.Value, tag string) {
	rules := strings.Split(tag, ",")

	for _, rule := range rules {
		parts := strings.SplitN(rule, "=", 2)
		ruleName := strings.TrimSpace(parts[0])
		var ruleValue string
		if len(parts) > 1 {
			ruleValue = parts[1]
		}

		if err := v.applyRule(fieldName, fieldValue, ruleName, ruleValue); err != nil {
			v.errors = append(v.errors, err)
		}
	}
}

// applyRule applies a validation rule
func (v *Validator) applyRule(fieldName string, fieldValue reflect.Value, ruleName, ruleValue string) *ValidationError {
	switch ruleName {
	case "required":
		if isZero(fieldValue) {
			return &ValidationError{Field: fieldName, Message: "is required"}
		}

	case "email":
		if fieldValue.Kind() == reflect.String {
			email := fieldValue.String()
			if email != "" && !isValidEmail(email) {
				return &ValidationError{Field: fieldName, Message: "must be a valid email"}
			}
		}

	case "min":
		if !checkMin(fieldValue, ruleValue) {
			return &ValidationError{Field: fieldName, Message: fmt.Sprintf("must be at least %s", ruleValue)}
		}

	case "max":
		if !checkMax(fieldValue, ruleValue) {
			return &ValidationError{Field: fieldName, Message: fmt.Sprintf("must be at most %s", ruleValue)}
		}

	case "len":
		if !checkLen(fieldValue, ruleValue) {
			return &ValidationError{Field: fieldName, Message: fmt.Sprintf("must have length %s", ruleValue)}
		}

	case "url":
		if fieldValue.Kind() == reflect.String {
			url := fieldValue.String()
			if url != "" && !isValidURL(url) {
				return &ValidationError{Field: fieldName, Message: "must be a valid URL"}
			}
		}

	case "alpha":
		if fieldValue.Kind() == reflect.String {
			str := fieldValue.String()
			if str != "" && !isAlpha(str) {
				return &ValidationError{Field: fieldName, Message: "must contain only letters"}
			}
		}

	case "alphanum":
		if fieldValue.Kind() == reflect.String {
			str := fieldValue.String()
			if str != "" && !isAlphanumeric(str) {
				return &ValidationError{Field: fieldName, Message: "must contain only letters and numbers"}
			}
		}

	case "numeric":
		if fieldValue.Kind() == reflect.String {
			str := fieldValue.String()
			if str != "" && !isNumeric(str) {
				return &ValidationError{Field: fieldName, Message: "must contain only numbers"}
			}
		}
	}

	return nil
}

// Helper functions

func isZero(v reflect.Value) bool {
	return v.IsZero()
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

func isValidURL(url string) bool {
	pattern := `^https?://[^\s/$.?#].[^\s]*$`
	matched, _ := regexp.MatchString(pattern, url)
	return matched
}

func isAlpha(s string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z]+$`, s)
	return matched
}

func isAlphanumeric(s string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9]+$`, s)
	return matched
}

func isNumeric(s string) bool {
	matched, _ := regexp.MatchString(`^[0-9]+$`, s)
	return matched
}

func checkMin(v reflect.Value, min string) bool {
	switch v.Kind() {
	case reflect.String:
		var minLen int
		fmt.Sscanf(min, "%d", &minLen)
		return len(v.String()) >= minLen
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var minVal int64
		fmt.Sscanf(min, "%d", &minVal)
		return v.Int() >= minVal
	case reflect.Float32, reflect.Float64:
		var minVal float64
		fmt.Sscanf(min, "%f", &minVal)
		return v.Float() >= minVal
	}
	return true
}

func checkMax(v reflect.Value, max string) bool {
	switch v.Kind() {
	case reflect.String:
		var maxLen int
		fmt.Sscanf(max, "%d", &maxLen)
		return len(v.String()) <= maxLen
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var maxVal int64
		fmt.Sscanf(max, "%d", &maxVal)
		return v.Int() <= maxVal
	case reflect.Float32, reflect.Float64:
		var maxVal float64
		fmt.Sscanf(max, "%f", &maxVal)
		return v.Float() <= maxVal
	}
	return true
}

func checkLen(v reflect.Value, length string) bool {
	if v.Kind() == reflect.String {
		var expectedLen int
		fmt.Sscanf(length, "%d", &expectedLen)
		return len(v.String()) == expectedLen
	}
	return true
}

// Quick validation functions

// Required checks if a value is not empty
func Required(value interface{}) error {
	v := reflect.ValueOf(value)
	if isZero(v) {
		return errors.New("value is required")
	}
	return nil
}

// Email checks if a string is a valid email
func Email(email string) error {
	if !isValidEmail(email) {
		return errors.New("invalid email format")
	}
	return nil
}

// URL checks if a string is a valid URL
func URL(url string) error {
	if !isValidURL(url) {
		return errors.New("invalid URL format")
	}
	return nil
}

// MinLength checks if a string has minimum length
func MinLength(s string, min int) error {
	if len(s) < min {
		return fmt.Errorf("must be at least %d characters", min)
	}
	return nil
}

// MaxLength checks if a string has maximum length
func MaxLength(s string, max int) error {
	if len(s) > max {
		return fmt.Errorf("must be at most %d characters", max)
	}
	return nil
}
