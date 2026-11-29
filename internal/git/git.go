// Package git inspects local Git repositories read-only. It never runs
// fetch, pull, checkout, reset, or any mutating command, and sets
// GIT_OPTIONAL_LOCKS=0 so even reads avoid lock files.
package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
	maxOutput      = 8 << 20
)

// run executes git with argv (never a shell) in dir.
func run(dir string, timeout time.Duration, args ...string) ([]byte, error) {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var out bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &out, n: maxOutput}
	cmd.Stderr = &bytes.Buffer{}
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return out.Bytes(), nil
}

type limitedWriter struct {
	w *bytes.Buffer
	n int64
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if int64(l.w.Len()) >= l.n {
		return len(p), nil // cap: record truncation at the caller
	}
	room := l.n - int64(l.w.Len())
	if int64(len(p)) > room {
		l.w.Write(p[:room])
		return len(p), nil
	}
	return l.w.Write(p)
}

// IsRepo reports whether dir holds a git repository.
func IsRepo(dir string) bool {
	_, err := run(dir, 10*time.Second, "rev-parse", "--git-dir")
	return err == nil
}

// HEAD returns the full HEAD SHA of dir.
func HEAD(dir string) (string, error) {
	out, err := run(dir, 0, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Branch returns the current branch name of dir.
func Branch(dir string) (string, error) {
	out, err := run(dir, 0, "branch", "--show-current")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Remote returns the origin URL of dir ("" when none).
func Remote(dir string) string {
	out, err := run(dir, 0, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Status returns porcelain status output ("" when clean).
func Status(dir string) (string, error) {
	out, err := run(dir, 0, "status", "--porcelain=v1", "--untracked-files=normal")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// Log returns the last n oneline commits.
func Log(dir string, n int) ([]string, error) {
	if n <= 0 {
		n = 10
	}
	out, err := run(dir, 0, "log", fmt.Sprintf("-n%d", n), "--pretty=%H %s")
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}

// ChangedNames lists paths changed between rev and HEAD plus worktree changes.
func ChangedNames(dir, rev string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		for _, l := range strings.Split(s, "\n") {
			l = strings.TrimSpace(l)
			if l == "" || seen[l] {
				continue
			}
			seen[l] = true
			out = append(out, l)
		}
	}
	if rev != "" {
		raw, err := run(dir, 0, "diff", "--name-only", rev+"...HEAD")
		if err != nil {
			return nil, err
		}
		add(string(raw))
	}
	raw, err := run(dir, 0, "diff", "--name-only")
	if err != nil {
		return nil, err
	}
	add(string(raw))
	raw, err = run(dir, 0, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	add(string(raw))
	return out, nil
}
