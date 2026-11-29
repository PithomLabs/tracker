package exec

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// maxDigestFiles bounds worktree digestion. Exceeding it is an explicit
// error, never a silent truncation: a partial digest must not pose as
// the identity of the executed state.
const maxDigestFiles = 50000

// DigestWorktree returns a deterministic content digest of the effective
// worktree rooted at dir: sorted relative paths plus file contents,
// .git excluded. Symlinks are hashed as their readlink text (never
// followed), so hostile links cannot escape the digest walk; what the
// digest covers is exactly what sits in the walked tree. Used to bind
// independently executed validations to the assessed worktree state.
func DigestWorktree(dir string) (string, error) {
	var rels []string
	err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return rerr
		}
		if rel == "." {
			return nil
		}
		if rel == ".git" || len(rel) > 5 && rel[:5] == ".git/" {
			if e.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if e.IsDir() {
			return nil
		}
		rels = append(rels, rel)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("digest %s: %w", dir, err)
	}
	if len(rels) > maxDigestFiles {
		return "", fmt.Errorf("digest %s: %d files exceed bound %d", dir, len(rels), maxDigestFiles)
	}
	sort.Strings(rels)
	h := sha256.New()
	for _, rel := range rels {
		fi, err := os.Lstat(filepath.Join(dir, rel))
		if err != nil {
			return "", fmt.Errorf("digest %s: %w", dir, err)
		}
		fmt.Fprintf(h, "%s\x00", rel)
		if fi.Mode()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(filepath.Join(dir, rel))
			if err != nil {
				return "", fmt.Errorf("digest %s: %w", dir, err)
			}
			fmt.Fprintf(h, "link:%s\x00", target)
			continue
		}
		if !fi.Mode().IsRegular() {
			fmt.Fprintf(h, "nonregular\x00")
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return "", fmt.Errorf("digest %s: %w", dir, err)
		}
		h.Write(raw)
		h.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}
