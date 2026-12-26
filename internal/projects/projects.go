package projects

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Project struct {
	Name string
	Path string
	Time time.Time
}

var skip = map[string]bool{
	".git": true, "venv": true, ".venv": true, "node_modules": true,
	"__pycache__": true, ".mypy_cache": true, ".pytest_cache": true,
}

func LastWorked(dir string) (Project, bool) {
	var best Project
	entries, err := os.ReadDir(dir)
	if err != nil {
		return best, false
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if t := newest(path); t.After(best.Time) {
			best = Project{e.Name(), path, t}
		}
	}
	return best, best.Name != ""
}

func LastOpened(dir string) (Project, bool) {
	var p Project
	home, err := os.UserHomeDir()
	if err != nil {
		return p, false
	}
	data, err := os.ReadFile(filepath.Join(home, ".last_project"))
	if err != nil {
		return p, false
	}
	stamp, name, found := strings.Cut(strings.TrimSpace(string(data)), " ")
	sec, err := strconv.ParseInt(stamp, 10, 64)
	if !found || err != nil {
		return p, false
	}
	path := filepath.Join(dir, name)
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return p, false
	}
	return Project{name, path, time.Unix(sec, 0)}, true
}

func Branch(path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", path, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func newest(root string) time.Time {
	var latest time.Time
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && path != root && skip[d.Name()] {
			return filepath.SkipDir
		}
		if d.IsDir() && path != root {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
		return nil
	})
	return latest
}
