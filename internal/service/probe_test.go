package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func TestDraftAdoptFlow(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	os.WriteFile(filepath.Join(target, "go.mod"), []byte("module x\n"), 0o644)
	os.MkdirAll(filepath.Join(target, "plans"), 0o755)
	os.WriteFile(filepath.Join(target, "plans", "roadmap.md"), []byte("# R\n"), 0o644)

	r, err := svc.ProbeFolder(target, "")
	if err != nil {
		t.Fatal(err)
	}
	rel, err := svc.WriteDraft(r)
	if err != nil {
		t.Fatal(err)
	}
	if !svc.Store.Exists(rel) {
		t.Fatal("draft not written")
	}
	// Drafts must not leak into discovery.
	projs, err := svc.Projects()
	if err != nil {
		t.Fatal(err)
	}
	if len(projs) != 0 {
		t.Fatalf("draft leaked into projects: %+v", projs)
	}
	if err := svc.AdoptDraft(r.Name, adoptGrant(svc, r.Name)); err != nil {
		t.Fatal(err)
	}
	if !svc.Store.Exists(rel) {
		t.Fatal("draft must stay on disk as the review artifact")
	}
	projs, err = svc.Projects()
	if err != nil || len(projs) != 1 {
		t.Fatalf("projects = %+v, %v", projs, err)
	}
	if len(projs[0].RoadmapSources) != 1 || !projs[0].TestCommands[0].Suggested {
		t.Fatalf("adopted = %+v", projs[0])
	}
	if err := svc.AdoptDraft("missing", adoptGrant(svc, "missing")); err == nil {
		t.Fatal("adopting missing draft must fail")
	}
}

func TestSuggestedCommandsRefused(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	p := domain.Project{Name: "demo",
		Repos:        []domain.RepoRef{{Name: "r", Path: repo}},
		TestCommands: []domain.TestCommand{{Name: "x", Argv: []string{"echo", "x"}, Suggested: true}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RunTestCommands("demo"); err == nil {
		t.Fatal("suggested commands must be refused until confirmed")
	}
}
