package response

import (
	"encoding/json"
	"net/http"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *Error      `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Error represents an error response
type Error struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Meta represents response metadata (pagination, etc.)
type Meta struct {
	Page       int `json:"page,omitempty"`
	PerPage    int `json:"per_page,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
}

// JSON writes a JSON response
//
// Example:
//
//	response.JSON(w, http.StatusOK, data)
func JSON(w http.ResponseWriter, status int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

// Success writes a successful JSON response
//
// Example:
//
//	response.Success(w, http.StatusOK, user, "User created successfully")
func Success(w http.ResponseWriter, status int, data interface{}, message string) error {
	return JSON(w, status, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SuccessWithMeta writes a successful JSON response with metadata
func SuccessWithMeta(w http.ResponseWriter, status int, data interface{}, message string, meta *Meta) error {
	return JSON(w, status, Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

// ErrorResponse writes an error JSON response
//
// Example:
//
//	response.ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid user input")
func ErrorResponse(w http.ResponseWriter, status int, code, message string) error {
	return JSON(w, status, Response{
		Success: false,
		Error: &Error{
			Code:    code,
			Message: message,
		},
	})
}

// ErrorWithDetails writes an error JSON response with details
func ErrorWithDetails(w http.ResponseWriter, status int, code, message string, details interface{}) error {
	return JSON(w, status, Response{
		Success: false,
		Error: &Error{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// BadRequest writes a 400 Bad Request response
func BadRequest(w http.ResponseWriter, message string) error {
	return ErrorResponse(w, http.StatusBadRequest, "BAD_REQUEST", message)
}

// Unauthorized writes a 401 Unauthorized response
func Unauthorized(w http.ResponseWriter, message string) error {
	return ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

// Forbidden writes a 403 Forbidden response
func Forbidden(w http.ResponseWriter, message string) error {
	return ErrorResponse(w, http.StatusForbidden, "FORBIDDEN", message)
}

// NotFound writes a 404 Not Found response
func NotFound(w http.ResponseWriter, message string) error {
	return ErrorResponse(w, http.StatusNotFound, "NOT_FOUND", message)
}

// Conflict writes a 409 Conflict response
func Conflict(w http.ResponseWriter, message string) error {
	return ErrorResponse(w, http.StatusConflict, "CONFLICT", message)
}

// UnprocessableEntity writes a 422 Unprocessable Entity response
func UnprocessableEntity(w http.ResponseWriter, message string, details interface{}) error {
	return ErrorWithDetails(w, http.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", message, details)
}

// InternalServerError writes a 500 Internal Server Error response
func InternalServerError(w http.ResponseWriter, message string) error {
	return ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message)
}

// Created writes a 201 Created response
func Created(w http.ResponseWriter, data interface{}, message string) error {
	return Success(w, http.StatusCreated, data, message)
}

// NoContent writes a 204 No Content response
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// OK writes a 200 OK response
func OK(w http.ResponseWriter, data interface{}, message string) error {
	return Success(w, http.StatusOK, data, message)
}

// Paginated writes a paginated response
func Paginated(w http.ResponseWriter, data interface{}, page, perPage, total int) error {
	totalPages := (total + perPage - 1) / perPage
	return SuccessWithMeta(w, http.StatusOK, data, "", &Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}
