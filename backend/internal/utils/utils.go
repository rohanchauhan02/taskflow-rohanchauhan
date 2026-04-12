package utils

import (
	"math"
)

// CalculateTotalPages determines the total number of pages based on total records and limit.
func CalculateTotalPages(total int64, limit int) int {
	if limit <= 0 {
		return 0
	}
	return int(math.Ceil(float64(total) / float64(limit)))
}

// ErrorResponse represents a standard error body.
type ErrorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

// NewError creates a standard error response.
func NewError(msg string) ErrorResponse {
	return ErrorResponse{Error: msg}
}

// NewValidationError creates an error response with field-specific details.
func NewValidationError(msg string, fields map[string]string) ErrorResponse {
	return ErrorResponse{Error: msg, Fields: fields}
}
