package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func setupProject(t *testing.T, root, name, doc string) {
	t.Helper()
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "road.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	p := domain.Project{
		Name:           name,
		Repos:          []domain.RepoRef{{Name: "r", Path: repo}},
		RoadmapSources: []domain.RoadmapSource{{Path: "road.md", Kind: "markdown"}},
		PolicyVersion:  "v1.0.0",
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Store.WriteJSON("plans/projects/"+name+".json", p); err != nil {
		t.Fatal(err)
	}
}

func TestImportApproveLatest(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Phase 0 Start\n\nDo things.\n\n- Acceptance: done.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	v1, err := svc.ImportRoadmap("demo")
	if err != nil {
		t.Fatal(err)
	}
	if v1 != "v1" {
		t.Fatalf("version = %s", v1)
	}
	base, err := svc.GetBaseline("demo", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if base.Status != domain.BaselineProposed || len(base.Items) != 2 {
		t.Fatalf("base = %+v", base)
	}
	if _, err := svc.LatestBaseline("demo", true); err == nil {
		t.Fatal("no approved baseline must error")
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	latest, err := svc.LatestBaseline("demo", true)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Version != "v1" || latest.ApprovedAt == nil {
		t.Fatalf("latest = %+v", latest)
	}
	listed, err := svc.ListBaselines("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Status != domain.BaselineApproved {
		t.Fatalf("list must overlay ledger status: %+v", listed)
	}
	v2, err := svc.ImportRoadmap("demo")
	if err != nil {
		t.Fatal(err)
	}
	if v2 != "v2" {
		t.Fatalf("version = %s", v2)
	}
}

func TestHarvestMissingSource(t *testing.T) {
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
		Repos:          []domain.RepoRef{{Name: "r", Path: repo}},
		RoadmapSources: []domain.RoadmapSource{{Path: "nope.md", Kind: "markdown"}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.HarvestDraft("demo"); err == nil {
		t.Fatal("missing source must fail")
	}
}
