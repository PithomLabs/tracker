// Package service is Tracker's canonical domain layer. CLI, MCP, and HTTP
// adapters all call these methods; no business logic lives in adapters.
package service

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/git"
	"github.com/PithomLabs/tracker/internal/store"
)

const credentialRel = ".tracker/credential"

// Service owns the store root and the local credential.
type Service struct {
	Store *store.Store
	cred  string
}

// InitRoot creates a tracker root: plans layout plus a random 0600
// credential. It prints nothing; callers relay the token once.
func InitRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", err
	}
	st, err := store.New(abs)
	if err != nil {
		return "", err
	}
	if st.Exists(credentialRel) {
		return "", fmt.Errorf("already initialized: %s exists", credentialRel)
	}
	token := make([]byte, 24)
	if _, err := rand.Read(token); err != nil {
		return "", err
	}
	hexToken := hex.EncodeToString(token)
	p := filepath.Join(abs, credentialRel)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(p, []byte(hexToken+"\n"), 0o600); err != nil {
		return "", err
	}
	for _, d := range []string{"plans/policy", "plans/prompts", "plans/execution", "plans/records", "plans/projects", "plans/baselines", "plans/assessments", "plans/sessions"} {
		if err := os.MkdirAll(filepath.Join(abs, d), 0o755); err != nil {
			return "", err
		}
	}
	return hexToken, nil
}

// Open opens the service at root, requiring an initialized credential.
func Open(root string) (*Service, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	st, err := store.New(abs)
	if err != nil {
		return nil, err
	}
	raw, err := st.ReadFile(credentialRel)
	if err != nil {
		return nil, fmt.Errorf("not initialized (run init): %w", err)
	}
	cred := strings.TrimSpace(string(raw))
	if cred == "" {
		return nil, fmt.Errorf("empty credential at %s", credentialRel)
	}
	return &Service{Store: st, cred: cred}, nil
}

// Root returns the absolute root.
func (s *Service) Root() string { return s.Store.Root() }

// CheckCredential verifies the caller's credential in constant time.
func (s *Service) CheckCredential(got string) error {
	if subtle.ConstantTimeCompare([]byte(got), []byte(s.cred)) != 1 {
		return fmt.Errorf("invalid credential")
	}
	return nil
}

// Projects loads all project manifests.
func (s *Service) Projects() ([]domain.Project, error) {
	names, err := s.Store.List("plans/projects", ".json")
	if err != nil {
		return nil, err
	}
	var out []domain.Project
	for _, n := range names {
		if strings.HasSuffix(n, ".draft.json") {
			continue // drafts need explicit adoption first
		}
		var p domain.Project
		if err := s.Store.ReadJSON("plans/projects/"+n, &p); err != nil {
			return nil, fmt.Errorf("project %s: %w", n, err)
		}
		if err := checkProject(&p); err != nil {
			return nil, fmt.Errorf("project %s: %w", n, err)
		}
		out = append(out, p)
	}
	return out, nil
}

func checkProject(p *domain.Project) error {
	if p.Name == "" {
		return fmt.Errorf("missing name")
	}
	for _, r := range p.Repos {
		if r.Name == "" || r.Path == "" {
			return fmt.Errorf("repo missing name or path")
		}
		if !filepath.IsAbs(r.Path) {
			return fmt.Errorf("repo %s: path must be absolute", r.Name)
		}
	}
	for _, c := range p.TestCommands {
		if c.Name == "" || len(c.Argv) == 0 {
			return fmt.Errorf("test command missing name or argv")
		}
	}
	return nil
}

// GetProject loads one project manifest by name.
func (s *Service) GetProject(name string) (*domain.Project, error) {
	var p domain.Project
	if err := s.Store.ReadJSON("plans/projects/"+name+".json", &p); err != nil {
		return nil, fmt.Errorf("project %s: %w", name, err)
	}
	if err := checkProject(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Discover inspects every configured repository and records its state.
// It is read-only against monitored repos.
func (s *Service) Discover() ([]domain.RepoState, error) {
	projects, err := s.Projects()
	if err != nil {
		return nil, err
	}
	var out []domain.RepoState
	for _, p := range projects {
		for _, r := range p.Repos {
			out = append(out, inspectRepo(p.Name, r))
		}
	}
	return out, nil
}

func inspectRepo(project string, r domain.RepoRef) domain.RepoState {
	st := domain.RepoState{
		Project:   project,
		Repo:      r.Name,
		Path:      r.Path,
		Remote:    r.Remote,
		Inspected: time.Now().UTC(),
	}
	fi, err := os.Stat(r.Path)
	if err != nil || !fi.IsDir() {
		st.Note = "path missing or not a directory"
		return st
	}
	if !git.IsRepo(r.Path) {
		st.Note = "not a git repository"
		return st
	}
	if st.Remote == "" {
		st.Remote = git.Remote(r.Path)
	}
	if st.Branch, err = git.Branch(r.Path); err != nil {
		st.Note = "branch: " + err.Error()
		return st
	}
	if st.HEAD, err = git.HEAD(r.Path); err != nil {
		st.Note = "head: " + err.Error()
		return st
	}
	status, err := git.Status(r.Path)
	if err != nil {
		st.Note = "status: " + err.Error()
		return st
	}
	st.Status = status
	st.Clean = strings.TrimSpace(status) == ""
	return st
}
