package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const buildTimeout = 30 * time.Second

var timestampRE = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})`)

type wsSandbox struct {
	t               *testing.T
	bin, home, root string
}

type wsResult struct {
	stdout, stderr string
	code           int
}

func (s wsSandbox) env(extra ...string) []string {
	return append([]string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + s.home,
		"XDG_CONFIG_HOME=" + filepath.Join(s.home, "config"),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
	}, extra...)
}

func (s wsSandbox) run(dir string, env []string, args ...string) wsResult {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), subprocessTimeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, s.bin, args...)
	cmd.Dir, cmd.Env = dir, s.env(env...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || ctx.Err() != nil {
			s.t.Fatalf("ws %v: %v", args, err)
		}
		code = exit.ExitCode()
	}
	if strings.Contains(stdout.String()+stderr.String(), "\x1b[") {
		s.t.Errorf("ws %v: ANSI escape in non-TTY output", args)
	}
	return wsResult{stdout.String(), stderr.String(), code}
}

// ok runs a command that must succeed silently on stderr.
func (s wsSandbox) ok(dir string, args ...string) string {
	s.t.Helper()
	res := s.run(dir, nil, args...)
	if res.code != 0 || res.stderr != "" {
		s.t.Fatalf("ws %v: code = %d stderr = %q", args, res.code, res.stderr)
	}
	return res.stdout
}

func (s wsSandbox) git(args ...string) {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), subprocessTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{
		"-C", s.root, "-c", "user.name=test", "-c", "user.email=test@example.invalid",
	}, args...)...)
	cmd.Env = s.env()
	if out, err := cmd.CombinedOutput(); err != nil {
		s.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (s wsSandbox) golden(fixture, got string) {
	s.t.Helper()
	got = strings.ReplaceAll(got, filepath.Join(s.root, ".agent-ws"), "<WS_DIR>")
	got = strings.ReplaceAll(got, s.root, "<ROOT>")
	got = timestampRE.ReplaceAllString(got, "<TS>")
	want, err := os.ReadFile(filepath.Join("fixtures", "cli", fixture))
	if err != nil {
		s.t.Fatal(err)
	}
	if got != string(want) {
		s.t.Errorf("%s:\ngot:\n%s\nwant:\n%s", fixture, got, want)
	}
}

func buildWS(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ws")
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", bin, "../cmd/ws")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// newSandbox returns an isolated repository named demo with one commit.
func newSandbox(t *testing.T, bin string) wsSandbox {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := wsSandbox{t: t, bin: bin, home: filepath.Join(base, "home"), root: filepath.Join(base, "demo")}
	for _, dir := range []string{s.home, s.root} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	s.git("init", "-q", "-b", "main")
	s.git("commit", "-q", "--allow-empty", "-m", "init")
	return s
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const samplePlan = `# Plan

## Phase One

- [ ] [T1] first task
- [ ] [T2] second task
`

func TestWSCLI(t *testing.T) {
	bin := buildWS(t)

	// Each format runs the same steps in its own sandbox, so both are exact.
	for ext, flags := range map[string][]string{"txt": nil, "json": {"--json"}} {
		t.Run("golden "+ext, func(t *testing.T) {
			s := newSandbox(t, bin)
			with := func(args ...string) []string { return append(args, flags...) }
			s.golden("ws_init."+ext, s.ok(s.root, with("init")...))
			writeFile(t, filepath.Join(s.root, ".agent-ws", "plan.md"), samplePlan)
			s.golden("ws_status."+ext, s.ok(s.root,
				with("status", "building the CLI", "--state", "working", "--agent", "agent-1", "--task", "T1", "--parent", "lead")...))
			s.golden("ws_plan_check."+ext, s.ok(s.root, with("plan", "check", "T1", "done", "and", "verified")...))
		})
	}

	t.Run("worktree shares the canonical workspace", func(t *testing.T) {
		s := newSandbox(t, bin)
		s.ok(s.root, "init")
		linked := filepath.Join(filepath.Dir(s.root), "linked")
		s.git("worktree", "add", "-q", "-b", "feature/x", linked)

		if got := s.ok(linked, "status", "from branch"); !strings.HasPrefix(got, "OK seq=1 agent=feature-x state=info ") {
			t.Errorf("status = %q", got)
		}
		res := s.run(linked, []string{"T3CODE_THREAD_ID=thread-7"}, "status", "from thread")
		if res.code != 0 || !strings.HasPrefix(res.stdout, "OK seq=2 agent=thread-7 ") {
			t.Errorf("status = %+v", res)
		}
		res = s.run(linked, []string{"T3CODE_THREAD_ID=thread-7", "WS_AGENT_ID=env-1"}, "status", "from env")
		if res.code != 0 || !strings.HasPrefix(res.stdout, "OK seq=3 agent=env-1 ") {
			t.Errorf("status = %+v", res)
		}
		events := readFile(t, filepath.Join(s.root, ".agent-ws", "events.jsonl"))
		if strings.Count(events, "\n") != 3 || !strings.Contains(events, `"agent_id":"feature-x"`) {
			t.Errorf("events:\n%s", events)
		}
		if _, err := os.Stat(filepath.Join(linked, ".agent-ws")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("linked worktree got its own workspace: %v", err)
		}
	})

	t.Run("plan", func(t *testing.T) {
		s := newSandbox(t, bin)
		s.ok(s.root, "init")
		plan := filepath.Join(s.root, ".agent-ws", "plan.md")
		writeFile(t, plan, samplePlan)
		s.ok(s.root, "plan", "check", "T2")
		writeFile(t, plan, strings.Replace(readFile(t, plan), "## Phase One\n", "## Phase One\n\nnew line\n- [ ] [T0] inserted\n", 1))

		if got := s.ok(s.root, "plan", "check", "T2", "--uncheck"); !strings.HasPrefix(got, "OK task=T2 checked=false changed=true ") {
			t.Errorf("uncheck = %q", got)
		}
		if got := s.ok(s.root, "plan", "check", "T2", "--uncheck"); !strings.Contains(got, "changed=false") {
			t.Errorf("repeat = %q", got)
		}
		want := readFile(t, plan)
		if got := s.ok(s.root, "plan", "read"); got != want {
			t.Errorf("read = %q, want %q", got, want)
		}
		writeFile(t, plan, want+"\n## Later\n\n- [ ] other\n")
		if got := s.ok(s.root, "plan", "read", "--section", "later"); got != "## Later\n\n- [ ] other\n" {
			t.Errorf("section = %q", got)
		}
		var decoded map[string]any
		if err := json.Unmarshal([]byte(s.ok(s.root, "plan", "read", "--json")), &decoded); err != nil || decoded["markdown"] == nil {
			t.Errorf("read --json = %v, %v", decoded, err)
		}
	})

	t.Run("url", func(t *testing.T) {
		s := newSandbox(t, bin)
		s.ok(s.root, "init", "--slug", "My App")
		const base = "http://127.0.0.1:20000"
		for target, want := range map[string]string{
			"":          base + "/p/my-app/#/feed",
			"feed":      base + "/p/my-app/#/feed",
			"plan":      base + "/p/my-app/#/plan",
			"plan:T1.1": base + "/p/my-app/#/plan#T1.1",
			"projects":  base + "/",
			"/":         base + "/",
		} {
			args := []string{"url"}
			if target != "" {
				args = append(args, target)
			}
			if got := s.ok(s.root, args...); got != want+"\n" {
				t.Errorf("url %q = %q, want %q", target, got, want)
			}
		}
		if got := s.ok(s.root, "url", "plan", "--json"); got != `{"slug":"my-app","target":"plan","url":"`+base+`/p/my-app/#/plan"}`+"\n" {
			t.Errorf("url --json = %q", got)
		}
		if got := s.ok(s.root, "url", "--host", "box", "--port", "8080"); got != "http://box:8080/p/my-app/#/feed\n" {
			t.Errorf("url host/port = %q", got)
		}
		res := s.run(s.root, []string{"WS_BASE_URL=https://ws.example/x/"}, "url")
		if res.stdout != "https://ws.example/x/p/my-app/#/feed\n" {
			t.Errorf("url WS_BASE_URL = %+v", res)
		}
	})

	t.Run("custom dir", func(t *testing.T) {
		s := newSandbox(t, bin)
		if got := s.ok(s.root, "init", "--dir", ".custom"); !strings.HasSuffix(got, "WARN: .custom/ is not gitignored\n") {
			t.Errorf("init = %q", got)
		}
		s.ok(s.root, "status", "hello")
		if events := readFile(t, filepath.Join(s.root, ".custom", "events.jsonl")); !strings.Contains(events, "hello") {
			t.Errorf("events = %q", events)
		}
		writeFile(t, filepath.Join(s.root, ".gitignore"), ".custom/\n")
		if got := s.ok(s.root, "init"); strings.Contains(got, "WARN") || !strings.Contains(got, ".custom") {
			t.Errorf("re-init = %q", got)
		}
	})

	t.Run("exit codes", func(t *testing.T) {
		s := newSandbox(t, bin)
		check := func(code int, stderr string, args ...string) {
			t.Helper()
			res := s.run(s.root, nil, args...)
			if res.code != code || !strings.Contains(res.stderr, stderr) {
				t.Errorf("ws %v: code = %d stderr = %q", args, res.code, res.stderr)
			}
			if code != 0 && (res.stdout != "" || strings.Count(res.stderr, "\n") != 1 || !strings.HasPrefix(res.stderr, "ws: ")) {
				t.Errorf("ws %v: stdout = %q stderr = %q", args, res.stdout, res.stderr)
			}
		}
		check(1, "[NotInitialized]", "status", "too early")
		s.ok(s.root, "init")
		check(1, "[PlanAnchorNotFound]", "plan", "check", "nope")
		check(1, "[PlanAnchorNotFound]", "plan", "read", "--section", "nope")
		for _, args := range [][]string{
			{"bogus"}, {"--bogus"}, {"init", "extra"}, {"init", "--slug", "!!"}, {"url", "nope"}, {"url", "plan:"},
			{"status"}, {"status", " "}, {"status", "a", "b"}, {"status", "a", "--state", "nope"},
			{"plan", "nope"}, {"plan", "check"}, {"plan", "read", "extra"}, {"url", "--port", "0"},
		} {
			check(2, "", args...)
		}
		for _, args := range [][]string{{}, {"--help"}, {"--version"}, {"plan"}} {
			check(0, "", args...)
		}
	})
}
