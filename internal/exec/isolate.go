package exec

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Snapshot captures a repository's worktree and metadata state so a later
// snapshot can prove nothing changed. Best effort: missing pieces read
// as empty rather than failing.
type Snapshot struct {
	HEAD   string `json:"head"`
	Status string `json:"status"`
	Index  string `json:"index"`
	Tree   string `json:"tree,omitempty"`
}

// Equal reports whether two snapshots describe identical state.
func (s Snapshot) Equal(o Snapshot) bool {
	return s == o
}

// SnapshotRepo records HEAD, porcelain status, .git/index checksum and,
// for non-git directories, a file manifest instead.
func SnapshotRepo(dir string) Snapshot {
	var s Snapshot
	if out, err := gitOut(dir, "rev-parse", "HEAD"); err == nil {
		s.HEAD = strings.TrimSpace(string(out))
	}
	if out, err := gitOut(dir, "status", "--porcelain=v1", "--untracked-files=normal"); err == nil {
		s.Status = string(out)
	} else {
		s.Tree = manifestTree(dir)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, ".git", "index")); err == nil {
		sum := sha256.Sum256(raw)
		s.Index = "sha256:" + hex.EncodeToString(sum[:])
	}
	return s
}

func manifestTree(dir string) string {
	var b strings.Builder
	count := 0
	_ = filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || count >= 5000 {
			return nil
		}
		if e.IsDir() {
			if e.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		fi, err := e.Info()
		if err != nil {
			return nil
		}
		fmt.Fprintf(&b, "%s %d %d\n", rel, fi.Size(), fi.ModTime().UnixNano())
		count++
		return nil
	})
	sum := sha256.Sum256([]byte(b.String()))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func gitOut(dir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// PrepareWorktree creates an isolated execution copy of a repo worktree
// and returns its path plus cleanup. Strategy: clone at the pinned HEAD
// (no hardlinks, independent object store), then overlay worktree changes
// (modified, staged, untracked, renamed, deleted). Non-git directories
// fall back to a plain copy excluding .git. The source is only read.
func PrepareWorktree(src string) (string, func(), error) {
	dst, err := os.MkdirTemp("", "tracker-exec-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dst) }
	head, herr := gitOut(src, "rev-parse", "HEAD")
	if herr != nil {
		// No git metadata: plain copy, still isolated from the source.
		os.RemoveAll(dst)
		if err := copyTree(src, dst); err != nil {
			return "", nil, err
		}
	} else {
		rev := strings.TrimSpace(string(head))
		// Clone into a subdir (git refuses to clone into a non-empty dir).
		os.RemoveAll(dst)
		if out, err := gitClone(src, dst); err != nil {
			return "", nil, fmt.Errorf("exec: clone: %w: %s", err, out)
		}
		if out, err := gitIn(dst, "checkout", "--detach", "--quiet", rev); err != nil {
			cleanup()
			return "", nil, fmt.Errorf("exec: checkout %s: %w: %s", shortSHA(rev), err, out)
		}
		if err := overlayWorktree(src, dst); err != nil {
			cleanup()
			return "", nil, err
		}
	}
	// Sibling-relative go.mod replaces (e.g. ../miniapp) resolve against
	// the copy's location; link them back to the real checkouts (read use).
	if err := linkReplaces(src, dst); err != nil {
		cleanup()
		return "", nil, err
	}
	return dst, cleanup, nil
}

var replaceRe = regexp.MustCompile(`(?m)^\s*replace\s+\S+\s+=>\s+(\.\./[^ \n]*)\s*$`)

// linkReplaces symlinks single-level relative replace targets (../x) from
// the copy's parent back to the original checkout. Deeper or absolute
// targets are left alone (documented limitation).
func linkReplaces(src, dst string) error {
	raw, err := os.ReadFile(filepath.Join(dst, "go.mod"))
	if err != nil {
		return nil
	}
	for _, m := range replaceRe.FindAllStringSubmatch(string(raw), -1) {
		rel := m[1]
		if strings.Contains(rel[3:], "..") {
			continue
		}
		link := filepath.Join(filepath.Dir(dst), strings.TrimPrefix(rel, "../"))
		if _, err := os.Lstat(link); err == nil {
			continue
		}
		target := filepath.Join(src, rel)
		if fi, err := os.Stat(target); err != nil || !fi.IsDir() {
			continue
		}
		if err := os.Symlink(target, link); err != nil {
			return err
		}
	}
	return nil
}

func gitClone(src, dst string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "clone", "--no-hardlinks", "--no-checkout", "--quiet", src, dst)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return errb.String(), err
	}
	return "", nil
}

func gitIn(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return errb.String(), err
	}
	return "", nil
}

// overlayWorktree replicates worktree state (modified/staged/untracked/
// renamed/deleted) from src into dst by plain file copy.
func overlayWorktree(src, dst string) error {
	out, err := gitOut(src, "status", "--porcelain=v1", "--untracked-files=normal")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if len(line) < 4 {
			continue
		}
		x, y, rest := line[0], line[1], line[3:]
		from, to, renamed := rest, rest, false
		if i := strings.Index(rest, " -> "); i >= 0 {
			from, to, renamed = rest[:i], rest[i+4:], true
		}
		from = unquote(from)
		to = unquote(to)
		switch {
		case x == 'D' || y == 'D':
			os.Remove(filepath.Join(dst, filepath.FromSlash(to)))
			if renamed {
				os.Remove(filepath.Join(dst, filepath.FromSlash(from)))
			}
		default:
			if renamed {
				os.Remove(filepath.Join(dst, filepath.FromSlash(from)))
			}
			if err := copyFile(filepath.Join(src, filepath.FromSlash(from)), filepath.Join(dst, filepath.FromSlash(to))); err != nil {
				return err
			}
		}
	}
	return nil
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && strings.HasPrefix(s, `"`) {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
	}
	return s
}

func copyFile(src, dst string) error {
	fi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		os.Remove(dst)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.Symlink(target, dst)
	}
	if !fi.Mode().IsRegular() {
		return nil
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dst, raw, fi.Mode().Perm()); err != nil {
		return err
	}
	return nil
}

// copyTree copies src to dst excluding any .git directory.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(os.PathSeparator)) {
			if e.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if e.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		return copyFile(p, filepath.Join(dst, rel))
	})
}

func shortSHA(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}
