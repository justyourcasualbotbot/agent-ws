package workspace

import (
	"context"
	"errors"
	"os"
	"os/exec"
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
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

// isolate keeps the host's registry, identity and Git settings out of a test.
func isolate(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", filepath.Join(dir, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CEILING_DIRECTORIES", dir)
	for _, k := range []string{"WS_DIR", "WS_AGENT_ID", "T3CODE_THREAD_ID"} {
		t.Setenv(k, "")
	}
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	args = append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)
	if out, err := exec.CommandContext(ctx, "git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func mkdir(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func repo(t *testing.T, parts ...string) string {
	t.Helper()
	dir := mkdir(t, parts...)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
	return dir
}

func newBus(t *testing.T) (*bus.Bus, chan bus.Event) {
	t.Helper()
	b := bus.New()
	events := make(chan bus.Event, 64)
	b.Subscribe("test", []string{bus.Wildcard}, 64, func(_ context.Context, ev bus.Event) { events <- ev })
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
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var e *wserror.Error[system.SystemErrorCode]
		if err := s.Stop(ctx); err != nil && (!errors.As(err, &e) || e.Code != system.SystemErrInvalidState) {
			t.Error(err)
		}
	})
	return s, b, events
}

func initAt(t *testing.T, s *System, req types.InitRequest) types.InitResult {
	t.Helper()
	res, err := s.InitWorkspace(context.Background(), req)
	if err != nil {
		t.Fatalf("InitWorkspace(%+v): %v", req, err)
	}
	return res
}

func resolve(t *testing.T, s *System, req types.ResolveRequest) types.ResolveResult {
	t.Helper()
	res, err := s.ResolveWorkspace(context.Background(), req)
	if err != nil {
		t.Fatalf("ResolveWorkspace(%+v): %v", req, err)
	}
	return res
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

func wantCode[C ~string](t *testing.T, err error, code C) {
	t.Helper()
	var e *wserror.Error[C]
	if !errors.As(err, &e) || e.Code != code {
		t.Errorf("err = %v, want code %s", err, code)
	}
}

func TestRootResolution(t *testing.T) {
	base := isolate(t)
	s, _, _ := started(t)

	main := repo(t, base, "main-repo")
	sub := mkdir(t, main, "a", "b")
	linked := filepath.Join(base, "linked")
	git(t, main, "worktree", "add", "-q", "-b", "feature/x", linked)

	bare := mkdir(t, base, "proj.git")
	git(t, bare, "init", "-q", "--bare", "-b", "main")
	git(t, main, "push", "-q", bare, "main")
	bareTree := filepath.Join(base, "bare-tree")
	git(t, bare, "worktree", "add", "-q", bareTree, "main")

	// A bare repository cloned as <project>/.git must not resolve to <project>.
	dotParent := mkdir(t, base, "dotbare")
	git(t, base, "clone", "-q", "--bare", main, filepath.Join(dotParent, ".git"))
	dotTree := filepath.Join(base, "dot-tree")
	git(t, filepath.Join(dotParent, ".git"), "worktree", "add", "-q", dotTree, "main")

	plain := mkdir(t, base, "plain", "dir")
	link := filepath.Join(base, "link")
	if err := os.Symlink(plain, link); err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct{ path, want string }{
		"main":          {main, main},
		"subdirectory":  {sub, main},
		"inside .git":   {filepath.Join(main, ".git"), main},
		"linked":        {linked, main},
		"bare":          {bare, bare},
		"bare worktree": {bareTree, bare},
		"dot bare":      {dotTree, filepath.Join(dotParent, ".git")},
		"non-git":       {plain, plain},
		"symlink":       {link, plain},
	} {
		got, err := s.git.Root(context.Background(), tc.path)
		if err != nil || got != tc.want {
			t.Errorf("%s: Root(%s) = %q, %v; want %q", name, tc.path, got, err, tc.want)
		}
	}

	// GIT_DIR from a hook environment must not redirect resolution.
	t.Setenv("GIT_DIR", filepath.Join(main, ".git"))
	if got, err := s.git.Root(context.Background(), plain); err != nil || got != plain {
		t.Errorf("with GIT_DIR: %q, %v", got, err)
	}

	first := initAt(t, s, types.InitRequest{Path: linked})
	again := initAt(t, s, types.InitRequest{Path: main})
	if first.Project.RootPath != main || again.Created || again.Project.Slug != first.Project.Slug {
		t.Errorf("worktree and main differ: %+v vs %+v", first.Project, again.Project)
	}
	if got := initAt(t, s, types.InitRequest{Path: bareTree}).Project; got.RootPath != bare || got.Slug != "proj" {
		t.Errorf("bare project = %+v", got)
	}
}

func TestAgentIDPrecedence(t *testing.T) {
	base := isolate(t)
	s, _, _ := started(t)
	main := repo(t, base, "repo")
	linked := filepath.Join(base, "linked")
	git(t, main, "worktree", "add", "-q", "-b", "feature/x", linked)
	initAt(t, s, types.InitRequest{Path: main})
	plain := mkdir(t, base, "plain")
	initAt(t, s, types.InitRequest{Path: plain})

	check := func(req types.ResolveRequest, id, source string) {
		t.Helper()
		got := resolve(t, s, req).Identity
		if got.AgentID != id || got.Source != source {
			t.Errorf("identity = %+v, want %s from %s", got, id, source)
		}
	}
	t.Setenv("WS_AGENT_ID", "env-agent")
	t.Setenv("T3CODE_THREAD_ID", "thread-1")
	flag := types.IdentityInput{ExplicitFlag: "flag-agent"}
	check(types.ResolveRequest{Path: linked, Identity: flag}, "flag-agent", types.AgentSourceFlag)
	check(types.ResolveRequest{Path: linked}, "env-agent", types.AgentSourceEnv)
	t.Setenv("WS_AGENT_ID", " ")
	check(types.ResolveRequest{Path: linked}, "thread-1", types.AgentSourceThread)
	t.Setenv("T3CODE_THREAD_ID", "")
	check(types.ResolveRequest{Path: linked}, "feature-x", types.AgentSourceBranch)
	check(types.ResolveRequest{Path: plain}, types.DefaultAgentID, types.AgentSourceDefault)
	git(t, linked, "checkout", "-q", "--detach")
	check(types.ResolveRequest{Path: linked}, types.DefaultAgentID, types.AgentSourceDefault)
}

func TestSlugsAndReinit(t *testing.T) {
	base := isolate(t)
	s, _, _ := started(t)
	a := mkdir(t, base, "a", "My Proj")
	b := mkdir(t, base, "b", "my_proj")
	c := mkdir(t, base, "c", "my-proj")

	// Concurrent initialisation must still give distinct slugs.
	var wg sync.WaitGroup
	for _, dir := range []string{a, b, c} {
		wg.Go(func() {
			if _, err := s.InitWorkspace(context.Background(), types.InitRequest{Path: dir}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	projects, err := s.ListProjects(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var slugs []string
	for _, p := range projects {
		slugs = append(slugs, p.Slug)
	}
	slices.Sort(slugs)
	if !slices.Equal(slugs, []string{"my-proj", "my-proj-2", "my-proj-3"}) {
		t.Fatalf("slugs = %v", slugs)
	}

	before := resolve(t, s, types.ResolveRequest{Path: a}).Project
	again := initAt(t, s, types.InitRequest{Path: a, Dir: "other"})
	if again.Created || again.Project != before {
		t.Errorf("re-init changed record: %+v -> %+v", before, again.Project)
	}
	if _, err := os.Stat(filepath.Join(a, "other")); !errors.Is(err, os.ErrNotExist) {
		t.Error("re-init without update created a second directory")
	}
	updated := initAt(t, s, types.InitRequest{Path: a, Dir: "other", Update: true}).Project
	if updated.Slug != before.Slug || updated.WSDir != filepath.Join(a, "other") || !updated.CreatedAt.Equal(before.CreatedAt) {
		t.Errorf("update = %+v", updated)
	}

	_, err = s.ResolveWorkspace(context.Background(), types.ResolveRequest{Slug: "absent"})
	wantCode(t, err, types.WorkspaceErrSlugNotFound)
	_, err = s.ResolveWorkspace(context.Background(), types.ResolveRequest{Path: base})
	wantCode(t, err, types.WorkspaceErrNotInitialized)
	_, err = s.InitWorkspace(context.Background(), types.InitRequest{Path: mkdir(t, base, "d"), Dir: "../escape"})
	wantCode(t, err, types.WorkspaceErrPathEscape)
	if got := resolve(t, s, types.ResolveRequest{Slug: before.Slug}).Project.RootPath; got != a {
		t.Errorf("resolve by slug = %s", got)
	}
	if err := os.RemoveAll(updated.WSDir); err != nil {
		t.Fatal(err)
	}
	_, err = s.ResolveWorkspace(context.Background(), types.ResolveRequest{Slug: before.Slug})
	wantCode(t, err, types.WorkspaceErrNotInitialized)
}

func TestLayoutAndGitignore(t *testing.T) {
	base := isolate(t)
	s, b, events := started(t)
	main := repo(t, base, "repo")

	out, err := b.Dispatch(context.Background(), bus.Command{
		Name: types.CmdInitWorkspace, CorrelationID: "c1", Payload: types.InitRequest{Path: main},
	})
	if err != nil {
		t.Fatal(err)
	}
	res := out.(types.InitResult)
	if !res.Created || !res.GitignoreWarning || res.Project.WSDir != filepath.Join(main, ".agent-ws") {
		t.Errorf("result = %+v", res)
	}
	if ev := waitFor(t, events, types.EventWorkspaceInitialized); ev.CorrelationID != "c1" {
		t.Errorf("correlation = %q", ev.CorrelationID)
	}
	entries, err := os.ReadDir(res.Project.WSDir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			t.Errorf("unexpected directory %s", e.Name())
		}
		names = append(names, e.Name())
	}
	if want := []string{"cursors.json", "events.jsonl", "feedback.jsonl", "plan.md"}; !slices.Equal(names, want) {
		t.Errorf("layout = %v", names)
	}
	if _, err := os.Stat(filepath.Join(main, ".gitignore")); !errors.Is(err, os.ErrNotExist) {
		t.Error("init touched .gitignore")
	}

	plan := filepath.Join(res.Project.WSDir, types.PlanFile)
	if err := os.WriteFile(plan, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(main, ".gitignore"), []byte(".agent-ws/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if again := initAt(t, s, types.InitRequest{Path: main}); again.GitignoreWarning || len(again.CreatedFiles) != 0 {
		t.Errorf("ignored re-init = %+v", again)
	}
	if got, err := os.ReadFile(plan); err != nil || string(got) != "mine" {
		t.Errorf("plan overwritten: %q, %v", got, err)
	}

	t.Setenv("WS_DIR", "from-env")
	if got := initAt(t, s, types.InitRequest{Path: mkdir(t, base, "plain")}); got.GitignoreWarning ||
		filepath.Base(got.Project.WSDir) != "from-env" {
		t.Errorf("WS_DIR = %+v", got)
	}

	info, err := os.Stat(filepath.Join(base, "xdg", "ws", "registry.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("registry: %v, %v", info, err)
	}
	_, err = b.Dispatch(context.Background(), bus.Command{Name: types.CmdResolveWorkspace, Payload: 3})
	wantCode(t, err, bus.ErrCodeInvalidCommand)
}

func TestDiskChanged(t *testing.T) {
	base := isolate(t)
	s, _, events := started(t)
	project := initAt(t, s, types.InitRequest{Path: mkdir(t, base, "p")}).Project

	expect := func() types.DiskChangedEvent {
		t.Helper()
		return waitFor(t, events, types.EventWorkspaceDiskChanged).Payload.(types.DiskChangedEvent)
	}
	for _, content := range []string{"one", "two", "three"} {
		if err := os.WriteFile(filepath.Join(project.WSDir, types.PlanFile), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := expect()
	if got.Slug != project.Slug || got.WSDir != project.WSDir || !slices.Equal(got.Files, []string{types.PlanFile}) {
		t.Errorf("event = %+v", got)
	}
	select {
	case ev := <-events:
		t.Errorf("burst not debounced: %+v", ev)
	case <-time.After(300 * time.Millisecond):
	}

	// Atomic replacement reports the target, never the temp file.
	if err := fsutil.AtomicWriteFile(filepath.Join(project.WSDir, types.CursorsFile), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := expect(); !slices.Equal(got.Files, []string{types.CursorsFile}) {
		t.Errorf("atomic write files = %v", got.Files)
	}

	// A project registered before Start is watched by a new instance.
	_, _, events2 := started(t)
	if err := os.WriteFile(filepath.Join(project.WSDir, types.PlanFile), []byte("four"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, events2, types.EventWorkspaceDiskChanged)
}

func TestLifecycle(t *testing.T) {
	base := isolate(t)
	ctx := context.Background()
	b, _ := newBus(t)
	s := New(b)

	wantCode(t, s.Start(ctx), system.SystemErrInvalidState)
	wantCode(t, s.Stop(ctx), system.SystemErrInvalidState)
	if s.Name() != "workspace" || s.Version() != "0.1.0" || s.Health().State != system.HealthStopped {
		t.Errorf("identity: %s %s %+v", s.Name(), s.Version(), s.Health())
	}
	_, err := s.ListProjects(ctx)
	wantCode(t, err, system.SystemErrInvalidState)

	if err := s.Initialize(ctx, "", []byte(`{"lock_timeout_ms":60000}`)); err != nil {
		t.Fatal(err)
	}
	wantCode(t, s.Initialize(ctx, "", nil), system.SystemErrInvalidState)
	wantCode(t, s.Stop(ctx), system.SystemErrInvalidState)
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	wantCode(t, s.Start(ctx), system.SystemErrInvalidState)

	// Hold the registry lock so that an in-flight init outlives a short Stop.
	dir := mkdir(t, base, "p")
	result := make(chan error, 1)
	err = fsutil.WithFileLock(ctx, s.registry.Path+".lock", func() error {
		go func() {
			_, err := s.InitWorkspace(ctx, types.InitRequest{Path: dir})
			result <- err
		}()
		// Let the init pass admission before stopping.
		time.Sleep(200 * time.Millisecond)
		stopCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		err := s.Stop(stopCtx)
		wantCode(t, err, system.SystemErrStopFailed)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("stop cause = %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Errorf("in-flight init: %v", err)
	}
	if err := s.Stop(ctx); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
	if s.Health().State != system.HealthStopped {
		t.Errorf("health = %+v", s.Health())
	}
	wantCode(t, s.Stop(ctx), system.SystemErrInvalidState)
}

func TestLockTimeoutAndCorruptRegistry(t *testing.T) {
	base := isolate(t)
	b, _ := newBus(t)
	s := New(b)
	ctx := context.Background()
	if err := s.Initialize(ctx, "", []byte(`{"lock_timeout_ms":30}`)); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	mkdir(t, filepath.Dir(s.registry.Path))
	err := fsutil.WithFileLock(ctx, s.registry.Path+".lock", func() error {
		_, err := s.InitWorkspace(ctx, types.InitRequest{Path: base})
		wantCode(t, err, types.WorkspaceErrLockTimeout)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.registry.Path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = s.InitWorkspace(ctx, types.InitRequest{Path: base})
	wantCode(t, err, types.WorkspaceErrIOFailed)
	if got, readErr := os.ReadFile(s.registry.Path); readErr != nil || string(got) != "{broken" {
		t.Errorf("corrupt registry overwritten: %q, %v", got, readErr)
	}
}

func TestConfigRejected(t *testing.T) {
	base := isolate(t)
	custom := filepath.Join(base, "custom.json")
	write := func(content string) string {
		t.Helper()
		path := filepath.Join(base, "config.json")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	for name, tc := range map[string]struct{ file, overrides string }{
		"unknown file field":      {file: `{"nope":1}`},
		"trailing data":           {file: `{} {}`},
		"unknown override":        {overrides: `{"nope":1}`},
		"non-whitelisted":         {overrides: `{"registry_path":"/x"}`},
		"negative debounce":       {overrides: `{"debounce_ms":-1}`},
		"missing configured file": {file: "-"},
	} {
		b, events := newBus(t)
		path := ""
		switch tc.file {
		case "":
		case "-":
			path = filepath.Join(base, "absent.json")
		default:
			path = write(tc.file)
		}
		err := New(b).Initialize(context.Background(), path, []byte(tc.overrides))
		if err == nil {
			t.Fatalf("%s: accepted", name)
		}
		wantCode(t, err, system.SystemErrInitFailed)
		ev := waitFor(t, events, types.EventConfigRejected)
		if p := ev.Payload.(types.ConfigRejectedEvent); p.System != "workspace" || strings.TrimSpace(p.Reason) == "" {
			t.Errorf("%s: payload = %+v", name, p)
		}
	}

	b, _ := newBus(t)
	s := New(b)
	if err := s.Initialize(context.Background(), write(`{"registry_path":"`+custom+`","ws_dir":"cfg"}`), []byte(`{"ws_dir":"usr"}`)); err != nil {
		t.Fatal(err)
	}
	if s.registry.Path != custom || s.cfg.WSDir != "usr" {
		t.Errorf("cfg = %+v", s.cfg)
	}
}
