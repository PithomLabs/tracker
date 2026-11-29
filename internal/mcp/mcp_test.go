package mcp

import (
	"os"
	"os/exec"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/service"
)

func setup(t *testing.T) (*service.Service, string) {
	t.Helper()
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
	os.WriteFile(repo+"/road.md", []byte("# Plan\n\n## Task One\n\n- Role: task\nBody.\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")
	token, err := service.InitRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Name: "demo",
		Repos:          []domain.RepoRef{{Name: "r", Path: repo}},
		RoadmapSources: []domain.RoadmapSource{{Path: "road.md", Kind: "markdown"}},
		PolicyVersion:  "v1.0.0"}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	if err := svc.Store.WriteFile("plans/policy/v1.0.0.md", []byte("# Policy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "approve-baseline", "demo", "v1", ""))); err != nil {
		t.Fatal(err)
	}
	return svc, token
}

func TestServerBuilds(t *testing.T) {
	svc, _ := setup(t)
	if NewServer(svc) == nil {
		t.Fatal("nil server")
	}
}

func TestPutReportAuth(t *testing.T) {
	svc, token := setup(t)
	a := NewAdapter(svc)
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.putReport(reportArgs{Credential: "wrong", Session: ses.ID, Kind: "progress", Body: "x"}); err == nil {
		t.Fatal("bad credential must fail")
	}
	if _, err := a.putReport(reportArgs{Credential: token, Session: ses.ID, Kind: "bogus"}); err == nil {
		t.Fatal("bad kind must fail")
	}
	ctx, err := svc.GetContext("demo", "TRK-DEMO-0002")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.putReport(reportArgs{Credential: "wrong", Session: ses.ID, Kind: "progress", Body: "half", Project: "demo"}); err == nil {
		t.Fatal("bad credential must fail")
	}
	if _, err := a.putReport(reportArgs{Credential: token, Session: ses.ID, Kind: "progress", Body: "half", Project: "demo"}); err == nil {
		t.Fatal("missing context must fail")
	}
	rep, err := a.putReport(reportArgs{Credential: token, Session: ses.ID, Kind: "progress", Body: "half", Context: ctx.Snapshot.ID, Project: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Kind != "progress" {
		t.Fatalf("rep = %+v", rep)
	}
}
