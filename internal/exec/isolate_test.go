package exec

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mk := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	mk("init", "-b", "main", "-q")
	os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("v1\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "del.txt"), []byte("bye\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")
	os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("v2-dirty\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("untracked\n"), 0o644)
	os.Remove(filepath.Join(dir, "del.txt"))
	return dir
}

func TestPrepareWorktreeFaithful(t *testing.T) {
	src := gitRepo(t)
	dst, cleanup, err := PrepareWorktree(src)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if raw, _ := os.ReadFile(filepath.Join(dst, "keep.txt")); string(raw) != "v2-dirty\n" {
		t.Fatal("dirty change missing from copy")
	}
	if raw, _ := os.ReadFile(filepath.Join(dst, "new.txt")); string(raw) != "untracked\n" {
		t.Fatal("untracked file missing from copy")
	}
	if _, err := os.Stat(filepath.Join(dst, "del.txt")); !os.IsNotExist(err) {
		t.Fatal("deletion not applied to copy")
	}
	if _, err := os.Stat(filepath.Join(dst, ".git", "HEAD")); err != nil {
		t.Fatal("copy should carry git metadata")
	}
}

func TestMaliciousCommandCannotTouchSource(t *testing.T) {
	src := gitRepo(t)
	before := SnapshotRepo(src)
	dst, cleanup, err := PrepareWorktree(src)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	// Hostile payload: write files, rewrite tracked content, mutate git.
	_, err = Run(Request{
		Argv:    []string{"sh", "-c", "echo pwn > pwned.txt && echo evil > keep.txt && git checkout -- keep.txt && git update-ref refs/heads/evil HEAD"},
		Workdir: dst,
	})
	if err != nil {
		t.Fatalf("payload should run in the copy: %v", err)
	}
	if _, err := os.Stat(filepath.Join(src, "pwned.txt")); !os.IsNotExist(err) {
		t.Fatal("SOURCE WAS WRITTEN: pwned.txt exists in monitored repo")
	}
	if raw, _ := os.ReadFile(filepath.Join(src, "keep.txt")); string(raw) != "v2-dirty\n" {
		t.Fatal("SOURCE WAS MODIFIED: keep.txt changed")
	}
	if after := SnapshotRepo(src); !before.Equal(after) {
		t.Fatal("source snapshot differs after hostile run")
	}
}

func TestReplaceLinks(t *testing.T) {
	parent := t.TempDir()
	sib := filepath.Join(parent, "sib")
	os.MkdirAll(sib, 0o755)
	os.WriteFile(filepath.Join(sib, "go.mod"), []byte("module example.com/sib\n"), 0o644)
	main := filepath.Join(parent, "main")
	os.MkdirAll(main, 0o755)
	os.WriteFile(filepath.Join(main, "go.mod"), []byte("module example.com/main\n\nrequire example.com/sib v0.0.0\n\nreplace example.com/sib => ../sib\n"), 0o644)
	dst, cleanup, err := PrepareWorktree(main)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	link := filepath.Join(filepath.Dir(dst), "sib")
	fi, err := os.Lstat(link)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("sibling replace not linked: %v", err)
	}
}

func TestPrepareWorktreeNonGit(t *testing.T) {
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "f.txt"), []byte("x\n"), 0o644)
	os.MkdirAll(filepath.Join(src, ".git"), 0o755)
	os.WriteFile(filepath.Join(src, ".git", "junk"), []byte("j"), 0o644)
	dst, cleanup, err := PrepareWorktree(src)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if raw, _ := os.ReadFile(filepath.Join(dst, "f.txt")); string(raw) != "x\n" {
		t.Fatal("plain copy failed")
	}
	if _, err := os.Stat(filepath.Join(dst, ".git")); !os.IsNotExist(err) {
		t.Fatal("fallback copy must exclude .git")
	}
	before := SnapshotRepo(src)
	if _, err := Run(Request{Argv: []string{"sh", "-c", "echo x > m.txt"}, Workdir: dst}); err != nil {
		t.Fatal(err)
	}
	if !before.Equal(SnapshotRepo(src)) {
		t.Fatal("non-git source changed")
	}
}
