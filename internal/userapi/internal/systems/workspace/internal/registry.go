package internal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/fsutil"
	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/systems/workspace/types"
)

// Registry is the flat-file project registry. Writers serialise on Path+".lock";
// readers rely on atomic replacement.
type Registry struct {
	Path string
}

// DefaultRegistryPath returns $XDG_CONFIG_HOME/ws/registry.json, falling back
// to ~/.config/ws/registry.json. Relative XDG values are ignored.
func DefaultRegistryPath() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "ws", "registry.json"), nil
}

// Load reads the registry; a missing file is an empty registry.
func (r Registry) Load() (types.RegistryFile, error) {
	file := types.RegistryFile{Version: types.RegistryVersion, Projects: []types.ProjectRecord{}}
	data, err := os.ReadFile(r.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return file, err
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return file, fmt.Errorf("parse %s: %w", r.Path, err)
	}
	if file.Version != types.RegistryVersion {
		return file, fmt.Errorf("unsupported registry version %d in %s", file.Version, r.Path)
	}
	return file, nil
}

// Update applies fn under the registry lock and writes the result if fn reports
// a change and no error.
func (r Registry) Update(ctx context.Context, fn func(*types.RegistryFile) (changed bool, err error)) error {
	if err := os.MkdirAll(filepath.Dir(r.Path), 0o700); err != nil {
		return err
	}
	return fsutil.WithFileLock(ctx, r.Path+".lock", func() error {
		file, err := r.Load()
		if err != nil {
			return err
		}
		changed, err := fn(&file)
		if err != nil || !changed {
			return err
		}
		data, err := json.MarshalIndent(file, "", "  ")
		if err != nil {
			return err
		}
		return fsutil.AtomicWriteFile(r.Path, append(data, '\n'), 0o600)
	})
}

// AllocateSlug returns the sanitised base name of root, suffixed -2, -3, … until
// no project uses it.
func AllocateSlug(root string, projects []types.ProjectRecord) string {
	name := filepath.Base(root)
	if name == ".git" { // bare repository cloned as <project>/.git
		name = filepath.Base(filepath.Dir(root))
	}
	return UniqueSlug(strings.TrimSuffix(name, ".git"), projects)
}

// UniqueSlug returns requested sanitised to [a-z0-9-], suffixed -2, -3, … until
// none of projects uses it.
func UniqueSlug(requested string, projects []types.ProjectRecord) string {
	base := sanitizeSlug(requested)

	taken := make(map[string]bool, len(projects))
	for _, p := range projects {
		taken[p.Slug] = true
	}
	slug := base
	for n := 2; taken[slug]; n++ {
		slug = fmt.Sprintf("%s-%d", base, n)
	}
	return slug
}

func sanitizeSlug(s string) string {
	mapped := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, strings.ToLower(s))
	slug := strings.Join(strings.FieldsFunc(mapped, func(r rune) bool { return r == '-' }), "-")
	if slug == "" {
		return "project"
	}
	return slug
}
