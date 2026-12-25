// Package sync appends to and reads the events and feedback JSONL streams and
// keeps each agent's read cursor.
package sync

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/bus"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/fsutil"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/system"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/sync/types"
	workspacetypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

const (
	systemName    = "sync"
	systemVersion = "0.1.0"
	streamLock    = ".sync.lock"
	cursorLock    = ".cursors.lock"
)

// Config is the JSON configuration file schema. All fields are optional.
type Config struct {
	LockTimeoutMS int `json:"lock_timeout_ms,omitempty"`
}

// overrides is the whitelist of user-overridable Config fields.
type overrides struct {
	LockTimeoutMS *int `json:"lock_timeout_ms"`
}

type state int

const (
	stateNew state = iota
	stateInitialized
	stateStarted
	stateStopping
	stateStopped
)

// System is the sync system. Create it with New; it runs once.
type System struct {
	bus *bus.Bus
	cfg Config // set by Initialize, read-only afterwards

	mu     sync.Mutex
	state  state
	health system.HealthStatus

	wg sync.WaitGroup // in-flight operations
}

var _ system.System = (*System)(nil)

// New returns an uninitialised sync system publishing on b.
func New(b *bus.Bus) *System {
	return &System{bus: b, health: system.HealthStatus{State: system.HealthStopped}}
}

// Name returns "sync".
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
			Kind:    workspacetypes.EventConfigRejected,
			Source:  systemName,
			Payload: workspacetypes.ConfigRejectedEvent{System: systemName, Reason: err.Error()},
		})
		return fail("configuration rejected", err)
	}
	s.cfg = cfg
	// A failure part-way leaves earlier commands registered on this bus, so the
	// bus must then be discarded.
	for name, handler := range map[string]bus.CommandHandler{
		types.CmdPostStatus:    s.handlePost,
		types.CmdAppendRecord:  s.handleAppend,
		types.CmdReadEvents:    s.handleReadEvents,
		types.CmdReadCursor:    s.handleReadCursor,
		types.CmdAdvanceCursor: s.handleAdvance,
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
	cfg := Config{LockTimeoutMS: 5000}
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
		if o.LockTimeoutMS != nil {
			cfg.LockTimeoutMS = *o.LockTimeoutMS
		}
	}
	if cfg.LockTimeoutMS <= 0 {
		return cfg, errors.New("lock_timeout_ms must be positive")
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

// Start enables operations. ctx bounds startup only.
func (s *System) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateInitialized {
		return invalidState("Start")
	}
	if err := ctx.Err(); err != nil {
		s.health = system.HealthStatus{State: system.HealthFailed, Detail: "context done"}
		return wserror.Wrap(system.SystemErrStartFailed, "context done", systemName, err)
	}
	s.state = stateStarted
	s.health = system.HealthStatus{State: system.HealthHealthy}
	return nil
}

// Stop refuses new operations and waits for in-flight operations. If ctx ends first it
// returns StopFailed and may be called again.
func (s *System) Stop(ctx context.Context) error {
	s.mu.Lock()
	if s.state != stateStarted && s.state != stateStopping {
		s.mu.Unlock()
		return invalidState("Stop")
	}
	s.state = stateStopping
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
		Kind:    types.EventSyncHealthChanged,
		Source:  systemName,
		Payload: workspacetypes.HealthChangedEvent{System: systemName, State: string(h), Detail: detail},
	}
	if cause != nil {
		code := workspacetypes.WorkspaceErrIOFailed
		ev.Error = &bus.ErrorDetail{
			Code:     string(code),
			Severity: bus.ErrorSeverity(code.Severity()),
			Message:  cause.Error(),
			Source:   systemName,
		}
	}
	s.bus.Publish(ev)
}

// report moves between Healthy and Degraded after file I/O.
func (s *System) report(cause error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != stateStarted {
		return
	}
	if cause != nil {
		s.setHealthLocked(system.HealthDegraded, "sync I/O failed: "+cause.Error(), cause)
		return
	}
	s.setHealthLocked(system.HealthHealthy, "", nil)
}

// ioError codes an unexpected file failure and marks the system degraded.
func (s *System) ioError(message string, cause error) error {
	if errors.Is(cause, fsutil.ErrLockTimeout) {
		return wserror.Wrap(workspacetypes.WorkspaceErrLockTimeout, message, systemName, cause)
	}
	s.report(cause)
	return wserror.Wrap(workspacetypes.WorkspaceErrIOFailed, message, systemName, cause)
}

type target struct {
	wsDir, projectID, agentID string
}

// resolve locates the workspace directory, which must already exist: taking a
// lock would otherwise create it.
func (s *System) resolve(ctx context.Context, wsDir, slug, path, agentID string) (target, error) {
	t := target{wsDir: wsDir, projectID: slug, agentID: agentID}
	if wsDir == "" {
		out, err := s.bus.Dispatch(ctx, bus.Command{
			Name:   workspacetypes.CmdResolveWorkspace,
			Source: systemName,
			Payload: workspacetypes.ResolveRequest{
				Slug: slug, Path: path,
				Identity: workspacetypes.IdentityInput{ExplicitFlag: agentID},
			},
		})
		if err != nil {
			return target{}, err
		}
		res, ok := out.(workspacetypes.ResolveResult)
		if !ok {
			return target{}, wserror.New(bus.ErrCodeInvalidCommand,
				fmt.Sprintf("ResolveWorkspace returned %T", out), systemName)
		}
		t = target{wsDir: res.Project.WSDir, projectID: res.Project.Slug, agentID: res.Identity.AgentID}
	}
	t.wsDir = filepath.Clean(t.wsDir)
	info, err := os.Stat(t.wsDir)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return target{}, wserror.New(workspacetypes.WorkspaceErrNotInitialized,
			"workspace directory is missing: "+t.wsDir, systemName)
	}
	if err != nil {
		return target{}, s.ioError("stat workspace directory", err)
	}
	return t, nil
}

// locked runs fn under the named lock in wsDir and codes uncoded failures.
func (s *System) locked(ctx context.Context, wsDir, name string, fn func() error) error {
	lockCtx, cancel := context.WithTimeout(ctx, time.Duration(s.cfg.LockTimeoutMS)*time.Millisecond)
	defer cancel()
	err := fsutil.WithFileLock(lockCtx, filepath.Join(wsDir, name), fn)
	if err == nil {
		s.report(nil)
		return nil
	}
	var coded *wserror.Error[types.SyncErrorCode]
	if errors.As(err, &coded) {
		if coded.Code == types.SyncErrCursorFailed {
			s.report(err)
		}
		return err
	}
	return s.ioError("access "+wsDir, err)
}

func streamFile(stream string) (string, error) {
	switch stream {
	case "", types.StreamEvents:
		return workspacetypes.EventsFile, nil
	case types.StreamFeedback:
		return workspacetypes.FeedbackFile, nil
	}
	return "", invalidEnvelope("unknown stream " + strconv.Quote(stream))
}

func invalidEnvelope(message string) error {
	return wserror.New(types.SyncErrInvalidEnvelope, message, systemName)
}

type scanned struct {
	latest       uint64
	corrupt      int
	unterminated bool // the last line lacks its newline
}

// scan calls visit for every valid record of path. A missing file is empty.
func scan(path string, visit func(types.Record)) (out scanned, err error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	r := bufio.NewReader(f)
	for {
		line, readErr := r.ReadBytes('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return out, readErr
		}
		if len(line) > 0 {
			out.unterminated = line[len(line)-1] != '\n'
		}
		if body := bytes.TrimSpace(line); len(body) > 0 {
			var record types.Record
			if json.Unmarshal(body, &record) != nil || record.Seq == 0 || record.Kind == "" || record.AgentID == "" {
				out.corrupt++
			} else {
				out.latest = max(out.latest, record.Seq)
				if visit != nil {
					visit(record)
				}
			}
		}
		if readErr != nil {
			return out, nil
		}
	}
}

// appendRecord stamps record with the next seq and writes it. published, if set,
// runs under the lock so events follow seq order.
func (s *System) appendRecord(ctx context.Context, wsDir, file string, record types.Record,
	published func(types.Record),
) (types.Record, error) {
	if record.Kind == "" {
		return types.Record{}, invalidEnvelope("kind is required")
	}
	if record.AgentID == "" {
		return types.Record{}, invalidEnvelope("agent_id is required")
	}
	if len(record.Payload) > 0 && !json.Valid(record.Payload) {
		return types.Record{}, invalidEnvelope("payload is not valid JSON")
	}
	if record.TargetAgent == "" {
		record.TargetAgent = types.TargetAll
	}

	path := filepath.Join(wsDir, file)
	err := s.locked(ctx, wsDir, streamLock, func() error {
		found, err := scan(path, nil)
		if err != nil {
			return err
		}
		record.Seq = found.latest + 1
		record.TS = time.Now().UTC()
		line, err := json.Marshal(record)
		if err != nil {
			return err
		}
		line = append(line, '\n')
		// Keep a truncated earlier write from swallowing this record.
		if found.unterminated {
			line = append([]byte{'\n'}, line...)
		}
		if err := appendSynced(path, line); err != nil {
			return err
		}
		if published != nil {
			published(record)
		}
		return nil
	})
	if err != nil {
		return types.Record{}, err
	}
	return record, nil
}

func appendSynced(path string, data []byte) (err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Sync()
}

// PostStatus appends a status record to events.jsonl and publishes it.
func (s *System) PostStatus(ctx context.Context, req types.PostStatusRequest) (types.PostStatusResult, error) {
	var result types.PostStatusResult
	done, err := s.begin(types.CmdPostStatus)
	if err != nil {
		return result, err
	}
	defer done()

	if strings.TrimSpace(req.Message) == "" {
		return result, invalidEnvelope("message is required")
	}
	if req.State == "" {
		req.State = types.StateInfo
	}
	body, err := json.Marshal(types.StatusPayload{Message: req.Message, State: req.State})
	if err != nil {
		return result, invalidEnvelope(err.Error())
	}
	t, err := s.resolve(ctx, req.WSDir, req.Slug, req.Path, req.AgentID)
	if err != nil {
		return result, err
	}
	if req.ProjectID == "" {
		req.ProjectID = t.projectID
	}
	result.Record, err = s.appendRecord(ctx, t.wsDir, workspacetypes.EventsFile, types.Record{
		ProjectID:   req.ProjectID,
		AgentID:     t.agentID,
		ParentAgent: req.ParentAgent,
		TaskID:      req.TaskID,
		TargetAgent: req.TargetAgent,
		Kind:        types.KindStatus,
		Payload:     body,
	}, func(record types.Record) {
		s.bus.Publish(bus.Event{
			Kind:          types.EventStatusUpdated,
			Source:        systemName,
			CorrelationID: req.CorrelationID,
			Payload:       record,
		})
	})
	return result, err
}

// AppendRecord appends one record to a stream. It publishes no event.
func (s *System) AppendRecord(ctx context.Context, req types.AppendRecordRequest) (types.AppendRecordResult, error) {
	var result types.AppendRecordResult
	done, err := s.begin(types.CmdAppendRecord)
	if err != nil {
		return result, err
	}
	defer done()

	file, err := streamFile(req.Stream)
	if err != nil {
		return result, err
	}
	t, err := s.resolve(ctx, req.WSDir, "", "", req.AgentID)
	if err != nil {
		return result, err
	}
	if req.ProjectID == "" {
		req.ProjectID = t.projectID
	}
	result.Record, err = s.appendRecord(ctx, t.wsDir, file, types.Record{
		ProjectID:   req.ProjectID,
		AgentID:     t.agentID,
		ParentAgent: req.ParentAgent,
		TaskID:      req.TaskID,
		TargetAgent: req.TargetAgent,
		Kind:        req.Kind,
		Payload:     req.Payload,
	}, nil)
	return result, err
}

// ReadEvents returns a consistent snapshot of one stream, skipping and counting
// corrupt lines.
func (s *System) ReadEvents(ctx context.Context, req types.ReadEventsRequest) (types.ReadEventsResult, error) {
	result := types.ReadEventsResult{Records: []types.Record{}}
	done, err := s.begin(types.CmdReadEvents)
	if err != nil {
		return result, err
	}
	defer done()

	file, err := streamFile(req.Stream)
	if err != nil {
		return result, err
	}
	t, err := s.resolve(ctx, req.WSDir, req.Slug, req.Path, "")
	if err != nil {
		return result, err
	}
	err = s.locked(ctx, t.wsDir, streamLock, func() error {
		found, err := scan(filepath.Join(t.wsDir, file), func(r types.Record) {
			if r.Seq <= req.SinceSeq || req.AgentID != "" && r.AgentID != req.AgentID ||
				req.Limit > 0 && len(result.Records) >= req.Limit {
				return
			}
			result.Records = append(result.Records, r)
		})
		result.LatestSeq, result.SkippedCorrupt = found.latest, found.corrupt
		return err
	})
	if err != nil {
		return types.ReadEventsResult{}, err
	}
	return result, nil
}

// cursor reads or raises one agent's entry. Other entries are kept verbatim.
func (s *System) cursor(ctx context.Context, wsDir, agentID string, eventSeq, feedbackSeq *uint64) (types.AgentCursor, error) {
	var cursor types.AgentCursor
	t, err := s.resolve(ctx, wsDir, "", "", agentID)
	if err != nil {
		return cursor, err
	}
	if t.agentID == "" {
		return cursor, invalidEnvelope("agent_id is required")
	}
	path := filepath.Join(t.wsDir, workspacetypes.CursorsFile)
	failed := func(message string, cause error) error {
		return wserror.Wrap(types.SyncErrCursorFailed, message, systemName, cause)
	}
	err = s.locked(ctx, t.wsDir, cursorLock, func() error {
		entries := map[string]json.RawMessage{}
		data, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return failed("read cursors", err)
		default:
			if err := json.Unmarshal(data, &entries); err != nil {
				return failed("corrupt "+path, err)
			}
			if entries == nil {
				entries = map[string]json.RawMessage{}
			}
		}
		if raw, ok := entries[t.agentID]; ok {
			if err := json.Unmarshal(raw, &cursor); err != nil {
				return failed("corrupt cursor for "+t.agentID, err)
			}
		}

		changed := false
		raise := func(position, to *uint64) {
			if to != nil && *to > *position {
				*position, changed = *to, true
			}
		}
		raise(&cursor.EventSeq, eventSeq)
		raise(&cursor.FeedbackSeq, feedbackSeq)
		if !changed {
			return nil
		}
		cursor.UpdatedAt = time.Now().UTC()
		if entries[t.agentID], err = json.Marshal(cursor); err != nil {
			return failed("encode cursor", err)
		}
		if data, err = json.MarshalIndent(entries, "", "  "); err != nil {
			return failed("encode cursors", err)
		}
		if err := fsutil.AtomicWriteFile(path, append(data, '\n'), 0o644); err != nil {
			return failed("write cursors", err)
		}
		return nil
	})
	if err != nil {
		return types.AgentCursor{}, err
	}
	return cursor, nil
}

// ReadCursor returns an agent's cursor, zero if it never advanced.
func (s *System) ReadCursor(ctx context.Context, req types.ReadCursorRequest) (types.AgentCursor, error) {
	done, err := s.begin(types.CmdReadCursor)
	if err != nil {
		return types.AgentCursor{}, err
	}
	defer done()
	return s.cursor(ctx, req.WSDir, req.AgentID, nil, nil)
}

// AdvanceCursor raises an agent's cursor; positions never move backwards.
func (s *System) AdvanceCursor(ctx context.Context, req types.AdvanceCursorRequest) (types.AgentCursor, error) {
	done, err := s.begin(types.CmdAdvanceCursor)
	if err != nil {
		return types.AgentCursor{}, err
	}
	defer done()
	return s.cursor(ctx, req.WSDir, req.AgentID, req.EventSeq, req.FeedbackSeq)
}

func payload[T any](cmd bus.Command) (T, error) {
	v, ok := cmd.Payload.(T)
	if !ok {
		return v, wserror.New(bus.ErrCodeInvalidCommand,
			fmt.Sprintf("%s: payload must be %T, got %T", cmd.Name, v, cmd.Payload), systemName)
	}
	return v, nil
}

func (s *System) handlePost(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.PostStatusRequest](cmd)
	if err != nil {
		return nil, err
	}
	if req.CorrelationID == "" {
		req.CorrelationID = cmd.CorrelationID
	}
	return s.PostStatus(ctx, req)
}

func (s *System) handleAppend(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.AppendRecordRequest](cmd)
	if err != nil {
		return nil, err
	}
	return s.AppendRecord(ctx, req)
}

func (s *System) handleReadEvents(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.ReadEventsRequest](cmd)
	if err != nil {
		return nil, err
	}
	return s.ReadEvents(ctx, req)
}

func (s *System) handleReadCursor(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.ReadCursorRequest](cmd)
	if err != nil {
		return nil, err
	}
	return s.ReadCursor(ctx, req)
}

func (s *System) handleAdvance(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.AdvanceCursorRequest](cmd)
	if err != nil {
		return nil, err
	}
	return s.AdvanceCursor(ctx, req)
}
