package exec

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDigestDeterministicAndSensitive(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	os.MkdirAll(filepath.Join(dir, ".git", "objects"), 0o755)
	os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref"), 0o644)
	d1, err := DigestWorktree(dir)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := DigestWorktree(dir)
	if err != nil || d1 != d2 {
		t.Fatalf("not deterministic: %s %s %v", d1, d2, err)
	}
	// .git content must not affect the digest.
	os.WriteFile(filepath.Join(dir, ".git", "index"), []byte("idx"), 0o644)
	d3, err := DigestWorktree(dir)
	if err != nil || d3 != d1 {
		t.Fatal("digest must exclude .git")
	}
	// Worktree content changes must change the digest.
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a2"), 0o644)
	d4, err := DigestWorktree(dir)
	if err != nil || d4 == d1 {
		t.Fatal("digest must cover file bytes")
	}
}

func TestDigestSymlinkAsText(t *testing.T) {
	dir := t.TempDir()
	victim := t.TempDir()
	os.WriteFile(filepath.Join(victim, "v.txt"), []byte("v"), 0o644)
	if err := os.Symlink(filepath.Join(victim, "v.txt"), filepath.Join(dir, "link")); err != nil {
		t.Skip("symlinks unavailable")
	}
	d1, err := DigestWorktree(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Changing the link TARGET content must not change the digest: links
	// hash as readlink text, never followed.
	os.WriteFile(filepath.Join(victim, "v.txt"), []byte("v2"), 0o644)
	d2, err := DigestWorktree(dir)
	if err != nil || d2 != d1 {
		t.Fatal("digest must not follow symlinks")
	}
	// Retargeting the link itself must change it.
	os.Remove(filepath.Join(dir, "link"))
	os.Symlink(filepath.Join(victim, "other"), filepath.Join(dir, "link"))
	d3, err := DigestWorktree(dir)
	if err != nil || d3 == d1 {
		t.Fatal("digest must cover link targets as text")
	}
}
