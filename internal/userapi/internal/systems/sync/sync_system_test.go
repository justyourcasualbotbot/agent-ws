package sync

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/bus"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/fsutil"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/system"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/sync/types"
	workspacetypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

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

func post(t *testing.T, s *System, dir, agent, message string) types.Record {
	t.Helper()
	res, err := s.PostStatus(context.Background(), types.PostStatusRequest{WSDir: dir, AgentID: agent, Message: message})
	if err != nil {
		t.Fatal(err)
	}
	return res.Record
}

func readEvents(t *testing.T, s *System, req types.ReadEventsRequest) types.ReadEventsResult {
	t.Helper()
	res, err := s.ReadEvents(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func seqs(records []types.Record) []uint64 {
	out := []uint64{}
	for _, r := range records {
		out = append(out, r.Seq)
	}
	return out
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPostStatus(t *testing.T) {
	s, _, events := started(t)
	dir := t.TempDir()
	res, err := s.PostStatus(context.Background(), types.PostStatusRequest{
		WSDir: dir, Slug: "p", AgentID: "a", ParentAgent: "root", TaskID: "T1",
		Message: "line one\nline two", State: "working", CorrelationID: "c",
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "\n") != 1 {
		t.Fatalf("not one line: %q", data)
	}
	var line map[string]any
	if err := json.Unmarshal(data, &line); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"seq", "ts", "project_id", "agent_id", "parent_agent", "task_id", "target_agent", "kind", "payload"} {
		if _, ok := line[key]; !ok {
			t.Errorf("missing %s in %s", key, data)
		}
	}
	ts, err := time.Parse(time.RFC3339, line["ts"].(string))
	if err != nil || !strings.HasSuffix(line["ts"].(string), "Z") || time.Since(ts) > time.Minute {
		t.Errorf("ts = %v (%v)", line["ts"], err)
	}
	if line["project_id"] != "p" || line["target_agent"] != "*" || line["kind"] != "status.updated" || res.Record.Seq != 1 {
		t.Errorf("record = %s", data)
	}
	ev := waitFor(t, events, types.EventStatusUpdated)
	if got := ev.Payload.(types.Record); got.Seq != 1 || ev.CorrelationID != "c" {
		t.Errorf("event = %+v", ev)
	}
	if rec := post(t, s, dir, "a", "m"); string(rec.Payload) != `{"message":"m","state":"info"}` {
		t.Errorf("payload = %s", rec.Payload)
	}
}

func TestInvalidEnvelope(t *testing.T) {
	s, _, _ := started(t)
	dir := t.TempDir()
	ctx := context.Background()
	for _, req := range []types.PostStatusRequest{
		{WSDir: dir, AgentID: "a", Message: "  "},
		{WSDir: dir, Message: "no agent"},
	} {
		_, err := s.PostStatus(ctx, req)
		wantCode(t, err, types.SyncErrInvalidEnvelope)
	}
	for _, req := range []types.AppendRecordRequest{
		{WSDir: dir, AgentID: "a"},
		{WSDir: dir, Kind: "k"},
		{WSDir: dir, AgentID: "a", Kind: "k", Payload: json.RawMessage("{")},
		{WSDir: dir, AgentID: "a", Kind: "k", Stream: "../x"},
	} {
		_, err := s.AppendRecord(ctx, req)
		wantCode(t, err, types.SyncErrInvalidEnvelope)
	}
	_, err := s.ReadEvents(ctx, types.ReadEventsRequest{WSDir: dir, Stream: "x"})
	wantCode(t, err, types.SyncErrInvalidEnvelope)
	if _, err := os.Stat(filepath.Join(dir, "events.jsonl")); !os.IsNotExist(err) {
		t.Error("rejected record was written")
	}

	missing := filepath.Join(dir, "absent")
	_, err = s.PostStatus(ctx, types.PostStatusRequest{WSDir: missing, AgentID: "a", Message: "m"})
	wantCode(t, err, workspacetypes.WorkspaceErrNotInitialized)
}

func TestReadEvents(t *testing.T) {
	s, _, _ := started(t)
	dir := t.TempDir()
	if got := readEvents(t, s, types.ReadEventsRequest{WSDir: dir}); got.Records == nil || len(got.Records) != 0 {
		t.Errorf("empty = %+v", got)
	}
	post(t, s, dir, "a", "1")
	post(t, s, dir, "b", "2")
	path := filepath.Join(dir, "events.jsonl")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Garbage, an incomplete envelope, a blank line and a truncated write.
	writeFile(t, path, string(data)+"not json\n{\"seq\":99}\n\n{\"seq\":3,\"ts\":\"20")
	if rec := post(t, s, dir, "a", strings.Repeat("x", 100_000)); rec.Seq != 3 {
		t.Fatalf("seq = %d", rec.Seq)
	}

	for _, tc := range []struct {
		req  types.ReadEventsRequest
		want []uint64
	}{
		{types.ReadEventsRequest{}, []uint64{1, 2, 3}},
		{types.ReadEventsRequest{SinceSeq: 1}, []uint64{2, 3}},
		{types.ReadEventsRequest{AgentID: "a"}, []uint64{1, 3}},
		{types.ReadEventsRequest{AgentID: "a", SinceSeq: 1}, []uint64{3}},
		{types.ReadEventsRequest{Limit: 2}, []uint64{1, 2}},
		{types.ReadEventsRequest{SinceSeq: 3}, []uint64{}},
	} {
		tc.req.WSDir = dir
		got := readEvents(t, s, tc.req)
		if !slices.Equal(seqs(got.Records), tc.want) || got.LatestSeq != 3 || got.SkippedCorrupt != 3 {
			t.Errorf("%+v = %v latest %d skipped %d", tc.req, seqs(got.Records), got.LatestSeq, got.SkippedCorrupt)
		}
	}

	// Streams number independently.
	res, err := s.AppendRecord(context.Background(), types.AppendRecordRequest{
		WSDir: dir, Stream: "feedback", AgentID: "a", Kind: "feedback.added",
	})
	if err != nil || res.Record.Seq != 1 {
		t.Fatalf("feedback = %+v, %v", res, err)
	}
	if got := readEvents(t, s, types.ReadEventsRequest{WSDir: dir, Stream: "feedback"}); len(got.Records) != 1 {
		t.Errorf("feedback read = %+v", got)
	}
}

func TestConcurrentAppend(t *testing.T) {
	s1, _, _ := started(t)
	s2, _, _ := started(t) // a second process, in effect
	dir := t.TempDir()
	var wg sync.WaitGroup
	for i := range 40 {
		s := []*System{s1, s2}[i%2]
		wg.Go(func() {
			if _, err := s.PostStatus(context.Background(), types.PostStatusRequest{WSDir: dir, AgentID: "a", Message: "m"}); err != nil {
				t.Error(err)
			}
			if _, err := s.AdvanceCursor(context.Background(), types.AdvanceCursorRequest{
				WSDir: dir, AgentID: "agent-" + string(rune('a'+i%26)), EventSeq: new(uint64(i + 1)),
			}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	got := readEvents(t, s1, types.ReadEventsRequest{WSDir: dir})
	if len(got.Records) != 40 || got.SkippedCorrupt != 0 {
		t.Fatalf("records %d skipped %d", len(got.Records), got.SkippedCorrupt)
	}
	for i, r := range got.Records {
		if r.Seq != uint64(i+1) {
			t.Fatalf("seq[%d] = %d", i, r.Seq)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "cursors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file types.CursorsFile
	if err := json.Unmarshal(data, &file); err != nil || len(file) != 26 {
		t.Errorf("cursors = %d, %v", len(file), err)
	}
}

func TestCursors(t *testing.T) {
	s, _, events := started(t)
	dir := t.TempDir()
	ctx := context.Background()
	path := filepath.Join(dir, "cursors.json")
	writeFile(t, path, `{"*":{"event_seq":7,"feedback_seq":1,"future":true},"agent-B":{"event_seq":2}}`)

	advance := func(event, feedback *uint64) types.AgentCursor {
		t.Helper()
		c, err := s.AdvanceCursor(ctx, types.AdvanceCursorRequest{WSDir: dir, AgentID: "agent-A", EventSeq: event, FeedbackSeq: feedback})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	if c := advance(new(uint64(5)), nil); c.EventSeq != 5 || c.FeedbackSeq != 0 || c.UpdatedAt.IsZero() {
		t.Errorf("cursor = %+v", c)
	}
	if c := advance(new(uint64(3)), new(uint64(4))); c.EventSeq != 5 || c.FeedbackSeq != 4 {
		t.Errorf("cursor = %+v", c)
	}
	c, err := s.ReadCursor(ctx, types.ReadCursorRequest{WSDir: dir, AgentID: "agent-B"})
	if err != nil || c.EventSeq != 2 || c.FeedbackSeq != 0 {
		t.Errorf("agent-B = %+v, %v", c, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]map[string]any
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file["*"]["event_seq"] != 7.0 || file["*"]["future"] != true || len(file["agent-B"]) != 1 {
		t.Errorf("other entries changed: %s", data)
	}

	_, err = s.ReadCursor(ctx, types.ReadCursorRequest{WSDir: dir})
	wantCode(t, err, types.SyncErrInvalidEnvelope)

	for _, corrupt := range []string{"{nope", "[]", `{"agent-A":"x"}`, ""} {
		writeFile(t, path, corrupt)
		_, err = s.AdvanceCursor(ctx, types.AdvanceCursorRequest{WSDir: dir, AgentID: "agent-A", EventSeq: new(uint64(9))})
		wantCode(t, err, types.SyncErrCursorFailed)
		if got, _ := os.ReadFile(path); string(got) != corrupt {
			t.Errorf("corrupt file overwritten: %q", got)
		}
	}
	waitFor(t, events, types.EventSyncHealthChanged)
	if s.Health().State != system.HealthDegraded {
		t.Errorf("health = %+v", s.Health())
	}
	writeFile(t, path, "{}\n")
	advance(new(uint64(1)), nil)
	if s.Health().State != system.HealthHealthy {
		t.Errorf("health = %+v", s.Health())
	}
}

func TestCommandsAndResolve(t *testing.T) {
	_, b, events := started(t)
	dir := t.TempDir()
	// A stand-in for the workspace system.
	if err := b.RegisterCommand(workspacetypes.CmdResolveWorkspace, func(context.Context, bus.Command) (any, error) {
		return workspacetypes.ResolveResult{
			Project:  workspacetypes.ProjectRecord{Slug: "p", WSDir: dir},
			Identity: workspacetypes.IdentityResult{AgentID: "resolved"},
		}, nil
	}); err != nil {
		t.Fatal(err)
	}
	dispatch := func(name string, payload any) any {
		t.Helper()
		out, err := b.Dispatch(context.Background(), bus.Command{Name: name, CorrelationID: "cmd", Payload: payload})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	rec := dispatch(types.CmdPostStatus, types.PostStatusRequest{Message: "m"}).(types.PostStatusResult).Record
	if rec.ProjectID != "p" || rec.AgentID != "resolved" {
		t.Errorf("record = %+v", rec)
	}
	if ev := waitFor(t, events, types.EventStatusUpdated); ev.CorrelationID != "cmd" {
		t.Errorf("event = %+v", ev)
	}
	dispatch(types.CmdAppendRecord, types.AppendRecordRequest{Kind: "k"})
	if got := dispatch(types.CmdReadEvents, types.ReadEventsRequest{}).(types.ReadEventsResult); len(got.Records) != 2 {
		t.Errorf("events = %+v", got)
	}
	dispatch(types.CmdAdvanceCursor, types.AdvanceCursorRequest{EventSeq: new(uint64(2))})
	if c := dispatch(types.CmdReadCursor, types.ReadCursorRequest{}).(types.AgentCursor); c.EventSeq != 2 {
		t.Errorf("cursor = %+v", c)
	}
	for _, name := range []string{types.CmdPostStatus, types.CmdAppendRecord, types.CmdReadEvents, types.CmdReadCursor, types.CmdAdvanceCursor} {
		_, err := b.Dispatch(context.Background(), bus.Command{Name: name, Payload: 1})
		wantCode(t, err, bus.ErrCodeInvalidCommand)
	}
}

func TestLifecycleAndConfig(t *testing.T) {
	ctx := context.Background()
	b, events := newBus(t)
	s := New(b)
	if s.Name() != "sync" || s.Version() != "0.1.0" {
		t.Error("identity")
	}
	wantCode(t, s.Start(ctx), system.SystemErrInvalidState)
	wantCode(t, s.Stop(ctx), system.SystemErrInvalidState)
	_, err := s.ReadEvents(ctx, types.ReadEventsRequest{})
	wantCode(t, err, system.SystemErrInvalidState)

	for _, overrides := range []string{`{"nope":1}`, `{"lock_timeout_ms":-1}`} {
		wantCode(t, s.Initialize(ctx, "", []byte(overrides)), system.SystemErrInitFailed)
		waitFor(t, events, workspacetypes.EventConfigRejected)
	}
	wantCode(t, s.Initialize(ctx, filepath.Join(t.TempDir(), "absent.json"), nil), system.SystemErrInitFailed)
	if err := s.Initialize(ctx, "", []byte(`{"lock_timeout_ms":2000}`)); err != nil {
		t.Fatal(err)
	}
	wantCode(t, s.Initialize(ctx, "", nil), system.SystemErrInvalidState)
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}

	// Stop is bounded while an operation waits for the lock.
	dir := t.TempDir()
	result := make(chan error, 1)
	err = fsutil.WithFileLock(ctx, filepath.Join(dir, streamLock), func() error {
		go func() {
			_, err := s.PostStatus(ctx, types.PostStatusRequest{WSDir: dir, AgentID: "a", Message: "m"})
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
