package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func TestInitAndCredential(t *testing.T) {
	root := t.TempDir()
	token, err := InitRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if token == "" {
		t.Fatal("empty token")
	}
	if _, err := InitRoot(root); err == nil {
		t.Fatal("second init must fail")
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CheckCredential(token); err != nil {
		t.Fatal("valid credential rejected")
	}
	if err := svc.CheckCredential("wrong"); err == nil {
		t.Fatal("invalid credential accepted")
	}
	fi, err := os.Stat(filepath.Join(root, ".tracker", "credential"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("credential file mode = %v, %v", fi.Mode(), err)
	}
}

func TestDiscoverFixture(t *testing.T) {
	root := t.TempDir()
	repo := t.TempDir()
	mk := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	mk("init", "-b", "main", "-q")
	os.WriteFile(repo+"/f.txt", []byte("x\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")

	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Name: "demo", Repos: []domain.RepoRef{{Name: "r", Path: repo}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	states, err := svc.Discover()
	if err != nil {
		t.Fatal(err)
	}
	if len(states) != 1 {
		t.Fatalf("states = %d", len(states))
	}
	st := states[0]
	if st.Branch != "main" || !st.Clean || len(st.HEAD) != 40 || st.Note != "" {
		t.Fatalf("state = %+v", st)
	}
}

func TestDiscoverMissingPath(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Name: "demo", Repos: []domain.RepoRef{{Name: "r", Path: filepath.Join(root, "nope"), Remote: "x"}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	states, err := svc.Discover()
	if err != nil {
		t.Fatal(err)
	}
	if len(states) != 1 || states[0].Note == "" {
		t.Fatalf("expected noted state, got %+v", states)
	}
}

func TestProjectValidation(t *testing.T) {
	if err := checkProject(&domain.Project{}); err == nil {
		t.Fatal("empty project must fail")
	}
	if err := checkProject(&domain.Project{Name: "x", Repos: []domain.RepoRef{{Name: "r", Path: "relative"}}}); err == nil {
		t.Fatal("relative repo path must fail")
	}
}
