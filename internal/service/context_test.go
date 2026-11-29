package service

import (
	"os"
	"os/exec"
	"testing"
)

func setupPolicy(t *testing.T, svc *Service) {
	t.Helper()
	if err := svc.Store.WriteFile("plans/policy/v1.0.0.md", []byte("# Policy\n\nBe good.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGetContext(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n\n- Acceptance: done.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	setupPolicy(t, svc)
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	ctx, err := svc.GetContext("demo", "TRK-DEMO-0002")
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Item.Title != "Task One" || len(ctx.Item.Criteria) != 1 {
		t.Fatalf("ctx = %+v", ctx.Item)
	}
	if ctx.BaselineStatus != "approved" || len(ctx.ScopeBoundaries) == 0 {
		t.Fatalf("ctx = %+v", ctx)
	}
	if ctx.Snapshot == nil || ctx.Snapshot.ID == "" || ctx.Snapshot.Fingerprint == "" {
		t.Fatalf("snapshot missing: %+v", ctx.Snapshot)
	}
	if ctx.Snapshot.Task != "TRK-DEMO-0002" || ctx.Snapshot.Baseline != "v1" {
		t.Fatalf("snapshot = %+v", ctx.Snapshot)
	}
	stored, err := svc.GetSnapshot(ctx.Snapshot.ID)
	if err != nil || stored.Fingerprint != ctx.Snapshot.Fingerprint {
		t.Fatalf("snapshot not persisted: %+v %v", stored, err)
	}
	if _, err := svc.GetContext("demo", "TRK-DEMO-NOPE"); err == nil {
		t.Fatal("unknown task must fail")
	}
}

func TestGetPromptIdempotentAndDrift(t *testing.T) {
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

	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	setupPolicy(t, svc)
	writeProj(t, svc, "demo", repo)
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	snap1 := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	p1, err := svc.GetPrompt("demo", "TRK-DEMO-0002", snap1)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := svc.GetPrompt("demo", "TRK-DEMO-0002", snap1)
	if err != nil {
		t.Fatal(err)
	}
	if p1.ID != p2.ID || p1.Body != p2.Body {
		t.Fatal("identical snapshot must return the identical prompt")
	}
	if !svc.Store.Exists("plans/prompts/" + p1.ID + ".md") {
		t.Fatal("prompt markdown not persisted")
	}
	if _, err := svc.GetPrompt("demo", "TRK-DEMO-0002", "ctx-nope"); err == nil {
		t.Fatal("unknown snapshot must fail")
	}
	os.WriteFile(repo+"/road.md", []byte("# Plan\n\n## Task One\n\n- Role: task\nBody changed.\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "two")
	snap2 := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	p3, err := svc.GetPrompt("demo", "TRK-DEMO-0002", snap2)
	if err != nil {
		t.Fatal(err)
	}
	if p3.ID == p1.ID {
		t.Fatal("repo drift must yield a new prompt")
	}
	if _, err := svc.GetPromptByID(p1.ID); err != nil {
		t.Fatal(err)
	}
}

func writeProj(t *testing.T, svc *Service, name, repo string) {
	t.Helper()
	p := projectWithRepo(name, repo)
	if err := svc.Store.WriteJSON("plans/projects/"+name+".json", p); err != nil {
		t.Fatal(err)
	}
}
