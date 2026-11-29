package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func TestEvidenceChangedFiles(t *testing.T) {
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
	os.WriteFile(repo+"/road.md", []byte("# Plan\n"), 0o644)
	os.WriteFile(repo+"/f.txt", []byte("v1\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")

	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Name: "demo",
		Repos:          []domain.RepoRef{{Name: "r", Path: repo}},
		RoadmapSources: []domain.RoadmapSource{{Path: "road.md", Kind: "markdown"}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(repo+"/f.txt", []byte("v2\n"), 0o644)
	items, err := svc.Evidence("demo")
	if err != nil {
		t.Fatal(err)
	}
	var changed []string
	for _, it := range items {
		if it.Kind == "changed-file" {
			changed = append(changed, it.Ref)
		}
	}
	if len(changed) != 1 || changed[0] != "f.txt" {
		t.Fatalf("changed = %v", changed)
	}
	if !filepath.IsAbs(repo) {
		t.Fatal("unreachable")
	}
}

func TestRunTestCommands(t *testing.T) {
	root := t.TempDir()
	repo := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Name: "demo",
		Repos:        []domain.RepoRef{{Name: "r", Path: repo}},
		TestCommands: []domain.TestCommand{{Name: "echo", Argv: []string{"echo", "ok"}}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	recs, err := svc.RunTestCommands("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].ExitCode != 0 {
		t.Fatalf("recs = %+v", recs)
	}
	if !recs[0].Isolated || recs[0].SourceChanged {
		t.Fatalf("recs = %+v", recs)
	}
}

func TestRunTestCommandsIsolated(t *testing.T) {
	root := t.TempDir()
	repo := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Name: "demo",
		Repos:        []domain.RepoRef{{Name: "r", Path: repo}},
		TestCommands: []domain.TestCommand{{Name: "writer", Argv: []string{"sh", "-c", "echo x > marker.txt"}}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	recs, err := svc.RunTestCommands("demo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, "marker.txt")); !os.IsNotExist(err) {
		t.Fatal("writing command reached the monitored repo")
	}
	if !recs[0].Isolated || recs[0].SourceChanged {
		t.Fatalf("recs = %+v", recs)
	}
}
