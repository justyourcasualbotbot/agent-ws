package userapi

import "fmt"

// AppError represents a structured error returned across the userapi boundary.
type AppError struct {
	Code    AppErrorCode
	Message string
	Err     error
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the wrapped underlying error for errors.Is and errors.As checks.
func (e *AppError) Unwrap() error {
	return e.Err
}
