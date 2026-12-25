// Package app wires the in-process systems onto one bus and exposes their
// operations as bus commands.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"sync"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/bus"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/system"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/plan"
	plantypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/plan/types"
	syncsys "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/sync"
	synctypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/sync/types"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace"
	workspacetypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

// Version is the build version of agent-ws. It may be overridden via -ldflags at build time.
var Version = "0.1.0-dev"

const (
	appName = "agent-ws"
	source  = "app"

	// rollbackTimeout bounds cleanup after a failed Initialize or Start.
	rollbackTimeout = 5 * time.Second
)

// ErrorCode classifies structured application-level errors.
type ErrorCode string

// Application error codes.
const (
	AppErrConfigNotFound   ErrorCode = "ConfigNotFound"
	AppErrConfigInvalid    ErrorCode = "ConfigInvalid"
	AppErrSystemInitFailed ErrorCode = "SystemInitFailed"
	AppErrAlreadyRunning   ErrorCode = "AlreadyRunning"
	AppErrNotRunning       ErrorCode = "NotRunning"
)

// Contract types of the wired systems, re-exported for the userapi facade, which
// may not import system packages itself.
type (
	Health       = system.Health
	HealthStatus = system.HealthStatus

	InitRequest        = workspacetypes.InitRequest
	InitResult         = workspacetypes.InitResult
	ResolveRequest     = workspacetypes.ResolveRequest
	ResolveResult      = workspacetypes.ResolveResult
	ProjectRecord      = workspacetypes.ProjectRecord
	IdentityInput      = workspacetypes.IdentityInput
	IdentityResult     = workspacetypes.IdentityResult
	WorkspaceErrorCode = workspacetypes.WorkspaceErrorCode

	ReadPlanRequest      = plantypes.ReadPlanRequest
	ReadPlanResult       = plantypes.ReadPlanResult
	PlanTask             = plantypes.PlanTask
	PlanHeading          = plantypes.PlanHeading
	CheckPlanTaskRequest = plantypes.CheckPlanTaskRequest
	CheckPlanTaskResult  = plantypes.CheckPlanTaskResult
	PlanErrorCode        = plantypes.PlanErrorCode

	PostStatusRequest = synctypes.PostStatusRequest
	PostStatusResult  = synctypes.PostStatusResult
	ReadEventsRequest = synctypes.ReadEventsRequest
	ReadEventsResult  = synctypes.ReadEventsResult
	SyncRecord        = synctypes.Record
	SyncErrorCode     = synctypes.SyncErrorCode
)

// Health states.
const (
	HealthHealthy  = system.HealthHealthy
	HealthDegraded = system.HealthDegraded
	HealthStopped  = system.HealthStopped
	HealthFailed   = system.HealthFailed
)

// System error codes.
const (
	WorkspaceErrNotInitialized = workspacetypes.WorkspaceErrNotInitialized
	WorkspaceErrSlugNotFound   = workspacetypes.WorkspaceErrSlugNotFound
	WorkspaceErrLockTimeout    = workspacetypes.WorkspaceErrLockTimeout
	WorkspaceErrIOFailed       = workspacetypes.WorkspaceErrIOFailed
	WorkspaceErrPathEscape     = workspacetypes.WorkspaceErrPathEscape

	PlanErrNotFound        = plantypes.PlanErrNotFound
	PlanErrAnchorNotFound  = plantypes.PlanErrAnchorNotFound
	PlanErrAnchorAmbiguous = plantypes.PlanErrAnchorAmbiguous

	SyncErrInvalidEnvelope = synctypes.SyncErrInvalidEnvelope
	SyncErrCursorFailed    = synctypes.SyncErrCursorFailed
)

// Config is the application configuration. All fields are optional; a zero value
// selects the system default.
type Config struct {
	RegistryPath string `json:"registry_path,omitempty"`
	WSDir        string `json:"ws_dir,omitempty"`
	// WatchEnabled turns on file watching for long-running processes. One-shot
	// callers leave it off.
	WatchEnabled  bool `json:"watch_enabled,omitempty"`
	LockTimeoutMS int  `json:"lock_timeout_ms,omitempty"`
	GitTimeoutMS  int  `json:"git_timeout_ms,omitempty"`
	DebounceMS    int  `json:"debounce_ms,omitempty"`
}

// overrides is the whitelist of user-overridable Config fields.
type overrides struct {
	WSDir         *string `json:"ws_dir"`
	WatchEnabled  *bool   `json:"watch_enabled"`
	LockTimeoutMS *int    `json:"lock_timeout_ms"`
	GitTimeoutMS  *int    `json:"git_timeout_ms"`
	DebounceMS    *int    `json:"debounce_ms"`
}

// Option sets a Config default, which a configuration file and user overrides
// may replace.
type Option func(*Config)

// WithWatchEnabled turns file watching on or off.
func WithWatchEnabled(enabled bool) Option {
	return func(c *Config) { c.WatchEnabled = enabled }
}

// WithRegistryPath sets the project registry location.
func WithRegistryPath(path string) Option {
	return func(c *Config) { c.RegistryPath = path }
}

// Status describes the runtime identity and readiness of the application core.
type Status struct {
	Name    string                  `json:"name"`
	Version string                  `json:"version"`
	Ready   bool                    `json:"ready"`
	Systems map[string]HealthStatus `json:"systems"`
}

type state int

const (
	stateNew state = iota
	stateInitialized
	stateStarted
	stateStopping
	stateDone
)

// Service is the concrete application core implementation. It runs once.
type Service struct {
	mu      sync.RWMutex // lifecycle
	state   state
	cfg     Config
	bus     *bus.Bus
	systems []system.System // start order
	running []system.System // started and not yet stopped, in start order

	healthMu sync.Mutex
	started  bool
	health   map[string]HealthStatus
}

// New constructs a new application core instance.
func New(opts ...Option) *Service {
	s := &Service{health: make(map[string]HealthStatus)}
	for _, opt := range opts {
		opt(&s.cfg)
	}
	return s
}

// Version returns the application version string.
func (s *Service) Version() string { return Version }

// Status aggregates system health as observed on the bus. Ready means started
// with every system Healthy or Degraded.
func (s *Service) Status() Status {
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	ready := s.started
	for _, h := range s.health {
		ready = ready && (h.State == HealthHealthy || h.State == HealthDegraded)
	}
	return Status{Name: appName, Version: Version, Ready: ready, Systems: maps.Clone(s.health)}
}

// Initialize loads the configuration and initialises every system on a new bus.
// An empty configPath selects the defaults.
func (s *Service) Initialize(ctx context.Context, configPath string, userOverridesJSON []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateNew {
		return wserror.New(AppErrAlreadyRunning, "application is already initialized", source)
	}
	cfg, err := loadConfig(s.cfg, configPath, userOverridesJSON)
	if err != nil {
		return err
	}

	opts := []workspace.Option{workspace.WithRegistryPath(cfg.RegistryPath)}
	if !cfg.WatchEnabled {
		opts = append(opts, workspace.WithoutWatcher())
	}
	b := bus.New()
	systems := []system.System{workspace.New(b, opts...), plan.New(b), syncsys.New(b)}

	lock := positive(map[string]int{"lock_timeout_ms": cfg.LockTimeoutMS})
	ws := positive(map[string]int{
		"lock_timeout_ms": cfg.LockTimeoutMS, "git_timeout_ms": cfg.GitTimeoutMS, "debounce_ms": cfg.DebounceMS,
	})
	if cfg.WSDir != "" {
		ws["ws_dir"] = cfg.WSDir
	}
	for i, sys := range systems {
		values := lock
		if i == 0 {
			values = ws
		}
		raw, err := json.Marshal(values)
		if err == nil {
			err = sys.Initialize(ctx, "", raw)
		}
		if err != nil {
			s.state = stateDone
			closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
			defer cancel()
			return wserror.Wrap(AppErrSystemInitFailed, "initialize "+sys.Name(), source,
				errors.Join(err, b.Close(closeCtx)))
		}
	}

	s.cfg, s.bus, s.systems = cfg, b, systems
	s.state = stateInitialized
	return nil
}

func positive(values map[string]int) map[string]any {
	out := make(map[string]any, len(values))
	for k, v := range values {
		if v > 0 {
			out[k] = v
		}
	}
	return out
}

func loadConfig(cfg Config, configPath string, userOverridesJSON []byte) (Config, error) {
	invalid := func(message string, cause error) error {
		return wserror.Wrap(AppErrConfigInvalid, message, source, cause)
	}
	if configPath != "" {
		data, err := os.ReadFile(configPath)
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, wserror.Wrap(AppErrConfigNotFound, "no config at "+configPath, source, err)
		}
		if err != nil {
			return cfg, invalid("read "+configPath, err)
		}
		if err := decodeStrict(data, &cfg); err != nil {
			return cfg, invalid("parse "+configPath, err)
		}
	}
	if len(userOverridesJSON) > 0 {
		var o overrides
		if err := decodeStrict(userOverridesJSON, &o); err != nil {
			return cfg, invalid("parse user overrides", err)
		}
		set(&cfg.WSDir, o.WSDir)
		set(&cfg.WatchEnabled, o.WatchEnabled)
		set(&cfg.LockTimeoutMS, o.LockTimeoutMS)
		set(&cfg.GitTimeoutMS, o.GitTimeoutMS)
		set(&cfg.DebounceMS, o.DebounceMS)
	}
	if cfg.LockTimeoutMS < 0 || cfg.GitTimeoutMS < 0 || cfg.DebounceMS < 0 {
		return cfg, wserror.New(AppErrConfigInvalid, "timeouts and debounce_ms must not be negative", source)
	}
	return cfg, nil
}

func set[T any](dst, src *T) {
	if src != nil {
		*dst = *src
	}
}

func decodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after JSON value")
	}
	return nil
}

// Start starts the systems in order. ctx bounds startup only. On failure the
// systems already started are stopped again.
func (s *Service) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch s.state {
	case stateNew:
		return wserror.New(AppErrSystemInitFailed, "application is not initialized", source)
	case stateStarted, stateStopping:
		return wserror.New(AppErrAlreadyRunning, "application is already running", source)
	case stateDone:
		return wserror.New(AppErrNotRunning, "application cannot be restarted", source)
	}

	s.bus.Subscribe(source, []string{
		workspacetypes.EventWorkspaceHealthChanged,
		plantypes.EventPlanHealthChanged,
		synctypes.EventSyncHealthChanged,
	}, 0, s.onHealth)

	for _, sys := range s.systems {
		if err := sys.Start(ctx); err != nil {
			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
			defer cancel()
			s.state = stateDone
			return wserror.Wrap(AppErrSystemInitFailed, "start "+sys.Name(), source,
				errors.Join(err, s.shutdown(stopCtx)))
		}
		s.running = append(s.running, sys)
	}

	// Systems publish only transitions, so seed once. Holding healthMu keeps a
	// newer event from being overwritten by this snapshot.
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	for _, sys := range s.systems {
		s.health[sys.Name()] = sys.Health()
	}
	s.started = true
	s.state = stateStarted
	return nil
}

func (s *Service) onHealth(_ context.Context, ev bus.Event) {
	changed, ok := ev.Payload.(workspacetypes.HealthChangedEvent)
	if !ok {
		return
	}
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	s.health[changed.System] = HealthStatus{State: Health(changed.State), Detail: changed.Detail}
}

// Stop stops the systems in reverse order and closes the bus, bounded by ctx.
// After a failure it may be called again.
func (s *Service) Stop(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateStarted && s.state != stateStopping {
		return wserror.New(AppErrNotRunning, "application is not running", source)
	}
	s.state = stateStopping
	s.healthMu.Lock()
	s.started = false
	s.healthMu.Unlock()
	if err := s.shutdown(ctx); err != nil {
		return err
	}
	s.state = stateDone
	return nil
}

// shutdown requires mu. The bus stays open while any system is still running.
func (s *Service) shutdown(ctx context.Context) error {
	var errs []error
	var left []system.System
	for _, sys := range slices.Backward(s.running) {
		if err := sys.Stop(ctx); err != nil {
			errs = append(errs, err)
			left = append(left, sys)
		}
	}
	slices.Reverse(left)
	s.running = left
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if err := s.bus.Close(ctx); err != nil {
		return wserror.Wrap(system.SystemErrStopFailed, "close bus", source, err)
	}
	return nil
}

func dispatch[T any](ctx context.Context, s *Service, name string, payload any) (T, error) {
	var zero T
	s.mu.RLock()
	b, running := s.bus, s.state == stateStarted
	s.mu.RUnlock()
	if !running {
		return zero, wserror.New(AppErrNotRunning, name+": application is not running", source)
	}
	out, err := b.Dispatch(ctx, bus.Command{Name: name, Source: source, Payload: payload})
	if err != nil {
		return zero, err
	}
	result, ok := out.(T)
	if !ok {
		return zero, wserror.New(bus.ErrCodeInvalidCommand, fmt.Sprintf("%s returned %T", name, out), source)
	}
	return result, nil
}

// InitWorkspace registers a project and creates its workspace files.
func (s *Service) InitWorkspace(ctx context.Context, req InitRequest) (InitResult, error) {
	return dispatch[InitResult](ctx, s, workspacetypes.CmdInitWorkspace, req)
}

// ResolveWorkspace finds a registered project and the caller's agent_id.
func (s *Service) ResolveWorkspace(ctx context.Context, req ResolveRequest) (ResolveResult, error) {
	return dispatch[ResolveResult](ctx, s, workspacetypes.CmdResolveWorkspace, req)
}

// ListProjects returns the registered projects.
func (s *Service) ListProjects(ctx context.Context) ([]ProjectRecord, error) {
	return dispatch[[]ProjectRecord](ctx, s, workspacetypes.CmdListProjects, nil)
}

// ReadPlan returns plan.md or one of its sections.
func (s *Service) ReadPlan(ctx context.Context, req ReadPlanRequest) (ReadPlanResult, error) {
	return dispatch[ReadPlanResult](ctx, s, plantypes.CmdReadPlan, req)
}

// CheckPlanTask sets one plan task's checkbox and note.
func (s *Service) CheckPlanTask(ctx context.Context, req CheckPlanTaskRequest) (CheckPlanTaskResult, error) {
	return dispatch[CheckPlanTaskResult](ctx, s, plantypes.CmdCheckPlanTask, req)
}

// PostStatus appends a status record to the events stream.
func (s *Service) PostStatus(ctx context.Context, req PostStatusRequest) (PostStatusResult, error) {
	return dispatch[PostStatusResult](ctx, s, synctypes.CmdPostStatus, req)
}

// ReadEvents reads one record stream.
func (s *Service) ReadEvents(ctx context.Context, req ReadEventsRequest) (ReadEventsResult, error) {
	return dispatch[ReadEventsResult](ctx, s, synctypes.CmdReadEvents, req)
}
