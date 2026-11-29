package service

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func TestRegisterIdempotent(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	a, err := svc.RegisterSession("agent1", "demo", "TRK-DEMO-0002", "k1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.RegisterSession("agent1", "demo", "TRK-DEMO-0002", "k1")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatalf("key must be idempotent: %s vs %s", a.ID, b.ID)
	}
	if _, err := svc.RegisterSession("agent1", "demo", "TRK-DEMO-NOPE", ""); err == nil {
		t.Fatal("unknown task must fail")
	}
}

func TestPutReportValidation(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctxID := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: "ses-missing", Kind: domain.ReportPlan, Body: "x", ContextID: ctxID, Key: ""}); err == nil {
		t.Fatal("unknown session must fail")
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: "bogus", Body: "x", ContextID: ctxID, Key: ""}); err == nil {
		t.Fatal("bad kind must fail")
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportPlan, Body: "x", ContextID: "", Key: ""}); err == nil {
		t.Fatal("missing context must fail")
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportPlan, Body: "x", ContextID: "ctx-nope", Key: ""}); err == nil {
		t.Fatal("unknown context must fail")
	}
	r1, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportPlan, Body: "step 1", ContextID: ctxID, Key: ""})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportTests, Body: "", Test: &domain.TestEvidence{Command: "go test ./...", ExitCode: 0}, ContextID: ctxID, Key: ""})
	if err != nil {
		t.Fatal(err)
	}
	if r1.ID == r2.ID {
		t.Fatal("report IDs must differ")
	}
	got, err := svc.Reports("demo", ses.ID)
	if err != nil || len(got) != 2 {
		t.Fatalf("reports = %v, %v", got, err)
	}
}
