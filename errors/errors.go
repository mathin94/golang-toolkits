package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError represents an application error with additional context
type AppError struct {
	Code       string
	Message    string
	StatusCode int
	Err        error
	Details    map[string]interface{}
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError
//
// Example:
//
//	err := errors.New("USER_NOT_FOUND", "User not found", http.StatusNotFound)
func New(code, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

// Wrap wraps an existing error with application context
//
// Example:
//
//	err := errors.Wrap(err, "DB_ERROR", "Failed to query database", http.StatusInternalServerError)
func Wrap(err error, code, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
	}
}

// WithDetails adds details to an AppError
func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	e.Details = details
	return e
}

// Is checks if an error is an AppError with a specific code
func Is(err error, code string) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}

// GetStatusCode extracts the HTTP status code from an error
func GetStatusCode(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode
	}
	return http.StatusInternalServerError
}

// Common error constructors

// BadRequest creates a 400 Bad Request error
func BadRequest(message string) *AppError {
	return New("BAD_REQUEST", message, http.StatusBadRequest)
}

// Unauthorized creates a 401 Unauthorized error
func Unauthorized(message string) *AppError {
	return New("UNAUTHORIZED", message, http.StatusUnauthorized)
}

// Forbidden creates a 403 Forbidden error
func Forbidden(message string) *AppError {
	return New("FORBIDDEN", message, http.StatusForbidden)
}

// NotFound creates a 404 Not Found error
func NotFound(message string) *AppError {
	return New("NOT_FOUND", message, http.StatusNotFound)
}

// Conflict creates a 409 Conflict error
func Conflict(message string) *AppError {
	return New("CONFLICT", message, http.StatusConflict)
}

// UnprocessableEntity creates a 422 Unprocessable Entity error
func UnprocessableEntity(message string) *AppError {
	return New("UNPROCESSABLE_ENTITY", message, http.StatusUnprocessableEntity)
}

// InternalServerError creates a 500 Internal Server Error
func InternalServerError(message string) *AppError {
	return New("INTERNAL_SERVER_ERROR", message, http.StatusInternalServerError)
}

// ServiceUnavailable creates a 503 Service Unavailable error
func ServiceUnavailable(message string) *AppError {
	return New("SERVICE_UNAVAILABLE", message, http.StatusServiceUnavailable)
}

// Error codes as constants
const (
	ErrCodeBadRequest          = "BAD_REQUEST"
	ErrCodeUnauthorized        = "UNAUTHORIZED"
	ErrCodeForbidden           = "FORBIDDEN"
	ErrCodeNotFound            = "NOT_FOUND"
	ErrCodeConflict            = "CONFLICT"
	ErrCodeUnprocessableEntity = "UNPROCESSABLE_ENTITY"
	ErrCodeInternalServer      = "INTERNAL_SERVER_ERROR"
	ErrCodeServiceUnavailable  = "SERVICE_UNAVAILABLE"
	ErrCodeValidation          = "VALIDATION_ERROR"
	ErrCodeDatabase            = "DATABASE_ERROR"
	ErrCodeExternal            = "EXTERNAL_SERVICE_ERROR"
)

// Database errors

// DatabaseError creates a database error
func DatabaseError(err error) *AppError {
	return Wrap(err, ErrCodeDatabase, "Database operation failed", http.StatusInternalServerError)
}

// ValidationError creates a validation error
func ValidationError(message string) *AppError {
	return New(ErrCodeValidation, message, http.StatusUnprocessableEntity)
}

// ExternalServiceError creates an external service error
func ExternalServiceError(service string, err error) *AppError {
	return Wrap(err, ErrCodeExternal, fmt.Sprintf("External service %s failed", service), http.StatusBadGateway)
}
