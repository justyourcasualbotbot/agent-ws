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

const libcheckGHStub = `#!/bin/sh
case "$3" in
ws-base-libs) cat <<'JSON'
[{"name":"ws-error-go","description":"Domain-free Go structured error-value primitives.","url":"https://github.com/ws-base-libs/ws-error-go","repositoryTopics":[{"name":"error-handling"},{"name":"go"}]},
{"name":"ws-error","description":"Universal C++23 error contract.","url":"https://github.com/ws-base-libs/ws-error","repositoryTopics":null},
{"name":"ws-error-cpp23","description":"C++23 error primitives.","url":"https://github.com/ws-base-libs/ws-error-cpp23","repositoryTopics":null}]
JSON
;;
*) echo '[]' ;;
esac
`

const subprocessTimeout = 15 * time.Second

func buildLibcheck(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ws-libcheck")
	ctx, cancel := context.WithTimeout(context.Background(), subprocessTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", bin, "../cmd/ws-libcheck")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func TestLibcheckCLIGolden(t *testing.T) {
	bin := buildLibcheck(t)
	stubDir, root, failDir := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(stubDir, "gh"), []byte(libcheckGHStub), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(failDir, "gh"), []byte("#!/bin/sh\nexit 4\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "ws-libs", "ws-error-go"), 0o755); err != nil {
		t.Fatal(err)
	}

	// One deadline covers every CLI invocation of this test.
	ctx, cancel := context.WithTimeout(context.Background(), subprocessTimeout)
	defer cancel()

	run := func(ghDir string, args ...string) (string, string, int) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Env = []string{"PATH=" + ghDir + ":/usr/bin:/bin", "HOME=" + root, "WS_ROOT=" + root}
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		code := 0
		if err := cmd.Run(); err != nil {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("run %v: %v", args, err)
			}
			code = exitErr.ExitCode()
		}
		if strings.ContainsRune(stdout.String()+stderr.String(), '\x1b') {
			t.Errorf("%v: ANSI escape in non-TTY output", args)
		}
		return stdout.String(), stderr.String(), code
	}

	golden := []struct {
		fixture, capability string
		code                int
	}{
		{"libcheck_build_new.txt", "quantum flux", 0},
		{"libcheck_review_extend.txt", "error handling", 10},
	}
	for _, tt := range golden {
		want, err := os.ReadFile(filepath.Join("fixtures", "cli", tt.fixture))
		if err != nil {
			t.Fatal(err)
		}
		got, stderr, code := run(stubDir, "--capability", tt.capability, "--lang", "go")
		if code != tt.code || got != string(want) || stderr != "" {
			t.Errorf("%s: code = %d stderr = %q\ngot:\n%s\nwant:\n%s", tt.fixture, code, stderr, got, want)
		}
	}

	for _, tt := range golden {
		fixture := strings.TrimSuffix(tt.fixture, ".txt") + ".json"
		want, err := os.ReadFile(filepath.Join("fixtures", "cli", fixture))
		if err != nil {
			t.Fatal(err)
		}
		got, stderr, code := run(stubDir, "--capability", tt.capability, "--lang", "go", "--json")
		got = strings.ReplaceAll(got, root, "<WS_ROOT>")
		if code != tt.code || got != string(want) || stderr != "" {
			t.Errorf("%s: code = %d stderr = %q\ngot:\n%s\nwant:\n%s", fixture, code, stderr, got, want)
		}
	}

	exits := []struct {
		name, ghDir string
		args        []string
		code        int
		stderr      string
	}{
		{"help", stubDir, []string{"--help"}, 0, ""},
		{"version", stubDir, []string{"--version"}, 0, ""},
		{"bare", stubDir, nil, 2, "InvalidQuery"},
		{"missing lang", stubDir, []string{"--capability", "error"}, 2, "InvalidQuery"},
		{"unknown flag", stubDir, []string{"--unknown-flag"}, 2, "InvalidQuery"},
		{"positional", stubDir, []string{"extra"}, 2, "InvalidQuery"},
		{"bad lang", stubDir, []string{"--capability", "error", "--lang", "cobol"}, 2, "InvalidQuery"},
		{"gh fails", failDir, []string{"--capability", "error", "--lang", "go"}, 1, "RemoteUnavailable"},
		{"offline ignores gh", failDir, []string{"--capability", "error", "--lang", "go", "--offline"}, 10, ""},
	}
	for _, tt := range exits {
		stdout, stderr, code := run(tt.ghDir, tt.args...)
		if code != tt.code || !strings.Contains(stderr, tt.stderr) {
			t.Errorf("%s: code = %d stderr = %q", tt.name, code, stderr)
		}
		if tt.code == 1 || tt.code == 2 {
			if stdout != "" {
				t.Errorf("%s: unexpected stdout %q", tt.name, stdout)
			}
		}
	}

	args := []string{"--capability", "error", "--lang", "go", "--json"}
	first, _, code := run(stubDir, args...)
	second, _, _ := run(stubDir, args...)
	if code != 10 || first != second {
		t.Fatalf("json: code = %d deterministic = %v", code, first == second)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(first), &decoded); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, first)
	}
	snake := regexp.MustCompile(`"([^"]+)":`)
	for _, m := range snake.FindAllStringSubmatch(first, -1) {
		if !regexp.MustCompile(`^[a-z]+(_[a-z]+)*$`).MatchString(m[1]) {
			t.Errorf("key %q is not snake_case", m[1])
		}
	}
}
