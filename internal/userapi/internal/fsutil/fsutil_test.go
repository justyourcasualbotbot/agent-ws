package fsutil

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWithFileLockMutualExclusion(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "sub", "x.lock")
	// The race detector cannot see flock, so overlap is counted with atomics.
	var holders, ran atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			err := WithFileLock(context.Background(), lock, func() error {
				if holders.Add(1) != 1 {
					t.Error("lock held twice")
				}
				time.Sleep(time.Millisecond)
				holders.Add(-1)
				ran.Add(1)
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if ran.Load() != 20 {
		t.Errorf("ran = %d, want 20", ran.Load())
	}
}

func TestWithFileLockTimeoutAndRelease(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "x.lock")
	sentinel := errors.New("inner")
	err := WithFileLock(context.Background(), lock, func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		err := WithFileLock(ctx, lock, func() error {
			t.Error("acquired a held lock")
			return nil
		})
		if !errors.Is(err, ErrLockTimeout) || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v", err)
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Errorf("fn error lost: %v", err)
	}
	if err := WithFileLock(context.Background(), lock, func() error { return nil }); err != nil {
		t.Errorf("lock not released: %v", err)
	}
}

func assertOnly(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, ",") != strings.Join(names, ",") {
		t.Errorf("entries = %v, want %v", got, names)
	}
}

func TestAtomicWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	a, b := bytes.Repeat([]byte("a"), 1<<16), bytes.Repeat([]byte("b"), 1<<16)
	if err := AtomicWriteFile(path, a, 0o640); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 20 {
		data := a
		if i%2 == 0 {
			data = b
		}
		wg.Go(func() {
			if err := AtomicWriteFile(path, data, 0o640); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			got, err := os.ReadFile(path)
			if err != nil || (!bytes.Equal(got, a) && !bytes.Equal(got, b)) {
				t.Errorf("torn read: len %d, err %v", len(got), err)
			}
		})
	}
	wg.Wait()
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v, err %v", info.Mode(), err)
	}
	assertOnly(t, dir, "f")

	// A failed rename must not leave the temp file behind.
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := AtomicWriteFile(filepath.Join(dir, "d"), a, 0o600); err == nil {
		t.Error("overwriting a directory succeeded")
	}
	assertOnly(t, dir, "d", "f")
}

func TestAppendLineLocked(t *testing.T) {
	dir := t.TempDir()
	path, lock := filepath.Join(dir, "log.jsonl"), filepath.Join(dir, "log.lock")
	pad := strings.Repeat("z", 8192)
	var wg sync.WaitGroup
	for g := range 10 {
		wg.Go(func() {
			for i := range 10 {
				line := fmt.Appendf(nil, `{"id":"%d-%d","pad":"%s"}`, g, i, pad)
				if err := AppendLineLocked(context.Background(), path, lock, line); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
	seen := map[string]bool{}
	for _, l := range lines {
		var rec struct{ ID, Pad string }
		if err := json.Unmarshal(l, &rec); err != nil || rec.Pad != pad {
			t.Fatalf("torn line: %v", err)
		}
		seen[rec.ID] = true
	}
	if len(lines) != 100 || len(seen) != 100 {
		t.Errorf("lines = %d, unique = %d", len(lines), len(seen))
	}
	if err := AppendLineLocked(context.Background(), path, lock, []byte("a\nb")); !errors.Is(err, ErrInvalidLine) {
		t.Errorf("embedded newline: %v", err)
	}
}

func TestConfinePath(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, outside := filepath.Join(base, "root"), filepath.Join(base, "outside")
	for _, d := range []string{filepath.Join(root, "nested"), outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for link, dest := range map[string]string{
		"out": outside, "dangling": filepath.Join(outside, "missing"), "in": filepath.Join(root, "nested"),
	} {
		if err := os.Symlink(dest, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}

	for target, want := range map[string]string{
		"a":                           "a",
		"nested/new/deep":             "nested/new/deep",
		"nested/../a":                 "a",
		"in/f":                        "nested/f",
		"..a":                         "..a",
		filepath.Join(root, "nested"): "nested",
	} {
		got, err := ConfinePath(root, target)
		if err != nil || got != filepath.Join(root, want) {
			t.Errorf("ConfinePath(%q) = %q, %v", target, got, err)
		}
	}
	for _, target := range []string{
		"", ".", "..", "../escape", "nested/../../escape", outside, "out", "out/file", "out/new/file", "dangling", "dangling/x",
	} {
		if got, err := ConfinePath(root, target); !errors.Is(err, ErrPathEscape) {
			t.Errorf("ConfinePath(%q) = %q, %v; want ErrPathEscape", target, got, err)
		}
	}
}
