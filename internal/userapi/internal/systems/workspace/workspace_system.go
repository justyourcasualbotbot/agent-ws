// Package workspace registers projects, resolves their roots and caller
// identity, and watches their workspace directories.
package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	wserror "github.com/ws-base-libs/ws-error-go"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/bus"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/fsutil"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/system"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/internal"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

const (
	systemName    = "workspace"
	systemVersion = "0.1.0"
)

// Config is the JSON configuration file schema. All fields are optional.
type Config struct {
	RegistryPath  string `json:"registry_path,omitempty"`
	WSDir         string `json:"ws_dir,omitempty"`
	DebounceMS    int    `json:"debounce_ms,omitempty"`
	LockTimeoutMS int    `json:"lock_timeout_ms,omitempty"`
	GitTimeoutMS  int    `json:"git_timeout_ms,omitempty"`
}

// overrides is the whitelist of user-overridable Config fields.
type overrides struct {
	WSDir         *string `json:"ws_dir"`
	DebounceMS    *int    `json:"debounce_ms"`
	LockTimeoutMS *int    `json:"lock_timeout_ms"`
	GitTimeoutMS  *int    `json:"git_timeout_ms"`
}

type state int

const (
	stateNew state = iota
	stateInitialized
	stateStarted
	stateStopping
	stateStopped
)

// System is the workspace system. Create it with New; it runs once.
type System struct {
	bus *bus.Bus

	// Set by New, read-only afterwards.
	registryPath string
	noWatch      bool

	// Set by Initialize, read-only afterwards.
	cfg      Config
	git      internal.Git
	registry internal.Registry

	mu      sync.Mutex
	state   state
	health  system.HealthStatus
	watcher *fsnotify.Watcher
	watched map[string]string // workspace directory -> slug
	cancel  context.CancelFunc

	wg sync.WaitGroup // watcher goroutine and in-flight operations
}

var _ system.System = (*System)(nil)

// Option configures a System.
type Option func(*System)

// WithoutWatcher disables file watching, for one-shot processes that exit before
// a change could be reported.
func WithoutWatcher() Option {
	return func(s *System) { s.noWatch = true }
}

// WithRegistryPath overrides the registry location from the configuration; an
// empty path changes nothing.
func WithRegistryPath(path string) Option {
	return func(s *System) { s.registryPath = path }
}

// New returns an uninitialised workspace system publishing on b.
func New(b *bus.Bus, opts ...Option) *System {
	s := &System{
		bus:     b,
		health:  system.HealthStatus{State: system.HealthStopped},
		watched: make(map[string]string),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Name returns "workspace".
func (s *System) Name() string { return systemName }

// Version returns the system version.
func (s *System) Version() string { return systemVersion }

// Health returns the current health.
func (s *System) Health() system.HealthStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.health
}

// Initialize loads configuration and registers the command handlers. An empty
// configPath selects the defaults.
func (s *System) Initialize(ctx context.Context, configPath string, userOverridesJSON []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateNew {
		return invalidState("Initialize")
	}
	fail := func(message string, cause error) error {
		return wserror.Wrap(system.SystemErrInitFailed, message, systemName, cause)
	}
	if err := ctx.Err(); err != nil {
		return fail("context done", err)
	}
	if s.bus == nil {
		return wserror.New(system.SystemErrInitFailed, "bus is required", systemName)
	}

	cfg, err := loadConfig(configPath, userOverridesJSON)
	if err != nil {
		s.bus.Publish(bus.Event{
			Kind:    types.EventConfigRejected,
			Source:  systemName,
			Payload: types.ConfigRejectedEvent{System: systemName, Reason: err.Error()},
		})
		return fail("configuration rejected", err)
	}
	if s.registryPath != "" {
		cfg.RegistryPath = s.registryPath
	}
	if cfg.RegistryPath == "" {
		if cfg.RegistryPath, err = internal.DefaultRegistryPath(); err != nil {
			return fail("locate registry", err)
		}
	}
	s.cfg = cfg
	s.git = internal.Git{Timeout: time.Duration(cfg.GitTimeoutMS) * time.Millisecond}
	s.registry = internal.Registry{Path: cfg.RegistryPath}

	// A failure part-way leaves earlier commands registered on this bus, so the
	// bus must then be discarded.
	for name, handler := range map[string]bus.CommandHandler{
		types.CmdInitWorkspace:    s.handleInit,
		types.CmdResolveWorkspace: s.handleResolve,
		types.CmdListProjects:     s.handleList,
	} {
		if err := s.bus.RegisterCommand(name, handler); err != nil {
			return fail("register command "+name, err)
		}
	}
	s.state = stateInitialized
	s.health = system.HealthStatus{State: system.HealthHealthy}
	return nil
}

func loadConfig(configPath string, userOverridesJSON []byte) (Config, error) {
	cfg := Config{DebounceMS: 100, LockTimeoutMS: 5000, GitTimeoutMS: 5000}
	if configPath != "" {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return cfg, err
		}
		if err := decodeStrict(data, &cfg); err != nil {
			return cfg, fmt.Errorf("config file: %w", err)
		}
	}
	if len(userOverridesJSON) > 0 {
		var o overrides
		if err := decodeStrict(userOverridesJSON, &o); err != nil {
			return cfg, fmt.Errorf("user overrides: %w", err)
		}
		if o.WSDir != nil {
			cfg.WSDir = *o.WSDir
		}
		for dst, src := range map[*int]*int{
			&cfg.DebounceMS: o.DebounceMS, &cfg.LockTimeoutMS: o.LockTimeoutMS, &cfg.GitTimeoutMS: o.GitTimeoutMS,
		} {
			if src != nil {
				*dst = *src
			}
		}
	}
	if cfg.DebounceMS <= 0 || cfg.LockTimeoutMS <= 0 || cfg.GitTimeoutMS <= 0 {
		return cfg, errors.New("debounce_ms, lock_timeout_ms and git_timeout_ms must be positive")
	}
	return cfg, nil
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

// Start watches the registered workspace directories. ctx bounds startup only.
func (s *System) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateInitialized {
		return invalidState("Start")
	}
	fail := func(message string, cause error) error {
		s.health = system.HealthStatus{State: system.HealthFailed, Detail: message}
		return wserror.Wrap(system.SystemErrStartFailed, message, systemName, cause)
	}
	if err := ctx.Err(); err != nil {
		return fail("context done", err)
	}
	if s.noWatch {
		s.cancel = func() {}
		s.state = stateStarted
		s.health = system.HealthStatus{State: system.HealthHealthy}
		return nil
	}
	file, err := s.registry.Load()
	if err != nil {
		return fail("load registry", err)
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fail("create watcher", err)
	}
	s.watcher = watcher

	var watchErr error
	for _, p := range file.Projects {
		// A registered project whose directory is gone is not a fault.
		if err := s.watchLocked(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			watchErr = err
		}
	}

	runCtx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.state = stateStarted
	s.health = system.HealthStatus{State: system.HealthHealthy}
	s.wg.Go(func() { s.watch(runCtx, watcher) })
	if watchErr != nil {
		s.setHealthLocked(system.HealthDegraded, "watch failed: "+watchErr.Error(), watchErr)
	}
	return nil
}

// Stop ends the watcher and waits for in-flight operations. If ctx ends first it
// returns StopFailed and may be called again.
func (s *System) Stop(ctx context.Context) error {
	s.mu.Lock()
	if s.state != stateStarted && s.state != stateStopping {
		s.mu.Unlock()
		return invalidState("Stop")
	}
	s.state = stateStopping
	s.cancel()
	s.mu.Unlock()

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		s.mu.Lock()
		defer s.mu.Unlock()
		s.health = system.HealthStatus{State: system.HealthFailed, Detail: "stop timed out"}
		return wserror.Wrap(system.SystemErrStopFailed, "stop timed out", systemName, ctx.Err())
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = stateStopped
	s.setHealthLocked(system.HealthStopped, "", nil)
	return nil
}

func invalidState(op string) error {
	return wserror.New(system.SystemErrInvalidState, op+" called out of order", systemName)
}

// begin admits an operation while started; the caller must run the returned func.
func (s *System) begin(op string) (func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateStarted {
		return nil, invalidState(op)
	}
	s.wg.Add(1)
	return s.wg.Done, nil
}

func (s *System) setHealthLocked(h system.Health, detail string, cause error) {
	if s.health.State == h {
		return
	}
	s.health = system.HealthStatus{State: h, Detail: detail}
	ev := bus.Event{
		Kind:    types.EventWorkspaceHealthChanged,
		Source:  systemName,
		Payload: types.HealthChangedEvent{System: systemName, State: string(h), Detail: detail},
	}
	if cause != nil {
		ev.Error = &bus.ErrorDetail{
			Code:     string(types.WorkspaceErrIOFailed),
			Severity: bus.ErrorSeverity(types.WorkspaceErrIOFailed.Severity()),
			Message:  cause.Error(),
			Source:   systemName,
		}
	}
	s.bus.Publish(ev)
}

func (s *System) watchLocked(p types.ProjectRecord) error {
	if err := s.watcher.Add(p.WSDir); err != nil {
		return err
	}
	s.watched[p.WSDir] = p.Slug
	return nil
}

func (s *System) addWatch(p types.ProjectRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateStarted || s.watcher == nil {
		return
	}
	if err := s.watchLocked(p); err != nil {
		s.setHealthLocked(system.HealthDegraded, "watch failed: "+err.Error(), err)
	}
}

// watch coalesces changes per directory: a batch is published one debounce
// interval after its first change, so continuous writes cannot starve it.
func (s *System) watch(ctx context.Context, watcher *fsnotify.Watcher) {
	defer func() { _ = watcher.Close() }()

	type batch struct {
		due   time.Time
		files map[string]struct{}
	}
	pending := make(map[string]*batch)
	debounce := time.Duration(s.cfg.DebounceMS) * time.Millisecond
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()

	rearm := func() {
		var next time.Time
		for _, b := range pending {
			if next.IsZero() || b.due.Before(next) {
				next = b.due
			}
		}
		if !next.IsZero() {
			timer.Reset(time.Until(next))
		}
	}
	degrade := func(err error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.state == stateStarted {
			s.setHealthLocked(system.HealthDegraded, "watcher error: "+err.Error(), err)
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			degrade(err)
		case ev, ok := <-watcher.Events:
			if !ok {
				return
			}
			dir, name := filepath.Dir(ev.Name), filepath.Base(ev.Name)
			if ev.Op == fsnotify.Chmod || strings.HasPrefix(name, ".tmp-") || strings.HasSuffix(name, ".lock") {
				continue
			}
			s.mu.Lock()
			_, watched := s.watched[dir]
			s.mu.Unlock()
			if !watched {
				continue
			}
			b := pending[dir]
			if b == nil {
				b = &batch{due: time.Now().Add(debounce), files: make(map[string]struct{})}
				pending[dir] = b
				rearm()
			}
			b.files[name] = struct{}{}
		case now := <-timer.C:
			for dir, b := range pending {
				if b.due.After(now) {
					continue
				}
				delete(pending, dir)
				files := make([]string, 0, len(b.files))
				for f := range b.files {
					files = append(files, f)
				}
				slices.Sort(files)
				s.mu.Lock()
				slug := s.watched[dir]
				s.mu.Unlock()
				s.bus.Publish(bus.Event{
					Kind:    types.EventWorkspaceDiskChanged,
					Source:  systemName,
					Payload: types.DiskChangedEvent{Slug: slug, WSDir: dir, Files: files},
				})
			}
			rearm()
		}
	}
}

// coded maps a failure onto a workspace error.
func coded(message string, cause error) error {
	var existing *wserror.Error[types.WorkspaceErrorCode]
	if errors.As(cause, &existing) {
		return cause
	}
	code := types.WorkspaceErrIOFailed
	switch {
	case errors.Is(cause, fsutil.ErrLockTimeout):
		code = types.WorkspaceErrLockTimeout
	case errors.Is(cause, fsutil.ErrPathEscape):
		code = types.WorkspaceErrPathEscape
	}
	return wserror.Wrap(code, message, systemName, cause)
}

func (s *System) root(ctx context.Context, path string) (string, error) {
	if path == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", coded("working directory", err)
		}
		path = wd
	}
	root, err := s.git.Root(ctx, path)
	if err != nil {
		return "", coded("resolve project root", err)
	}
	return root, nil
}

// InitWorkspace creates the Phase 1 files and registers the project. Existing
// files are never modified. Re-initialising a registered root keeps its slug
// unless req.Slug is set, and its directory unless req.Update is set with a new
// one.
func (s *System) InitWorkspace(ctx context.Context, req types.InitRequest) (types.InitResult, error) {
	return s.initWorkspace(ctx, req, "")
}

func (s *System) initWorkspace(ctx context.Context, req types.InitRequest, correlationID string) (types.InitResult, error) {
	var result types.InitResult
	done, err := s.begin(types.CmdInitWorkspace)
	if err != nil {
		return result, err
	}
	defer done()

	root, err := s.root(ctx, req.Path)
	if err != nil {
		return result, err
	}
	requested := req.Dir
	if requested == "" {
		requested = os.Getenv("WS_DIR")
	}

	lockCtx, cancel := context.WithTimeout(ctx, time.Duration(s.cfg.LockTimeoutMS)*time.Millisecond)
	defer cancel()
	err = s.registry.Update(lockCtx, func(file *types.RegistryFile) (bool, error) {
		i := slices.IndexFunc(file.Projects, func(p types.ProjectRecord) bool { return p.RootPath == root })
		dir := requested
		switch {
		case i >= 0 && (!req.Update || dir == ""):
			dir = file.Projects[i].WSDir
		case dir == "":
			dir = s.cfg.WSDir
		}
		if dir == "" {
			dir = types.DefaultWSDir
		}
		// Relative directories stay inside the root; absolute ones are an
		// explicit choice by the caller.
		if !filepath.IsAbs(dir) {
			confined, err := fsutil.ConfinePath(root, dir)
			if err != nil {
				return false, err
			}
			dir = confined
		}
		dir = filepath.Clean(dir)

		created, err := createLayout(dir)
		if err != nil {
			return false, err
		}
		if dir, err = filepath.EvalSymlinks(dir); err != nil {
			return false, err
		}
		result.CreatedFiles = created

		now := time.Now().UTC()
		var slug string
		if req.Slug != "" {
			others := slices.DeleteFunc(slices.Clone(file.Projects), func(p types.ProjectRecord) bool { return p.RootPath == root })
			slug = internal.UniqueSlug(req.Slug, others)
		} else if i < 0 {
			slug = internal.AllocateSlug(root, file.Projects)
		}
		if i < 0 {
			result.Created = true
			result.Project = types.ProjectRecord{
				Slug:      slug,
				RootPath:  root,
				WSDir:     dir,
				CreatedAt: now,
				UpdatedAt: now,
			}
			file.Projects = append(file.Projects, result.Project)
			return true, nil
		}
		changed := file.Projects[i].WSDir != dir || slug != "" && file.Projects[i].Slug != slug
		if changed {
			file.Projects[i].WSDir, file.Projects[i].UpdatedAt = dir, now
			if slug != "" {
				file.Projects[i].Slug = slug
			}
		}
		result.Project = file.Projects[i]
		return changed, nil
	})
	if err != nil {
		return types.InitResult{}, coded("initialize workspace", err)
	}

	result.GitignoreWarning = s.git.Unignored(ctx, root, result.Project.WSDir)
	s.addWatch(result.Project)
	s.bus.Publish(bus.Event{
		Kind:          types.EventWorkspaceInitialized,
		Source:        systemName,
		CorrelationID: correlationID,
		Payload:       result,
	})
	return result, nil
}

// createLayout creates dir and any missing Phase 1 files, returning their names.
func createLayout(dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var created []string
	for _, f := range []struct{ name, content string }{
		{types.PlanFile, "# Plan\n"},
		{types.EventsFile, ""},
		{types.FeedbackFile, ""},
		{types.CursorsFile, "{}\n"},
	} {
		file, err := os.OpenFile(filepath.Join(dir, f.name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		_, writeErr := file.WriteString(f.content)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return nil, err
		}
		created = append(created, f.name)
	}
	return created, nil
}

// ResolveWorkspace finds a registered project and the caller's agent_id.
func (s *System) ResolveWorkspace(ctx context.Context, req types.ResolveRequest) (types.ResolveResult, error) {
	var result types.ResolveResult
	done, err := s.begin(types.CmdResolveWorkspace)
	if err != nil {
		return result, err
	}
	defer done()

	file, err := s.registry.Load()
	if err != nil {
		return result, coded("load registry", err)
	}

	worktree := req.Path
	var match func(types.ProjectRecord) bool
	var missing error
	if req.Slug != "" {
		match = func(p types.ProjectRecord) bool { return p.Slug == req.Slug }
		missing = wserror.New(types.WorkspaceErrSlugNotFound, "no project with slug "+req.Slug, systemName)
	} else {
		root, err := s.root(ctx, req.Path)
		if err != nil {
			return result, err
		}
		match = func(p types.ProjectRecord) bool { return p.RootPath == root }
		missing = wserror.New(types.WorkspaceErrNotInitialized, "project is not initialized: "+root, systemName)
		if worktree == "" {
			worktree = "."
		}
	}
	i := slices.IndexFunc(file.Projects, match)
	if i < 0 {
		return result, missing
	}
	project := file.Projects[i]
	if info, err := os.Stat(project.WSDir); errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return result, wserror.New(types.WorkspaceErrNotInitialized, "workspace directory is missing: "+project.WSDir, systemName)
	} else if err != nil {
		return result, coded("stat workspace directory", err)
	}

	identity := req.Identity
	if identity.EnvAgentID == "" {
		identity.EnvAgentID = os.Getenv("WS_AGENT_ID")
	}
	if identity.ThreadID == "" {
		identity.ThreadID = os.Getenv("T3CODE_THREAD_ID")
	}
	if identity.WorktreeDir == "" {
		identity.WorktreeDir = worktree
	}
	if identity.WorktreeDir == "" {
		identity.WorktreeDir = project.RootPath
	}

	s.addWatch(project)
	return types.ResolveResult{Project: project, Identity: s.git.ResolveAgentID(ctx, identity)}, nil
}

// ListProjects returns the registered projects in registration order.
func (s *System) ListProjects(context.Context) ([]types.ProjectRecord, error) {
	done, err := s.begin(types.CmdListProjects)
	if err != nil {
		return nil, err
	}
	defer done()

	file, err := s.registry.Load()
	if err != nil {
		return nil, coded("load registry", err)
	}
	return file.Projects, nil
}

func payload[T any](cmd bus.Command) (T, error) {
	v, ok := cmd.Payload.(T)
	if !ok {
		return v, wserror.New(bus.ErrCodeInvalidCommand,
			fmt.Sprintf("%s: payload must be %T, got %T", cmd.Name, v, cmd.Payload), systemName)
	}
	return v, nil
}

func (s *System) handleInit(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.InitRequest](cmd)
	if err != nil {
		return nil, err
	}
	return s.initWorkspace(ctx, req, cmd.CorrelationID)
}

func (s *System) handleResolve(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.ResolveRequest](cmd)
	if err != nil {
		return nil, err
	}
	return s.ResolveWorkspace(ctx, req)
}

func (s *System) handleList(ctx context.Context, _ bus.Command) (any, error) {
	return s.ListProjects(ctx)
}
