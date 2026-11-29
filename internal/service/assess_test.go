package service

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
)

func TestAssessFlow(t *testing.T) {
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
	os.WriteFile(repo+"/road.md", []byte("# Plan\n\n## Task One\n\n- Role: task\nBody.\n\n## Task Two\n\n- Role: task\nBody.\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	// The independent command below is deliberately trivial: this test
	// proves the verification MECHANISM (independent pass + approved
	// coverage + digest binding). Which commands actually validate a
	// task is the owner's explicit coverage decision, not the agent's.
	p := projectWithRepo("demo", repo)
	p.TestCommands = []domain.TestCommand{{Name: "echo", Argv: []string{"echo", "ok"}}}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	if err := svc.Store.WriteFile("plans/policy/v1.0.0.md", []byte("# Policy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(repo+"/work.txt", []byte("wip\n"), 0o644)
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctxID := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportFiles, Files: []string{"work.txt"}, ContextID: ctxID}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportTests, Body: "", Test: &domain.TestEvidence{Command: "go test", ExitCode: 0}, ContextID: ctxID, Key: ""}); err != nil {
		t.Fatal(err)
	}
	// Agent files + agent exit-0 claims, but no approved coverage maps
	// the independent run to this task: implemented-unverified, never
	// verified, with the exact gap named.
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	status := map[string]string{}
	for _, it := range a.Items {
		status[it.ItemID] = it.Status
	}
	if status["TRK-DEMO-0002"] != domain.StatusImplementedUnverified {
		t.Fatalf("claims-only statuses = %v", status)
	}
	found := false
	for _, it := range a.Items {
		if it.ItemID != "TRK-DEMO-0002" {
			continue
		}
		for _, g := range it.Gaps {
			if g == "no Tracker validation covers this task" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("coverage gap missing: %+v", a.Items)
	}
	// Owner approves coverage (propose -> resolve accept -> approve v2),
	// then the agent re-reports under a fresh context: the passing
	// independent run on the current worktree state verifies the task.
	prop, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: "scope-proposal",
		Body: "cover one", ContextID: ctxID,
		Amendment: []byte(`{"kind":"coverage","command":"echo","tasks":["TRK-DEMO-0002"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.ResolveProposal("demo", prop.ID, "accept", "yes", resolveGrant(svc, "demo", prop.ID, "accept", "yes"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != "v2" {
		t.Fatalf("resolution = %+v", res)
	}
	if err := svc.ApproveBaseline("demo", "v2", approveGrant(svc, "demo", "v2")); err != nil {
		t.Fatal(err)
	}
	ses2, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx2 := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses2.ID, Kind: domain.ReportFiles, Files: []string{"work.txt"}, ContextID: ctx2}); err != nil {
		t.Fatal(err)
	}
	a, err = svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	status = map[string]string{}
	for _, it := range a.Items {
		status[it.ItemID] = it.Status
	}
	if a.Baseline != "v2" || status["TRK-DEMO-0002"] != domain.StatusVerified {
		t.Fatalf("covered statuses = %v baseline %s", status, a.Baseline)
	}
	if status["TRK-DEMO-0003"] != domain.StatusNotStarted {
		t.Fatalf("statuses = %v", status)
	}
	if len(a.Evidence) == 0 {
		t.Fatal("expected evidence")
	}
	if len(a.Unmapped) != 0 {
		t.Fatalf("unmapped = %v (work.txt was claimed)", a.Unmapped)
	}
	if err := svc.AcceptItem("demo", "TRK-DEMO-0002", "looks good", acceptGrant(svc, "demo", "TRK-DEMO-0002", "looks good")); err != nil {
		t.Fatal(err)
	}
	a2, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range a2.Items {
		if it.ItemID == "TRK-DEMO-0002" && it.AcceptedAt == nil {
			t.Fatal("accepted_at must be set after AcceptItem")
		}
	}
	if err := svc.AcceptItem("demo", "TRK-DEMO-NOPE", "x", acceptGrant(svc, "demo", "TRK-DEMO-NOPE", "x")); err == nil {
		t.Fatal("accept unknown task must fail")
	}
	got, err := svc.GetAssessment("demo", "TRK-DEMO-0002")
	if err != nil || len(got.Items) != 1 {
		t.Fatalf("narrowed = %+v, %v", got, err)
	}
}

func TestLatestAssessmentSameSecond(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	// Same-second IDs whose names sort anti-chronologically: the older
	// file sorts last. Latest must follow CreatedAt, not the name.
	older := domain.Assessment{ID: "asm-demo-20260102-030405-ff", Project: "demo",
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	newer := domain.Assessment{ID: "asm-demo-20260102-030405-00", Project: "demo",
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 100, time.UTC)}
	if err := svc.Store.WriteJSON("plans/assessments/demo/"+older.ID+".json", older); err != nil {
		t.Fatal(err)
	}
	if err := svc.Store.WriteJSON("plans/assessments/demo/"+newer.ID+".json", newer); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetAssessment("demo", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != newer.ID {
		t.Fatalf("latest = %s, want %s", got.ID, newer.ID)
	}
}
