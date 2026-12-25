// Package internal holds the workspace system's private helpers.
package internal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

// Git runs git subprocesses with a bounded timeout.
type Git struct {
	Timeout time.Duration
}

// repoEnv lists variables that would override the directory passed with -C.
var repoEnv = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE"}

type gitError struct {
	exitCode int
	stderr   string
}

func (e *gitError) Error() string { return fmt.Sprintf("git exit %d: %s", e.exitCode, e.stderr) }

func (g Git) run(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, g.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.WaitDelay = time.Second
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(repoEnv, name)
	}), "LC_ALL=C")

	out, err := cmd.Output()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", fmt.Errorf("git %s: %w", args[0], ctxErr)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", &gitError{exitCode: exit.ExitCode(), stderr: strings.TrimSpace(string(exit.Stderr))}
	}
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}

// Canonical returns the absolute, symlink-free form of an existing directory.
func Canonical(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("not a directory: %s", resolved)
	}
	return resolved, nil
}

// Root returns the canonical project root for dir: the main checkout for a
// repository and its linked worktrees, the repository directory for a bare
// repository, and dir itself outside Git.
func (g Git) Root(ctx context.Context, dir string) (string, error) {
	cwd, err := Canonical(dir)
	if err != nil {
		return "", err
	}
	common, err := g.run(ctx, cwd, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		var ge *gitError
		notRepo := errors.As(err, &ge) && strings.Contains(ge.stderr, "not a git repository")
		if notRepo || errors.Is(err, exec.ErrNotFound) {
			return cwd, nil
		}
		return "", err
	}
	if common, err = Canonical(common); err != nil {
		return "", err
	}

	bare, err := g.run(ctx, cwd, "--git-dir="+common, "config", "--type=bool", "--get", "core.bare")
	if err != nil {
		var ge *gitError
		if !errors.As(err, &ge) || ge.exitCode != 1 { // 1 means unset
			return "", err
		}
	}
	switch {
	case bare == "true":
		return common, nil
	case filepath.Base(common) == ".git":
		return filepath.Dir(common), nil
	}
	// Submodules and --separate-git-dir keep the common dir elsewhere.
	top, err := g.run(ctx, cwd, "rev-parse", "--path-format=absolute", "--show-toplevel")
	if err != nil {
		var ge *gitError
		if errors.As(err, &ge) {
			return common, nil // cwd is inside the Git directory
		}
		return "", err
	}
	return Canonical(top)
}

// Unignored reports whether path lies in a Git work tree at root and no ignore
// rule covers it. Errors (no repository, bare, outside the tree) report false.
func (g Git) Unignored(ctx context.Context, root, path string) bool {
	_, err := g.run(ctx, root, "check-ignore", "-q", "--", path+string(filepath.Separator))
	var ge *gitError
	return errors.As(err, &ge) && ge.exitCode == 1
}

// ResolveAgentID applies the precedence explicit flag, WS_AGENT_ID,
// T3CODE_THREAD_ID, checked-out branch, "main". A detached HEAD, a non-Git
// directory and a Git failure all fall through to "main".
func (g Git) ResolveAgentID(ctx context.Context, in types.IdentityInput) types.IdentityResult {
	for _, c := range []struct{ value, source string }{
		{in.ExplicitFlag, types.AgentSourceFlag},
		{in.EnvAgentID, types.AgentSourceEnv},
		{in.ThreadID, types.AgentSourceThread},
	} {
		if v := strings.TrimSpace(c.value); v != "" {
			return types.IdentityResult{AgentID: v, Source: c.source}
		}
	}
	if in.WorktreeDir != "" {
		branch, err := g.run(ctx, in.WorktreeDir, "symbolic-ref", "--quiet", "--short", "HEAD")
		if id := sanitizeAgentID(branch); err == nil && id != "" {
			return types.IdentityResult{AgentID: id, Source: types.AgentSourceBranch}
		}
	}
	return types.IdentityResult{AgentID: types.DefaultAgentID, Source: types.AgentSourceDefault}
}

func sanitizeAgentID(s string) string {
	return strings.Trim(strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		default:
			return '-'
		}
	}, s), "-")
}
