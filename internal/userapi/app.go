package userapi

import (
	internalapp "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/app"
)

// AppStatus is the public alias for the application core status type.
type AppStatus = internalapp.Status

// AppErrorCode is the public alias for structured application error codes.
type AppErrorCode = internalapp.ErrorCode

const (
	// ErrCodeInvalidInput indicates caller-supplied input failed validation.
	ErrCodeInvalidInput AppErrorCode = internalapp.ErrCodeInvalidInput
	// ErrCodeNotFound indicates a requested resource could not be found.
	ErrCodeNotFound AppErrorCode = internalapp.ErrCodeNotFound
	// ErrCodeConflict indicates a state conflict prevented the operation.
	ErrCodeConflict AppErrorCode = internalapp.ErrCodeConflict
	// ErrCodeInternal indicates an unexpected internal failure.
	ErrCodeInternal AppErrorCode = internalapp.ErrCodeInternal
	// ErrCodeNotImplemented indicates a capability is not yet implemented.
	ErrCodeNotImplemented AppErrorCode = internalapp.ErrCodeNotImplemented
)

// App is the top-level facade contract consumed by CLI and server entrypoints.
type App interface {
	Status() AppStatus
	Version() string
}

var _ App = (*internalapp.Service)(nil)

// New creates a new application instance behind the userapi facade.
func New() App {
	return internalapp.New()
}
