package models

import "fmt"

// AppError represents a structured API error.
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"` // HTTP status code, excluded from JSON
}

// Error implements the error interface.
func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Pre-defined errors

var (
	ErrPageNotFound     = &AppError{Code: "NOT_FOUND", Message: "Page not found", Status: 404}
	ErrWidgetNotFound   = &AppError{Code: "NOT_FOUND", Message: "Widget not found", Status: 404}
	ErrRouteExists      = &AppError{Code: "CONFLICT", Message: "Page route already exists", Status: 409}
	ErrHomePageConflict = &AppError{Code: "CONFLICT", Message: "Another page is already set as home", Status: 409}
	ErrCannotDeleteHome = &AppError{Code: "CONFLICT", Message: "Cannot delete the home page. Set another page as home first", Status: 409}
	ErrInternalServer   = &AppError{Code: "INTERNAL_ERROR", Message: "Something went wrong", Status: 500}
)

// ValidationError creates a new validation error with a custom message.
func ValidationError(msg string) *AppError {
	return &AppError{
		Code:    "VALIDATION_ERROR",
		Message: msg,
		Status:  400,
	}
}

// NotFoundError creates a new not-found error with a custom message.
func NotFoundError(msg string) *AppError {
	return &AppError{
		Code:    "NOT_FOUND",
		Message: msg,
		Status:  404,
	}
}
