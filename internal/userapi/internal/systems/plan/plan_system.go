// Package plan reads plan.md and toggles its checkable tasks by stable anchor.
package plan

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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	wserror "github.com/ws-base-libs/ws-error-go"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/bus"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/fsutil"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/system"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/plan/types"
	workspacetypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

const (
	systemName    = "plan"
	systemVersion = "0.1.0"
	lockFile      = ".plan.lock"
	noteMarker    = "<!-- note -->"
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

// System is the plan system. Create it with New; it runs once.
type System struct {
	bus *bus.Bus
	cfg Config // set by Initialize, read-only afterwards

	mu          sync.Mutex
	state       state
	health      system.HealthStatus
	unsubscribe func()

	wg sync.WaitGroup // in-flight operations
}

var _ system.System = (*System)(nil)

// New returns an uninitialised plan system publishing on b.
func New(b *bus.Bus) *System {
	return &System{bus: b, health: system.HealthStatus{State: system.HealthStopped}}
}

// Name returns "plan".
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
		types.CmdReadPlan:      s.handleRead,
		types.CmdCheckPlanTask: s.handleCheck,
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

// Start subscribes to workspace disk changes. ctx bounds startup only.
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
	s.unsubscribe = s.bus.Subscribe(systemName, []string{workspacetypes.EventWorkspaceDiskChanged},
		bus.CapacityPlan, s.onDiskChanged)
	s.state = stateStarted
	s.health = system.HealthStatus{State: system.HealthHealthy}
	return nil
}

// Stop unsubscribes and waits for in-flight operations. If ctx ends first it
// returns StopFailed and may be called again.
func (s *System) Stop(ctx context.Context) error {
	s.mu.Lock()
	if s.state != stateStarted && s.state != stateStopping {
		s.mu.Unlock()
		return invalidState("Stop")
	}
	s.state = stateStopping
	s.unsubscribe()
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
		Kind:    types.EventPlanHealthChanged,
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
		s.setHealthLocked(system.HealthDegraded, "plan I/O failed: "+cause.Error(), cause)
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

func (s *System) resolve(ctx context.Context, wsDir, slug, path, agentID string) (target, error) {
	if wsDir != "" {
		return target{wsDir: filepath.Clean(wsDir), projectID: slug, agentID: agentID}, nil
	}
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
	return target{wsDir: res.Project.WSDir, projectID: res.Project.Slug, agentID: res.Identity.AgentID}, nil
}

func (s *System) load(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, wserror.Wrap(types.PlanErrNotFound, "no plan at "+path, systemName, err)
	}
	if err != nil {
		return nil, s.ioError("read plan", err)
	}
	return data, nil
}

// ReadPlan returns the whole plan, or the subtree of the heading whose slug or
// case-insensitive title equals req.Section.
func (s *System) ReadPlan(ctx context.Context, req types.ReadPlanRequest) (types.ReadPlanResult, error) {
	var result types.ReadPlanResult
	done, err := s.begin(types.CmdReadPlan)
	if err != nil {
		return result, err
	}
	defer done()

	t, err := s.resolve(ctx, req.WSDir, req.Slug, req.Path, "")
	if err != nil {
		return result, err
	}
	data, err := s.load(filepath.Join(t.wsDir, workspacetypes.PlanFile))
	if err != nil {
		return result, err
	}
	s.report(nil)
	doc := parse(string(data))
	if req.Section == "" {
		return types.ReadPlanResult{Markdown: string(data), Headings: doc.headings, Tasks: doc.tasks}, nil
	}

	i := slices.IndexFunc(doc.headings, func(h types.PlanHeading) bool { return strings.EqualFold(h.Slug, req.Section) })
	if i < 0 {
		i = slices.IndexFunc(doc.headings, func(h types.PlanHeading) bool { return strings.EqualFold(h.Title, req.Section) })
	}
	if i < 0 {
		return result, wserror.New(types.PlanErrAnchorNotFound, "no section "+strconv.Quote(req.Section), systemName)
	}
	start := doc.headings[i]
	end, last := len(doc.lines), len(doc.headings)
	for j := i + 1; j < len(doc.headings); j++ {
		if doc.headings[j].Level <= start.Level {
			end, last = doc.headings[j].Line-1, j
			break
		}
	}
	result.Markdown = strings.Join(doc.lines[start.Line-1:end], "\n")
	if end < len(doc.lines) {
		result.Markdown += "\n"
	}
	result.Section = start.Slug
	result.Headings = doc.headings[i:last]
	result.Tasks = []types.PlanTask{}
	for _, task := range doc.tasks {
		if task.Line >= start.Line && task.Line <= end {
			result.Tasks = append(result.Tasks, task)
		}
	}
	return result, nil
}

// CheckPlanTask sets one task's checkbox and note under the plan lock. Events
// are published only when plan.md changed.
func (s *System) CheckPlanTask(ctx context.Context, req types.CheckPlanTaskRequest) (types.CheckPlanTaskResult, error) {
	var result types.CheckPlanTaskResult
	done, err := s.begin(types.CmdCheckPlanTask)
	if err != nil {
		return result, err
	}
	defer done()

	t, err := s.resolve(ctx, req.WSDir, req.Slug, req.Path, req.AgentID)
	if err != nil {
		return result, err
	}
	path := filepath.Join(t.wsDir, workspacetypes.PlanFile)
	// Checked before locking, which would create a missing directory.
	if _, err := s.load(path); err != nil {
		return result, err
	}

	lockCtx, cancel := context.WithTimeout(ctx, time.Duration(s.cfg.LockTimeoutMS)*time.Millisecond)
	defer cancel()
	err = fsutil.WithFileLock(lockCtx, filepath.Join(t.wsDir, lockFile), func() error {
		data, err := s.load(path)
		if err != nil {
			return err
		}
		doc := parse(string(data))
		i, err := doc.find(req.ID)
		if err != nil {
			return err
		}
		task := doc.tasks[i]
		note := cleanNote(req.Note)
		if task.Checked == req.Checked && (note == "" || note == task.Note) {
			result = types.CheckPlanTaskResult{Task: task, Markdown: string(data)}
			return nil
		}

		line := task.Line - 1
		doc.lines[line] = rewrite(doc.lines[line], task, req.Checked, note)
		markdown := strings.Join(doc.lines, "\n")
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if err := fsutil.AtomicWriteFile(path, []byte(markdown), info.Mode().Perm()); err != nil {
			return err
		}
		updated := parse(markdown)
		result = types.CheckPlanTaskResult{Task: updated.tasks[i], Changed: true, Markdown: markdown}

		// Published under the lock so events follow the order of writes.
		s.bus.Publish(bus.Event{
			Kind:          types.EventPlanTaskChecked,
			Source:        systemName,
			CorrelationID: req.CorrelationID,
			Payload: types.PlanTaskCheckedEvent{
				ProjectID: t.projectID,
				AgentID:   t.agentID,
				TaskID:    result.Task.ID,
				Checked:   result.Task.Checked,
				Note:      result.Task.Note,
				Line:      result.Task.Line,
			},
		})
		s.publishUpdated(t.projectID, t.wsDir, updated, req.CorrelationID)
		return nil
	})
	if err != nil {
		var coded *wserror.Error[types.PlanErrorCode]
		var workspaceCoded *wserror.Error[workspacetypes.WorkspaceErrorCode]
		if errors.As(err, &coded) || errors.As(err, &workspaceCoded) {
			return types.CheckPlanTaskResult{}, err
		}
		return types.CheckPlanTaskResult{}, s.ioError("check plan task", err)
	}
	s.report(nil)
	return result, nil
}

func (s *System) publishUpdated(projectID, wsDir string, doc document, correlationID string) {
	checked := 0
	for _, task := range doc.tasks {
		if task.Checked {
			checked++
		}
	}
	s.bus.Publish(bus.Event{
		Kind:          types.EventPlanUpdated,
		Source:        systemName,
		CorrelationID: correlationID,
		Payload: types.PlanUpdatedEvent{
			ProjectID: projectID, WSDir: wsDir, TaskCount: len(doc.tasks), CheckedCount: checked,
		},
	})
}

func (s *System) onDiskChanged(_ context.Context, ev bus.Event) {
	changed, ok := ev.Payload.(workspacetypes.DiskChangedEvent)
	if !ok || !slices.Contains(changed.Files, workspacetypes.PlanFile) {
		return
	}
	done, err := s.begin(workspacetypes.EventWorkspaceDiskChanged)
	if err != nil {
		return
	}
	defer done()

	data, err := os.ReadFile(filepath.Join(changed.WSDir, workspacetypes.PlanFile))
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	s.report(err)
	if err != nil || !utf8.Valid(data) {
		return
	}
	s.publishUpdated(changed.Slug, changed.WSDir, parse(string(data)), ev.CorrelationID)
}

func payload[T any](cmd bus.Command) (T, error) {
	v, ok := cmd.Payload.(T)
	if !ok {
		return v, wserror.New(bus.ErrCodeInvalidCommand,
			fmt.Sprintf("%s: payload must be %T, got %T", cmd.Name, v, cmd.Payload), systemName)
	}
	return v, nil
}

func (s *System) handleRead(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.ReadPlanRequest](cmd)
	if err != nil {
		return nil, err
	}
	return s.ReadPlan(ctx, req)
}

func (s *System) handleCheck(ctx context.Context, cmd bus.Command) (any, error) {
	req, err := payload[types.CheckPlanTaskRequest](cmd)
	if err != nil {
		return nil, err
	}
	if req.CorrelationID == "" {
		req.CorrelationID = cmd.CorrelationID
	}
	return s.CheckPlanTask(ctx, req)
}

// Markdown parsing.

var (
	headingRE   = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*))?$`)
	closingRE   = regexp.MustCompile(`(?:^|[ \t]+)#+[ \t]*$`)
	listRE      = regexp.MustCompile(`^[ \t]*(?:[-*+]|[0-9]{1,9}[.)])(?:[ \t]+|$)`)
	taskRE      = regexp.MustCompile(`^[ \t]*(?:[-*+]|[0-9]{1,9}[.)])[ \t]+\[([ xX])\][ \t]+(.*)$`)
	fenceRE     = regexp.MustCompile("^(`{3,}|~{3,})(.*)$")
	bracketRE   = regexp.MustCompile(`^\[([A-Za-z0-9][A-Za-z0-9._-]*)\](?:[ \t]+|$)`)
	commentIDRE = regexp.MustCompile(`<!--[ \t]*id:[ \t]*([^ \t>]+?)[ \t]*-->`)
	commentRE   = regexp.MustCompile(`<!--.*?-->`)
	linkRE      = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
)

type document struct {
	lines    []string // split on "\n"; line endings and any BOM are preserved
	headings []types.PlanHeading
	tasks    []types.PlanTask
	aliases  []string // per task: its comment ID, if any
}

func parse(markdown string) document {
	doc := document{
		lines:    strings.Split(markdown, "\n"),
		headings: []types.PlanHeading{},
		tasks:    []types.PlanTask{},
	}
	used := make(map[string]int)
	var fence string // the open fence, empty outside code blocks
	inList := false
	section := ""

	for i, raw := range doc.lines {
		line := strings.TrimSuffix(raw, "\r")
		if i == 0 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		trimmed := strings.TrimLeft(line, " \t")
		if fence != "" {
			rest := strings.TrimRight(trimmed, " \t")
			if strings.HasPrefix(rest, fence) && strings.Trim(rest, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if trimmed == "" {
			continue
		}
		indent := len(line) - len(trimmed)
		deep := indent >= 4 || strings.HasPrefix(line, "\t")
		if deep && !inList {
			continue // indented code block
		}
		isList := listRE.MatchString(line)
		switch {
		case isList:
			inList = true
		case indent == 0:
			inList = false
		}

		body := trimmed
		if isList {
			body = line[len(listRE.FindString(line)):]
		}
		if m := fenceRE.FindStringSubmatch(body); m != nil && (m[1][0] != '`' || !strings.Contains(m[2], "`")) {
			fence = m[1]
			continue
		}

		if m := headingRE.FindStringSubmatch(line); m != nil {
			title := closingRE.ReplaceAllString(strings.TrimSpace(m[2]), "")
			title = strings.TrimSpace(commentRE.ReplaceAllString(title, ""))
			section = unique(slugify(title), used)
			doc.headings = append(doc.headings, types.PlanHeading{
				Level: len(m[1]), Title: title, Slug: section, Line: i + 1,
			})
			continue
		}
		if m := taskRE.FindStringSubmatch(line); m != nil {
			task, alias := parseTask(m[2])
			if task.Text == "" && task.ExplicitID == "" {
				continue
			}
			task.Checked = m[1] != " "
			task.SectionSlug = section
			task.Line = i + 1
			doc.tasks = append(doc.tasks, task)
			doc.aliases = append(doc.aliases, alias)
		}
	}
	return doc
}

// parseTask splits the text after a checkbox into anchor, text and note.
func parseTask(body string) (types.PlanTask, string) {
	var task types.PlanTask
	var alias string
	if m := commentIDRE.FindStringSubmatch(body); m != nil {
		alias = m[1]
	}
	if text, note, ok := strings.Cut(body, noteMarker); ok {
		body = text
		note = strings.TrimSpace(commentRE.ReplaceAllString(note, ""))
		task.Note = strings.TrimSpace(strings.TrimPrefix(note, "—"))
	}
	body = strings.TrimSpace(body)
	if m := bracketRE.FindStringSubmatch(body); m != nil {
		task.ExplicitID = m[1]
		body = body[len(m[0]):]
	}
	if task.ExplicitID == "" {
		task.ExplicitID = alias
	}
	task.Text = strings.TrimSpace(commentRE.ReplaceAllString(body, ""))
	task.Slug = slugify(task.Text)
	task.ID = task.ExplicitID
	if task.ID == "" {
		task.ID = task.Slug
	}
	return task, alias
}

// slugify normalises text the way GitHub derives heading anchors.
func slugify(text string) string {
	text = linkRE.ReplaceAllString(text, "$1")
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r), unicode.IsMark(r), r == '_', r == '-':
			return unicode.ToLower(r)
		case r == ' ', r == '\t':
			return '-'
		}
		return -1
	}, strings.TrimSpace(text))
}

// unique suffixes -1, -2, ... onto a repeated heading slug.
func unique(slug string, used map[string]int) string {
	candidate := slug
	for {
		if _, taken := used[candidate]; !taken {
			used[candidate] = 0
			return candidate
		}
		used[slug]++
		candidate = slug + "-" + strconv.Itoa(used[slug])
	}
}

// find returns the single task anchored by id. Primary IDs win; otherwise a
// task's comment ID or text slug is accepted.
func (d document) find(id string) (int, error) {
	id = strings.TrimSpace(id)
	if len(id) > 2 && id[0] == '[' && id[len(id)-1] == ']' {
		id = id[1 : len(id)-1]
	}
	var primary, secondary []int
	for i, task := range d.tasks {
		if id == "" {
			break
		}
		switch {
		case strings.EqualFold(task.ID, id):
			primary = append(primary, i)
		case strings.EqualFold(task.Slug, id), strings.EqualFold(d.aliases[i], id):
			secondary = append(secondary, i)
		}
	}
	matches := primary
	if len(matches) == 0 {
		matches = secondary
	}
	switch len(matches) {
	case 0:
		return 0, wserror.New(types.PlanErrAnchorNotFound, "no task "+strconv.Quote(id), systemName)
	case 1:
		return matches[0], nil
	}
	lines := make([]string, len(matches))
	for i, m := range matches {
		lines[i] = strconv.Itoa(d.tasks[m].Line)
	}
	return 0, wserror.New(types.PlanErrAnchorAmbiguous,
		fmt.Sprintf("task %q matches lines %s", id, strings.Join(lines, ", ")), systemName)
}

// cleanNote makes a note a single line that cannot introduce an HTML comment.
func cleanNote(note string) string {
	for strings.Contains(note, "<!--") || strings.Contains(note, "-->") {
		note = strings.ReplaceAll(strings.ReplaceAll(note, "<!--", ""), "-->", "")
	}
	note = strings.Join(strings.Fields(note), " ")
	return strings.TrimSpace(strings.TrimPrefix(note, "—"))
}

// rewrite sets the checkbox of a task line and, when note differs, its note.
func rewrite(line string, task types.PlanTask, checked bool, note string) string {
	line, cr := strings.CutSuffix(line, "\r")
	if task.Checked != checked {
		mark := " "
		if checked {
			mark = "x"
		}
		// The first "[" after the list marker is the checkbox.
		i := strings.IndexByte(line, '[')
		line = line[:i+1] + mark + line[i+2:]
	}
	if note != "" && note != task.Note {
		head, old, _ := strings.Cut(line, noteMarker)
		line = strings.TrimRight(head, " \t")
		// An ID comment written after the old note must survive it.
		if id := commentIDRE.FindString(old); id != "" {
			line += " " + id
		}
		line += " " + noteMarker + " — " + note
	}
	if cr {
		line += "\r"
	}
	return line
}
