package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/bus"
	plantypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/plan/types"
	workspacetypes "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func wantCode(t *testing.T, err error, code ErrorCode) {
	t.Helper()
	var coded *wserror.Error[ErrorCode]
	if !errors.As(err, &coded) || coded.Code != code {
		t.Errorf("error = %v, want code %s", err, code)
	}
}

func startService(t *testing.T, ctx context.Context, opts ...Option) (*Service, string) {
	t.Helper()
	registry := filepath.Join(t.TempDir(), "registry.json")
	s := New(append([]Option{WithRegistryPath(registry)}, opts...)...)
	if err := s.Initialize(ctx, "", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	return s, registry
}

func TestLifecycleAndOperations(t *testing.T) {
	for name, watch := range map[string]bool{"one-shot": false, "watching": true} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("WS_DIR", "")
			ctx := testContext(t)
			root := t.TempDir()
			s, registry := startService(t, ctx, WithWatchEnabled(watch))

			init, err := s.InitWorkspace(ctx, InitRequest{Path: root, Slug: "Demo App"})
			if err != nil {
				t.Fatal(err)
			}
			if init.Project.Slug != "demo-app" {
				t.Errorf("slug = %q", init.Project.Slug)
			}
			if _, err := os.Stat(registry); err != nil {
				t.Errorf("registry not written at the configured path: %v", err)
			}
			wsDir := init.Project.WSDir
			if err := os.WriteFile(filepath.Join(wsDir, workspacetypes.PlanFile), []byte("# Plan\n\n- [ ] [T1] first\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			res, err := s.ResolveWorkspace(ctx, ResolveRequest{Path: root, Identity: IdentityInput{ExplicitFlag: "a1"}})
			if err != nil || res.Identity.AgentID != "a1" {
				t.Fatalf("resolve = %+v, %v", res, err)
			}
			if projects, err := s.ListProjects(ctx); err != nil || len(projects) != 1 {
				t.Fatalf("projects = %v, %v", projects, err)
			}
			if _, err := s.PostStatus(ctx, PostStatusRequest{WSDir: wsDir, AgentID: "a1", Message: "hi"}); err != nil {
				t.Fatal(err)
			}
			if plan, err := s.ReadPlan(ctx, ReadPlanRequest{WSDir: wsDir}); err != nil || len(plan.Tasks) != 1 {
				t.Fatalf("plan = %+v, %v", plan, err)
			}
			checked, err := s.CheckPlanTask(ctx, CheckPlanTaskRequest{WSDir: wsDir, ID: "T1", Checked: true})
			if err != nil || !checked.Changed || !checked.Task.Checked {
				t.Fatalf("check = %+v, %v", checked, err)
			}
			events, err := s.ReadEvents(ctx, ReadEventsRequest{WSDir: wsDir})
			if err != nil || len(events.Records) != 1 || events.LatestSeq != 1 {
				t.Fatalf("events = %+v, %v", events, err)
			}

			status := s.Status()
			if !status.Ready || len(status.Systems) != 3 {
				t.Errorf("status = %+v", status)
			}

			if err := s.Stop(ctx); err != nil {
				t.Fatal(err)
			}
			status = s.Status()
			if status.Ready {
				t.Error("ready after Stop")
			}
			// Stop drains the bus, so every Stopped event has been observed.
			for system, health := range status.Systems {
				if health.State != HealthStopped {
					t.Errorf("%s = %+v after Stop", system, health)
				}
			}
			wantCode(t, s.Stop(ctx), AppErrNotRunning)
			wantCode(t, s.Start(ctx), AppErrNotRunning)
			_, err = s.ListProjects(ctx)
			wantCode(t, err, AppErrNotRunning)
		})
	}
}

func TestStatusFollowsBusEvents(t *testing.T) {
	ctx := testContext(t)
	s, _ := startService(t, ctx)
	t.Cleanup(func() {
		if err := s.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})

	// The plan system itself stays Healthy: only the event can change Status.
	s.bus.Publish(bus.Event{
		Kind: plantypes.EventPlanHealthChanged,
		Payload: workspacetypes.HealthChangedEvent{
			System: "plan", State: string(HealthFailed), Detail: "injected",
		},
	})
	for s.Status().Systems["plan"].State != HealthFailed {
		if ctx.Err() != nil {
			t.Fatalf("status = %+v", s.Status())
		}
		time.Sleep(time.Millisecond)
	}
	if s.Status().Ready {
		t.Error("ready with a failed system")
	}
}

func TestMisorderedLifecycle(t *testing.T) {
	ctx := testContext(t)
	s := New()
	if status := s.Status(); status.Ready || len(status.Systems) != 0 || status.Version == "" {
		t.Errorf("status = %+v", status)
	}
	wantCode(t, s.Start(ctx), AppErrSystemInitFailed)
	wantCode(t, s.Stop(ctx), AppErrNotRunning)

	s, _ = startService(t, ctx)
	wantCode(t, s.Initialize(ctx, "", nil), AppErrAlreadyRunning)
	wantCode(t, s.Start(ctx), AppErrAlreadyRunning)
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestConfig(t *testing.T) {
	ctx := testContext(t)
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte(`{"nope":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	wantCode(t, New().Initialize(ctx, filepath.Join(dir, "missing.json"), nil), AppErrConfigNotFound)
	wantCode(t, New().Initialize(ctx, bad, nil), AppErrConfigInvalid)
	wantCode(t, New().Initialize(ctx, "", []byte(`{"registry_path":"/x"}`)), AppErrConfigInvalid)
	wantCode(t, New().Initialize(ctx, "", []byte(`{"git_timeout_ms":-1}`)), AppErrConfigInvalid)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	wantCode(t, New().Initialize(cancelled, "", nil), AppErrSystemInitFailed)

	s := New(WithRegistryPath(filepath.Join(dir, "registry.json")))
	if err := s.Initialize(ctx, "", []byte(`{"ws_dir":".custom","lock_timeout_ms":100,"watch_enabled":true}`)); err != nil {
		t.Fatal(err)
	}
	wantCode(t, s.Initialize(ctx, "", nil), AppErrAlreadyRunning)
}

func TestOneShotIsFast(t *testing.T) {
	ctx := testContext(t)
	start := time.Now()
	s, _ := startService(t, ctx)
	if _, err := s.ListProjects(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	// Generous bound for a loaded race-instrumented run; the CLI target is 50 ms.
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("one-shot lifecycle took %v", elapsed)
	}
}

func TestRequestedSlug(t *testing.T) {
	t.Setenv("WS_DIR", "")
	ctx := testContext(t)
	s, _ := startService(t, ctx)
	t.Cleanup(func() {
		if err := s.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})
	first, second := t.TempDir(), t.TempDir()
	for _, step := range []struct{ path, slug, want string }{
		{first, "shared", "shared"},
		{second, "Shared!", "shared-2"},
		{second, "shared", "shared-2"}, // repeating the request is stable
		{second, "", "shared-2"},       // no request keeps the slug
		{second, "renamed", "renamed"},
	} {
		got, err := s.InitWorkspace(ctx, InitRequest{Path: step.path, Slug: step.slug})
		if err != nil || got.Project.Slug != step.want {
			t.Errorf("init %q = %q, %v, want %q", step.slug, got.Project.Slug, err, step.want)
		}
	}
}
