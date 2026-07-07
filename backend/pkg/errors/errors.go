package errors

import (
	"fmt"
	"net/http"
)

// AppError represents a structured application error with HTTP status code context.
type AppError struct {
	Code       int                    `json:"code"`
	Message    string                 `json:"message"`
	Details    string                 `json:"details,omitempty"`
	Field      string                 `json:"field,omitempty"`
	Internal   error                  `json:"-"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Internal)
	}
	return e.Message
}

// Unwrap returns the internal error for errors.Is/As support.
func (e *AppError) Unwrap() error {
	return e.Internal
}

// WithDetails adds detail text to the error.
func (e *AppError) WithDetails(details string) *AppError {
	e.Details = details
	return e
}

// WithField marks which field caused the error (for validation).
func (e *AppError) WithField(field string) *AppError {
	e.Field = field
	return e
}

// WithInternal wraps an internal error for logging without exposing to API clients.
func (e *AppError) WithInternal(err error) *AppError {
	e.Internal = err
	return e
}

// Standard error constructors

// NewBadRequest creates a 400 error.
func NewBadRequest(message string) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: message}
}

// NewUnauthorized creates a 401 error.
func NewUnauthorized(message string) *AppError {
	return &AppError{Code: http.StatusUnauthorized, Message: message}
}

// NewForbidden creates a 403 error.
func NewForbidden(message string) *AppError {
	return &AppError{Code: http.StatusForbidden, Message: message}
}

// NewNotFound creates a 404 error.
func NewNotFound(resource string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: fmt.Sprintf("%s not found", resource),
	}
}

// NewConflict creates a 409 error.
func NewConflict(message string) *AppError {
	return &AppError{Code: http.StatusConflict, Message: message}
}

// NewValidationError creates a 422 error with a specific field.
func NewValidationError(field, message string) *AppError {
	return &AppError{
		Code:    http.StatusUnprocessableEntity,
		Message: message,
		Field:   field,
	}
}

// NewRateLimitError creates a 429 error.
func NewRateLimitError() *AppError {
	return &AppError{
		Code:    http.StatusTooManyRequests,
		Message: "Rate limit exceeded. Please try again later.",
	}
}

// NewInternalError creates a 500 error, hiding the internal cause from the client.
func NewInternalError(internal error) *AppError {
	return &AppError{
		Code:     http.StatusInternalServerError,
		Message:  "An internal error occurred. Please try again later.",
		Internal: internal,
	}
}

// ErrorResponse is the standard JSON error response body.
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   *AppError `json:"error"`
}

// NewErrorResponse creates a standard error response.
func NewErrorResponse(err *AppError) *ErrorResponse {
	return &ErrorResponse{
		Success: false,
		Error:   err,
	}
}

// SuccessResponse is the standard JSON success response body.
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// NewSuccessResponse creates a standard success response.
func NewSuccessResponse(data interface{}) *SuccessResponse {
	return &SuccessResponse{
		Success: true,
		Data:    data,
	}
}

// NewSuccessResponseWithMeta creates a success response with metadata (e.g., pagination).
func NewSuccessResponseWithMeta(data interface{}, meta interface{}) *SuccessResponse {
	return &SuccessResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
}
