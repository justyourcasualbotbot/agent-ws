package plan

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/bus"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/fsutil"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/system"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/plan/types"
	workspacetypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

const sample = `# Plan

Intro.

## Phase 1

- [ ] [T1.1] Build the bus
- [ ] Write docs <!-- id: t1-2 -->
* [x] Ship it!
  - [ ] Nested — with dash

` + "```md" + `
# not a heading
- [ ] not a task
` + "```" + `

    - [ ] indented code

~~~
## also not
~~~

### Detail

1. [X] Ordered

## Phase 1

- [ ] Same
- [ ] Same
`

func newBus(t *testing.T) (*bus.Bus, chan bus.Event) {
	t.Helper()
	b := bus.New()
	events := make(chan bus.Event, 256)
	b.Subscribe("test", []string{bus.Wildcard}, 256, func(_ context.Context, ev bus.Event) { events <- ev })
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := b.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	return b, events
}

func started(t *testing.T) (*System, *bus.Bus, chan bus.Event) {
	t.Helper()
	b, events := newBus(t)
	s := New(b)
	if err := s.Initialize(context.Background(), "", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s, b, events
}

func write(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "plan.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "plan.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func wantCode[C ~string](t *testing.T, err error, code C) {
	t.Helper()
	var e *wserror.Error[C]
	if !errors.As(err, &e) || e.Code != code {
		t.Fatalf("err = %v, want code %s", err, code)
	}
}

func waitFor(t *testing.T, events chan bus.Event, kind string) bus.Event {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case ev := <-events:
			if ev.Kind == kind {
				return ev
			}
		case <-deadline:
			t.Fatalf("no %s event", kind)
		}
	}
}

func check(t *testing.T, s *System, req types.CheckPlanTaskRequest) types.CheckPlanTaskResult {
	t.Helper()
	res, err := s.CheckPlanTask(context.Background(), req)
	if err != nil {
		t.Fatalf("CheckPlanTask(%+v): %v", req, err)
	}
	return res
}

func TestReadPlan(t *testing.T) {
	s, _, _ := started(t)
	dir := t.TempDir()
	write(t, dir, sample)

	full, err := s.ReadPlan(context.Background(), types.ReadPlanRequest{WSDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	var slugs, ids []string
	for _, h := range full.Headings {
		slugs = append(slugs, h.Slug)
	}
	for _, task := range full.Tasks {
		ids = append(ids, task.ID)
	}
	if got := strings.Join(slugs, " "); got != "plan phase-1 detail phase-1-1" {
		t.Errorf("slugs = %q", got)
	}
	if got := strings.Join(ids, " "); got != "T1.1 t1-2 ship-it nested--with-dash ordered same same" {
		t.Errorf("ids = %q", got)
	}
	if full.Markdown != sample || !full.Tasks[2].Checked || full.Tasks[0].Text != "Build the bus" {
		t.Errorf("full read = %+v", full.Tasks)
	}

	for _, section := range []string{"phase-1", "PHASE 1"} {
		res, err := s.ReadPlan(context.Background(), types.ReadPlanRequest{WSDir: dir, Section: section})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(res.Markdown, "## Phase 1\n") || !strings.Contains(res.Markdown, "### Detail") ||
			strings.Contains(res.Markdown, "Same") || len(res.Tasks) != 5 || len(res.Headings) != 2 || res.Section != "phase-1" {
			t.Errorf("section %q = %+v", section, res)
		}
	}
	res, err := s.ReadPlan(context.Background(), types.ReadPlanRequest{WSDir: dir, Section: "phase-1-1"})
	if err != nil || res.Markdown != "## Phase 1\n\n- [ ] Same\n- [ ] Same\n" {
		t.Errorf("last section = %q, %v", res.Markdown, err)
	}

	_, err = s.ReadPlan(context.Background(), types.ReadPlanRequest{WSDir: dir, Section: "nope"})
	wantCode(t, err, types.PlanErrAnchorNotFound)
}

func TestCheckAnchors(t *testing.T) {
	s, _, events := started(t)
	dir := t.TempDir()
	write(t, dir, sample)
	// Lines added above a task do not move its anchor.
	write(t, dir, "new line\n\n- [ ] unrelated\n\n"+read(t, dir))

	for _, id := range []string{"t1.1", "T1-2", "nested--with-dash"} {
		res := check(t, s, types.CheckPlanTaskRequest{
			WSDir: dir, Slug: "proj", AgentID: "a", ID: id, Checked: true, CorrelationID: "c1",
		})
		if !res.Changed || !res.Task.Checked {
			t.Fatalf("%s = %+v", id, res.Task)
		}
		ev := waitFor(t, events, types.EventPlanTaskChecked)
		got, ok := ev.Payload.(types.PlanTaskCheckedEvent)
		if !ok || got.TaskID != res.Task.ID || got.ProjectID != "proj" || got.AgentID != "a" || ev.CorrelationID != "c1" {
			t.Fatalf("event = %+v", ev)
		}
		waitFor(t, events, types.EventPlanUpdated)
	}
	for _, line := range []string{"- [x] [T1.1] Build the bus", "- [x] Write docs <!-- id: t1-2 -->", "  - [x] Nested — with dash", "- [ ] unrelated"} {
		if !strings.Contains(read(t, dir), line+"\n") {
			t.Errorf("missing %q", line)
		}
	}

	before := read(t, dir)
	if res := check(t, s, types.CheckPlanTaskRequest{WSDir: dir, ID: "T1.1", Checked: true}); res.Changed || read(t, dir) != before {
		t.Error("re-check changed the plan")
	}
	res := check(t, s, types.CheckPlanTaskRequest{WSDir: dir, ID: "[T1.1]"})
	if !res.Changed || res.Task.Checked || !strings.Contains(read(t, dir), "- [ ] [T1.1] Build the bus\n") {
		t.Errorf("uncheck = %+v", res.Task)
	}

	_, err := s.CheckPlanTask(context.Background(), types.CheckPlanTaskRequest{WSDir: dir, ID: "same"})
	wantCode(t, err, types.PlanErrAnchorAmbiguous)
	for _, id := range []string{"not-a-task", "indented-code", ""} {
		_, err = s.CheckPlanTask(context.Background(), types.CheckPlanTaskRequest{WSDir: dir, ID: id})
		wantCode(t, err, types.PlanErrAnchorNotFound)
	}
}

func TestNotes(t *testing.T) {
	s, _, _ := started(t)
	dir := t.TempDir()
	write(t, dir, "\ufeff- [ ] Fix — the bug\r\n- [ ] Other <!-- id: o -->\r\n")

	res := check(t, s, types.CheckPlanTaskRequest{WSDir: dir, ID: "fix--the-bug", Checked: true, Note: "done in\n<!-- id: o --> abc"})
	if res.Task.ID != "fix--the-bug" || res.Task.Note != "done in id: o abc" || res.Task.Text != "Fix — the bug" {
		t.Fatalf("task = %+v", res.Task)
	}
	res = check(t, s, types.CheckPlanTaskRequest{WSDir: dir, ID: "fix--the-bug", Checked: true, Note: "v2"})
	want := "\ufeff- [x] Fix — the bug <!-- note --> — v2\r\n- [ ] Other <!-- id: o -->\r\n"
	if !res.Changed || read(t, dir) != want {
		t.Fatalf("plan = %q", read(t, dir))
	}
	if res = check(t, s, types.CheckPlanTaskRequest{WSDir: dir, ID: "fix--the-bug", Checked: true, Note: "v2"}); res.Changed {
		t.Error("same note reported a change")
	}

	// An ID comment typed after a note survives its replacement.
	write(t, dir, "- [ ] T <!-- note --> — old <!-- id: k -->\n")
	res = check(t, s, types.CheckPlanTaskRequest{WSDir: dir, ID: "k", Note: "new"})
	if res.Task.ID != "k" || res.Task.Note != "new" {
		t.Errorf("task = %+v, plan %q", res.Task, read(t, dir))
	}
}

func TestMissingPlan(t *testing.T) {
	s, _, _ := started(t)
	dir := filepath.Join(t.TempDir(), "absent")
	_, err := s.ReadPlan(context.Background(), types.ReadPlanRequest{WSDir: dir})
	wantCode(t, err, types.PlanErrNotFound)
	_, err = s.CheckPlanTask(context.Background(), types.CheckPlanTaskRequest{WSDir: dir, ID: "x"})
	wantCode(t, err, types.PlanErrNotFound)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("missing workspace directory was created: %v", err)
	}
}

func TestConcurrentCheck(t *testing.T) {
	s, _, _ := started(t)
	dir := t.TempDir()
	var plan strings.Builder
	for i := range 20 {
		plan.WriteString("- [ ] [T" + strconv.Itoa(i) + "] task\n")
	}
	write(t, dir, plan.String())

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if _, err := s.CheckPlanTask(context.Background(), types.CheckPlanTaskRequest{
				WSDir: dir, ID: "T" + strconv.Itoa(i), Checked: true,
			}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := strings.Count(read(t, dir), "- [x]"); n != 20 {
		t.Errorf("checked %d of 20", n)
	}
}

func TestCommandsAndResolve(t *testing.T) {
	_, b, events := started(t)
	dir := t.TempDir()
	write(t, dir, "- [ ] one\n")
	// A stand-in for the workspace system.
	if err := b.RegisterCommand(workspacetypes.CmdResolveWorkspace, func(context.Context, bus.Command) (any, error) {
		return workspacetypes.ResolveResult{
			Project:  workspacetypes.ProjectRecord{Slug: "p", WSDir: dir},
			Identity: workspacetypes.IdentityResult{AgentID: "resolved"},
		}, nil
	}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := b.Dispatch(ctx, bus.Command{
		Name: types.CmdCheckPlanTask, CorrelationID: "cmd", Payload: types.CheckPlanTaskRequest{ID: "one", Checked: true},
	}); err != nil {
		t.Fatal(err)
	}
	ev := waitFor(t, events, types.EventPlanTaskChecked)
	if got := ev.Payload.(types.PlanTaskCheckedEvent); got.ProjectID != "p" || got.AgentID != "resolved" || ev.CorrelationID != "cmd" {
		t.Errorf("event = %+v", ev)
	}
	out, err := b.Dispatch(ctx, bus.Command{Name: types.CmdReadPlan, Payload: types.ReadPlanRequest{}})
	if err != nil || out.(types.ReadPlanResult).Markdown != "- [x] one\n" {
		t.Errorf("read = %v, %v", out, err)
	}
	for _, name := range []string{types.CmdReadPlan, types.CmdCheckPlanTask} {
		_, err = b.Dispatch(ctx, bus.Command{Name: name, Payload: 1})
		wantCode(t, err, bus.ErrCodeInvalidCommand)
	}
}

func TestDiskChanged(t *testing.T) {
	s, b, events := started(t)
	dir := t.TempDir()
	write(t, dir, "- [x] a\n- [ ] b\n")
	publish := func(files ...string) {
		b.Publish(bus.Event{
			Kind:    workspacetypes.EventWorkspaceDiskChanged,
			Payload: workspacetypes.DiskChangedEvent{Slug: "p", WSDir: dir, Files: files},
		})
	}
	publish("events.jsonl")
	publish("events.jsonl", "plan.md")
	ev := waitFor(t, events, types.EventPlanUpdated)
	want := types.PlanUpdatedEvent{ProjectID: "p", WSDir: dir, TaskCount: 2, CheckedCount: 1}
	if ev.Payload != want {
		t.Errorf("payload = %+v", ev.Payload)
	}

	// An unreadable plan degrades health until the next successful read.
	if err := os.Remove(filepath.Join(dir, "plan.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "plan.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	publish("plan.md")
	waitFor(t, events, types.EventPlanHealthChanged)
	if s.Health().State != system.HealthDegraded {
		t.Errorf("health = %+v", s.Health())
	}
}

func TestLifecycleAndConfig(t *testing.T) {
	ctx := context.Background()
	b, events := newBus(t)
	s := New(b)
	if s.Name() != "plan" || s.Version() != "0.1.0" {
		t.Error("identity")
	}
	wantCode(t, s.Start(ctx), system.SystemErrInvalidState)
	wantCode(t, s.Stop(ctx), system.SystemErrInvalidState)
	_, err := s.ReadPlan(ctx, types.ReadPlanRequest{})
	wantCode(t, err, system.SystemErrInvalidState)

	cfg := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(cfg, []byte(`{"lock_timeout_ms":100}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, overrides := range []string{`{"nope":1}`, `{"lock_timeout_ms":0}`, `{} {}`} {
		wantCode(t, s.Initialize(ctx, cfg, []byte(overrides)), system.SystemErrInitFailed)
		waitFor(t, events, workspacetypes.EventConfigRejected)
	}
	if err := s.Initialize(ctx, cfg, []byte(`{"lock_timeout_ms":2000}`)); err != nil {
		t.Fatal(err)
	}
	if s.cfg.LockTimeoutMS != 2000 {
		t.Errorf("cfg = %+v", s.cfg)
	}
	wantCode(t, s.Initialize(ctx, "", nil), system.SystemErrInvalidState)
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}

	// Stop is bounded while an operation waits for the lock.
	dir := t.TempDir()
	write(t, dir, "- [ ] a\n")
	result := make(chan error, 1)
	err = fsutil.WithFileLock(ctx, filepath.Join(dir, lockFile), func() error {
		go func() {
			_, err := s.CheckPlanTask(ctx, types.CheckPlanTaskRequest{WSDir: dir, ID: "a", Checked: true})
			result <- err
		}()
		time.Sleep(100 * time.Millisecond)
		short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
		defer cancel()
		wantCode(t, s.Stop(short), system.SystemErrStopFailed)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if s.Health().State != system.HealthStopped {
		t.Errorf("health = %+v", s.Health())
	}
}
