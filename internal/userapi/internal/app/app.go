package app

// Version is the build version of agent-ws. It may be overridden via -ldflags at build time.
var Version = "0.1.0-dev"

// ErrorCode classifies structured application-level errors.
type ErrorCode string

const (
	// ErrCodeInvalidInput indicates caller-supplied input failed validation.
	ErrCodeInvalidInput ErrorCode = "INVALID_INPUT"
	// ErrCodeNotFound indicates a requested resource could not be found.
	ErrCodeNotFound ErrorCode = "NOT_FOUND"
	// ErrCodeConflict indicates a state conflict prevented the operation.
	ErrCodeConflict ErrorCode = "CONFLICT"
	// ErrCodeInternal indicates an unexpected internal failure.
	ErrCodeInternal ErrorCode = "INTERNAL"
	// ErrCodeNotImplemented indicates a capability is not yet implemented.
	ErrCodeNotImplemented ErrorCode = "NOT_IMPLEMENTED"
)

// Status describes the runtime identity and readiness of the application core.
type Status struct {
	Name    string
	Version string
	Ready   bool
}

// Service is the concrete application core implementation.
type Service struct {
	name    string
	version string
}

// New constructs a new application core instance.
func New() *Service {
	return &Service{
		name:    "agent-ws",
		version: Version,
	}
}

// Status returns the current application status.
func (s *Service) Status() Status {
	return Status{
		Name:    s.name,
		Version: s.version,
		Ready:   true,
	}
}

// Version returns the application version string.
func (s *Service) Version() string {
	return s.version
}
