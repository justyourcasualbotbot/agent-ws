// Package fsutil provides domain-free file safety primitives.
package fsutil

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

var (
	// ErrLockTimeout reports that ctx ended before the lock was acquired.
	ErrLockTimeout = errors.New("fsutil: lock timeout")
	// ErrPathEscape reports a path that resolves outside its root.
	ErrPathEscape = errors.New("fsutil: path escapes root")
	// ErrInvalidLine reports a record containing an embedded newline.
	ErrInvalidLine = errors.New("fsutil: record contains a newline")
)

const (
	minLockBackoff = time.Millisecond
	maxLockBackoff = 50 * time.Millisecond
)

// WithFileLock runs fn while holding an exclusive flock on lockPath, creating
// the lock file and its directory if needed. The lock is not reentrant and the
// lock file is never removed.
func WithFileLock(ctx context.Context, lockPath string, fn func() error) (err error) {
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return fmt.Errorf("fsutil: create lock directory: %w", err)
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("fsutil: open lock file: %w", err)
	}
	// Closing the descriptor also releases the lock.
	defer func() { err = errors.Join(err, f.Close()) }()

	if err := acquire(ctx, int(f.Fd())); err != nil {
		return err
	}
	defer func() { _ = unix.Flock(int(f.Fd()), unix.LOCK_UN) }()
	return fn()
}

func acquire(ctx context.Context, fd int) error {
	backoff := minLockBackoff
	for {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("%w: %w", ErrLockTimeout, ctxErr)
		}
		err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
		switch {
		case err == nil:
			return nil
		case errors.Is(err, unix.EINTR):
			continue
		case !errors.Is(err, unix.EWOULDBLOCK):
			return fmt.Errorf("fsutil: flock: %w", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		backoff = min(2*backoff, maxLockBackoff)
	}
}

// AtomicWriteFile replaces path with data via a synced temp file in the same
// directory, so readers see either the old or the new content.
func AtomicWriteFile(path string, data []byte, perm os.FileMode) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("fsutil: create temp file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tmp.Close() // may already be closed
			_ = os.Remove(tmp.Name())
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("fsutil: write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("fsutil: sync temp file: %w", err)
	}
	if err := tmp.Chmod(perm); err != nil {
		return fmt.Errorf("fsutil: chmod temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("fsutil: close temp file: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("fsutil: rename temp file: %w", err)
	}
	return nil
}

// AppendLineLocked appends line as one newline-terminated record to path while
// holding the lock at lockPath. A single trailing newline on line is accepted.
func AppendLineLocked(ctx context.Context, path string, lockPath string, line []byte) error {
	body := bytes.TrimSuffix(line, []byte("\n"))
	if bytes.IndexByte(body, '\n') >= 0 {
		return ErrInvalidLine
	}
	record := append(append(make([]byte, 0, len(body)+1), body...), '\n')

	return WithFileLock(ctx, lockPath, func() (err error) {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return fmt.Errorf("fsutil: open for append: %w", err)
		}
		defer func() { err = errors.Join(err, f.Close()) }()
		if _, err := f.Write(record); err != nil {
			return fmt.Errorf("fsutil: append: %w", err)
		}
		if err := f.Sync(); err != nil {
			return fmt.Errorf("fsutil: sync: %w", err)
		}
		return nil
	})
}

// ConfinePath resolves targetPath (relative paths are taken from rootDir) and
// returns its canonical form if it lies strictly inside the canonical rootDir.
// Symlinks in existing components are followed; dangling symlinks are rejected.
// The check is not atomic with later use of the path.
func ConfinePath(rootDir, targetPath string) (string, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return "", fmt.Errorf("fsutil: root: %w", err)
	}
	root, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", fmt.Errorf("fsutil: resolve root: %w", err)
	}

	target := filepath.Clean(targetPath)
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, target)
	}
	resolved, err := resolveExisting(target)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(root, resolved)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %s", ErrPathEscape, targetPath)
	}
	return resolved, nil
}

// resolveExisting resolves symlinks on the deepest existing ancestor of path and
// re-appends the components that do not exist yet.
func resolveExisting(path string) (string, error) {
	rest := ""
	for current := path; ; {
		_, err := os.Lstat(current)
		if err == nil {
			resolved, err := filepath.EvalSymlinks(current)
			if errors.Is(err, fs.ErrNotExist) {
				return "", fmt.Errorf("%w: dangling symlink %s", ErrPathEscape, current)
			}
			if err != nil {
				return "", fmt.Errorf("fsutil: resolve: %w", err)
			}
			return filepath.Join(resolved, rest), nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("fsutil: stat: %w", err)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("fsutil: stat: %w", err)
		}
		rest = filepath.Join(filepath.Base(current), rest)
		current = parent
	}
}
