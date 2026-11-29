package probe

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInspectGoProject(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "go.mod"), "module example.com/x\n")
	write(t, filepath.Join(root, "plans", "roadmap.md"), "# Roadmap\n")
	write(t, filepath.Join(root, "docs", "adr", "001.md"), "# ADR\n")
	write(t, filepath.Join(root, "notes.md"), "# Notes\n")
	write(t, filepath.Join(root, "node_modules", "dep", "readme.md"), "# Dep\n")
	r, err := Inspect(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.IsGit {
		t.Fatal("plain dir must not be git")
	}
	if len(r.Signals) != 1 {
		t.Fatalf("signals = %v", r.Signals)
	}
	if len(r.Tests) != 2 || !r.Tests[0].Suggested {
		t.Fatalf("suggested tests = %+v", r.Tests)
	}
	if len(r.Candidates) != 3 {
		t.Fatalf("candidates = %+v", r.Candidates)
	}
	if r.Candidates[0].Path != "plans/roadmap.md" {
		t.Fatalf("top candidate = %+v", r.Candidates[0])
	}
	if r.Candidates[1].Path != "docs/adr/001.md" {
		t.Fatalf("second = %+v", r.Candidates[1])
	}
	draft := r.DraftManifest()
	if len(draft.RoadmapSources) != 3 || draft.RoadmapSources[0].Path != "plans/roadmap.md" {
		t.Fatalf("draft sources = %+v", draft.RoadmapSources)
	}
}

func TestInspectGitProject(t *testing.T) {
	root := t.TempDir()
	mk := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	mk("init", "-b", "main", "-q")
	write(t, filepath.Join(root, "Cargo.toml"), "[package]\n")
	mk("add", ".")
	mk("commit", "-qm", "one")
	r, err := Inspect(root, "My_Project!")
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsGit || r.Branch != "main" || len(r.HEAD) != 40 || !r.Clean {
		t.Fatalf("git result = %+v", r)
	}
	if r.Name != "my-project" {
		t.Fatalf("name = %s", r.Name)
	}
	if len(r.Signals) != 1 || len(r.Tests) != 1 {
		t.Fatalf("rust signals = %v tests = %+v", r.Signals, r.Tests)
	}
}

func TestRoadmapNameWins(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "docs", "prompt9_plan_review.md"), "# R\n")
	write(t, filepath.Join(root, "docs", "roadmap.md"), "# Roadmap\n")
	r, err := Inspect(root, "x")
	if err != nil {
		t.Fatal(err)
	}
	if r.Candidates[0].Path != "docs/roadmap.md" {
		t.Fatalf("top = %+v", r.Candidates[0])
	}
}

func TestInspectMissing(t *testing.T) {
	if _, err := Inspect(filepath.Join(t.TempDir(), "nope"), ""); err == nil {
		t.Fatal("missing dir must fail")
	}
}
