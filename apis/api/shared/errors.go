package shared

import (
	"fmt"
	"net/http"
)

// AppError represents application error
type AppError struct {
	Code       string // Error code (VALIDATION_ERROR, NOT_FOUND, etc.)
	Message    string // Human-readable message
	HTTPStatus int    // HTTP status code
	Cause      error  // Original error for logging
}

// Error implements error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewAppError creates a new app error
func NewAppError(code, message string, httpStatus int, cause error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
		Cause:      cause,
	}
}

// Common errors
var (
	ErrValidation    = NewAppError("VALIDATION_ERROR", "Invalid input", http.StatusBadRequest, nil)
	ErrNotFound      = NewAppError("NOT_FOUND", "Resource not found", http.StatusNotFound, nil)
	ErrConflict      = NewAppError("CONFLICT", "Resource already exists", http.StatusConflict, nil)
	ErrInternalError = NewAppError("INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError, nil)
)

// ErrorResponse is the JSON error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// ToErrorResponse converts AppError to ErrorResponse
func (e *AppError) ToErrorResponse() ErrorResponse {
	return ErrorResponse{
		Error:   e.Code,
		Message: e.Message,
		Code:    e.Code,
	}
}
