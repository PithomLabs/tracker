package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/exec"
	"github.com/PithomLabs/tracker/internal/git"
)

// Evidence inspects a project's repositories without executing repo code:
// git state plus files changed since the latest baseline (or worktree
// changes when no baseline exists).
func (s *Service) Evidence(project string) ([]domain.EvidenceItem, error) {
	p, err := s.GetProject(project)
	if err != nil {
		return nil, err
	}
	base, _ := s.LatestBaseline(project, true)
	headByRepo := map[string]string{}
	if base != nil {
		for _, r := range base.Repos {
			headByRepo[r.Repo] = r.HEAD
		}
	}
	var out []domain.EvidenceItem
	for _, r := range p.Repos {
		st := inspectRepo(p.Name, r)
		out = append(out, domain.EvidenceItem{
			Kind:     "git-state",
			Repo:     r.Name,
			Ref:      st.Branch + "@" + st.HEAD,
			Observed: time.Now().UTC(),
			Detail:   fmt.Sprintf("clean=%v note=%s", st.Clean, st.Note),
		})
		if !git.IsRepo(r.Path) {
			continue
		}
		names, err := git.ChangedNames(r.Path, headByRepo[r.Name])
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			out = append(out, domain.EvidenceItem{
				Kind:     "changed-file",
				Repo:     r.Name,
				Ref:      n,
				Observed: time.Now().UTC(),
			})
		}
	}
	return out, nil
}

// RunTestCommands executes a project's authorized test commands inside an
// isolated copy of the repo (never the monitored checkout) and returns
// their provenance records. Execution is NOT sandboxed (see poc-scope.md),
// but the monitored codebase cannot be written by construction; a pre/post
// snapshot proves it afterwards.
func (s *Service) RunTestCommands(project string) ([]domain.ExecRecord, error) {
	p, err := s.GetProject(project)
	if err != nil {
		return nil, err
	}
	if len(p.Repos) == 0 {
		return nil, fmt.Errorf("project %s: no repos", project)
	}
	repo := p.Repos[0].Path
	for _, c := range p.TestCommands {
		if c.Suggested {
			return nil, fmt.Errorf("command %s is suggested-only: owner must confirm it first", c.Name)
		}
	}
	before := exec.SnapshotRepo(repo)
	work, cleanup, err := exec.PrepareWorktree(repo)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	var out []domain.ExecRecord
	for _, c := range p.TestCommands {
		dir := work
		if c.Workdir != "" {
			dir = filepath.Join(work, c.Workdir)
			if !strings.HasPrefix(filepath.Clean(dir), filepath.Clean(work)) {
				return nil, fmt.Errorf("command %s: workdir escapes repo", c.Name)
			}
		}
		timeout := exec.DefaultTimeout
		if c.Timeout != "" {
			d, err := time.ParseDuration(c.Timeout)
			if err != nil {
				return nil, fmt.Errorf("command %s: bad timeout: %w", c.Name, err)
			}
			timeout = d
		}
		rec, err := exec.Run(exec.Request{Argv: c.Argv, Workdir: dir, Timeout: timeout})
		if err != nil {
			return nil, fmt.Errorf("command %s: %w", c.Name, err)
		}
		rec.Name = c.Name
		out = append(out, rec)
	}
	changed := !before.Equal(exec.SnapshotRepo(repo))
	digest, derr := exec.DigestWorktree(work)
	heads := map[string]string{}
	for _, r := range p.Repos {
		if h := exec.SnapshotRepo(r.Path).HEAD; h != "" {
			heads[r.Name] = h
		}
	}
	for i := range out {
		out[i].Isolated = true
		out[i].Source = repo
		out[i].SourceChanged = changed
		out[i].Executor = "tracker-assess"
		out[i].Heads = heads
		if derr == nil {
			out[i].WorktreeDigest = digest
		}
	}
	return out, nil
}

// HashFile returns the sha256 digest of a file (for release binding).
func HashFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}
