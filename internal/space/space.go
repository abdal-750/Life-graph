// Package space prepares a notes folder for Life Graph from the library embedded in the program,
// with the same rules as scripts/new-space.sh.
package space

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const root = "library/LifeGraph"

// managed files are always replaced; everything else in Library/LifeGraph is only copied when missing.
var managed = map[string]bool{"lifegraph.plug.js": true, "PLUG.md": true, "Queries.md": true, "Suggestion Bar.md": true}

// Prepare installs or updates the library in <dir>/Library/LifeGraph. Without join it also adds the starter
// pages (index, Life Areas, Unsorted) when missing. It always adds .stignore when missing.
func Prepare(lib fs.FS, dir string, join bool) error {
	dst := filepath.Join(dir, "Library", "LifeGraph")
	return fs.WalkDir(lib, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, root), "/")
		if d.IsDir() || strings.HasSuffix(rel, ".map") {
			return nil
		}
		switch {
		case rel == ".stignore":
			return copyFile(lib, p, filepath.Join(dir, ".stignore"), false)
		case strings.HasPrefix(rel, "Starter/"):
			if join {
				return nil
			}
			return copyFile(lib, p, filepath.Join(dir, path.Base(rel)), false)
		default:
			return copyFile(lib, p, filepath.Join(dst, filepath.FromSlash(rel)), managed[rel])
		}
	})
}

func copyFile(lib fs.FS, src, dst string, replace bool) error {
	if !replace {
		if _, err := os.Stat(dst); err == nil {
			return nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	b, err := fs.ReadFile(lib, src)
	if err != nil {
		return err
	}
	if cur, err := os.ReadFile(dst); err == nil && bytes.Equal(cur, b) {
		return nil // unchanged: don't touch it (Syncthing would resend it to every device)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}
