package userapi

import (
	"context"

	wserror "github.com/ws-base-libs/ws-error-go"

	internalapp "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/app"
)

// Error is a structured error with a typed code. CodedError, its code-agnostic
// view, is declared with the library-check aliases.
type Error[Code ~string] = wserror.Error[Code]

// Application status and configuration aliases.
type (
	// AppStatus is the application core status.
	AppStatus = internalapp.Status
	// AppErrorCode classifies application errors.
	AppErrorCode = internalapp.ErrorCode
	// AppOption configures New.
	AppOption = internalapp.Option
	// Health is a system health state.
	Health = internalapp.Health
	// HealthStatus is a system's health plus optional detail.
	HealthStatus = internalapp.HealthStatus
)

// Application error codes.
const (
	AppErrConfigNotFound   = internalapp.AppErrConfigNotFound
	AppErrConfigInvalid    = internalapp.AppErrConfigInvalid
	AppErrSystemInitFailed = internalapp.AppErrSystemInitFailed
	AppErrAlreadyRunning   = internalapp.AppErrAlreadyRunning
	AppErrNotRunning       = internalapp.AppErrNotRunning
)

// Health states.
const (
	HealthHealthy  = internalapp.HealthHealthy
	HealthDegraded = internalapp.HealthDegraded
	HealthStopped  = internalapp.HealthStopped
	HealthFailed   = internalapp.HealthFailed
)

// App is the top-level facade contract consumed by CLI and server entrypoints.
type App interface {
	Initialize(ctx context.Context, configPath string, userOverridesJSON []byte) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Status() AppStatus
	Version() string

	InitWorkspace(ctx context.Context, req InitRequest) (InitResult, error)
	ResolveWorkspace(ctx context.Context, req ResolveRequest) (ResolveResult, error)
	ListProjects(ctx context.Context) ([]ProjectRecord, error)
	ReadPlan(ctx context.Context, req ReadPlanRequest) (ReadPlanResult, error)
	CheckPlanTask(ctx context.Context, req CheckPlanTaskRequest) (CheckPlanTaskResult, error)
	PostStatus(ctx context.Context, req PostStatusRequest) (PostStatusResult, error)
	ReadEvents(ctx context.Context, req ReadEventsRequest) (ReadEventsResult, error)
}

var _ App = (*internalapp.Service)(nil)

// WithWatchEnabled turns file watching on, for long-running processes.
func WithWatchEnabled(enabled bool) AppOption { return internalapp.WithWatchEnabled(enabled) }

// WithRegistryPath sets the project registry location.
func WithRegistryPath(path string) AppOption { return internalapp.WithRegistryPath(path) }

// New creates a new application instance behind the userapi facade.
func New(opts ...AppOption) App {
	return internalapp.New(opts...)
}
