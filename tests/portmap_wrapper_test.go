package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/justyourcasualbotbot/agent-ws/ui"
)

type portmapClaimResult struct {
	App   string `json:"app"`
	Port  int    `json:"port"`
	Bind  string `json:"bind"`
	State string `json:"state"`
}

func runPortmap(t *testing.T, portmapHome string, args ...string) (string, string, int) {
	t.Helper()

	scriptPath := filepath.Join("..", "scripts", "portmap.sh")
	cmd := exec.Command(scriptPath, args...)

	env := make([]string, 0, len(os.Environ())+1)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "PORTMAP_HOME=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "PORTMAP_HOME="+portmapHome)
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode()
	}

	t.Fatalf("failed to execute %s %v: %v", scriptPath, args, err)
	return "", "", -1
}

func reserveEphemeralFreePort(t *testing.T) int {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ephemeral port: %v", err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close()
		t.Fatalf("unexpected listener address type %T", ln.Addr())
	}
	port := addr.Port
	if err := ln.Close(); err != nil {
		t.Fatalf("close ephemeral listener: %v", err)
	}
	return port
}

func TestPortmapWrapperClaimCollisionRelease(t *testing.T) {
	portmapHome := t.TempDir()
	port := reserveEphemeralFreePort(t)
	portStr := strconv.Itoa(port)
	pidStr := strconv.Itoa(os.Getpid())

	// 1. Claim a free port in the isolated PORTMAP_HOME registry.
	stdout, stderr, code := runPortmap(
		t,
		portmapHome,
		"claim",
		"--app", "test-alpha",
		"--port", portStr,
		"--purpose", "isolated wrapper test",
		"--pid", pidStr,
		"--no-prompt",
		"--json",
	)
	if code == 3 {
		t.Skipf("portmap is not installed on this host (exit 3): %s", strings.TrimSpace(stderr))
	}
	if code != 0 {
		t.Fatalf("initial claim failed (exit %d): stdout=%q stderr=%q", code, stdout, stderr)
	}

	var claimed portmapClaimResult
	if err := json.Unmarshal([]byte(stdout), &claimed); err != nil {
		t.Fatalf("decode claim JSON %q: %v", stdout, err)
	}
	if claimed.App != "test-alpha" || claimed.Port != port {
		t.Fatalf("unexpected claim entry: %+v (want app=test-alpha port=%d)", claimed, port)
	}

	// 2. Colliding claim by a different app must fail with exit 1 or 2.
	_, stderr, code = runPortmap(
		t,
		portmapHome,
		"claim",
		"--app", "test-beta",
		"--port", portStr,
		"--purpose", "collision test",
		"--pid", pidStr,
		"--no-prompt",
	)
	if code != 1 && code != 2 {
		t.Fatalf("colliding claim exit = %d, want 1 or 2 (stderr=%q)", code, stderr)
	}

	// 3. Invalid claim with --no-prompt (missing --port) must fail with exit 2.
	_, stderr, code = runPortmap(
		t,
		portmapHome,
		"claim",
		"--app", "test-gamma",
		"--no-prompt",
	)
	if code != 2 {
		t.Fatalf("missing --port with --no-prompt exit = %d, want 2 (stderr=%q)", code, stderr)
	}

	// 4. Release the initial claim.
	stdout, stderr, code = runPortmap(
		t,
		portmapHome,
		"release",
		"--app", "test-alpha",
		"--port", portStr,
	)
	if code != 0 {
		t.Fatalf("release failed (exit %d): stdout=%q stderr=%q", code, stdout, stderr)
	}

	// 5. Re-claiming the released port with another app must now succeed.
	stdout, stderr, code = runPortmap(
		t,
		portmapHome,
		"claim",
		"--app", "test-beta",
		"--port", portStr,
		"--purpose", "post-release reclaim",
		"--pid", pidStr,
		"--no-prompt",
	)
	if code != 0 {
		t.Fatalf("reclaim after release failed (exit %d): stdout=%q stderr=%q", code, stdout, stderr)
	}

	_, stderr, code = runPortmap(
		t,
		portmapHome,
		"release",
		"--app", "test-beta",
		"--port", portStr,
	)
	if code != 0 {
		t.Fatalf("cleanup release failed (exit %d): stderr=%q", code, stderr)
	}
}

func TestPortmapWrapperMissingToolExit3(t *testing.T) {
	// An empty toolkit home plus a system-only PATH hides any installed portmap,
	// so this runs the same way on developer hosts and in CI.
	env := make([]string, 0, len(os.Environ())+2)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "OPS_TOOLKIT_HOME=") || strings.HasPrefix(entry, "PATH=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "OPS_TOOLKIT_HOME="+t.TempDir(), "PATH=/usr/bin:/bin")

	cmd := exec.Command(filepath.Join("..", "scripts", "portmap.sh"), "list")
	cmd.Env = env

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("portmap.sh list error = %v, want exit status 3 (stderr=%q)", err, stderr.String())
	}
	if code := exitErr.ExitCode(); code != 3 {
		t.Fatalf("portmap.sh list exit = %d, want 3 (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "portmap: not installed") {
		t.Fatalf("stderr missing actionable message; got %q", stderr.String())
	}
}

func TestUIDistFSEmbedsIndexHTML(t *testing.T) {
	indexBytes, err := fs.ReadFile(ui.DistFS, "dist/index.html")
	if err != nil {
		t.Fatalf("read dist/index.html from ui.DistFS: %v", err)
	}

	html := string(indexBytes)
	if !strings.Contains(html, "<title>agent-ws</title>") {
		t.Fatalf("dist/index.html missing expected title; got:\n%s", html)
	}
	if !strings.Contains(html, `id="root"`) {
		t.Fatalf("dist/index.html missing root mount element; got:\n%s", html)
	}

	entries, err := fs.ReadDir(ui.DistFS, "dist/assets")
	if err != nil {
		t.Fatalf("read dist/assets from ui.DistFS: %v", err)
	}

	var hasJS, hasCSS bool
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".js") {
			hasJS = true
		}
		if strings.HasSuffix(name, ".css") {
			hasCSS = true
		}
	}
	if !hasJS || !hasCSS {
		t.Fatalf("expected built JS and CSS assets in dist/assets (hasJS=%v, hasCSS=%v)", hasJS, hasCSS)
	}
}
