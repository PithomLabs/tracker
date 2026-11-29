package service

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

func TestApproveTwiceKeepsHistory(t *testing.T) {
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
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	base, err := svc.GetBaseline("demo", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if base.Status != domain.BaselineApproved || base.ApprovedAt == nil {
		t.Fatalf("status = %s", base.Status)
	}
	l, _ := svc.ledgerFor("demo")
	events, _ := l.Read()
	n := 0
	for i := range events {
		if events[i].EventType == ledger.BaselineApproved {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("approvals = %d, want 2 events", n)
	}
	if err := svc.RejectBaseline("demo", "v1", "second thoughts", rejectGrant(svc, "demo", "v1", "second thoughts")); err != nil {
		t.Fatal(err)
	}
	base, _ = svc.GetBaseline("demo", "v1")
	if base.Status != "rejected" {
		t.Fatalf("latest decision must win: %s", base.Status)
	}
}

func TestRepeatAcceptanceLatestWins(t *testing.T) {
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
	if err := svc.AcceptItem("demo", "TRK-DEMO-0002", "first", acceptGrant(svc, "demo", "TRK-DEMO-0002", "first")); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptItem("demo", "TRK-DEMO-0002", "second", acceptGrant(svc, "demo", "TRK-DEMO-0002", "second")); err != nil {
		t.Fatal(err)
	}
	acc, err := svc.acceptances("demo")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := acc["TRK-DEMO-0002"]; !ok {
		t.Fatal("acceptance missing")
	}
	l, _ := svc.ledgerFor("demo")
	events, _ := l.Read()
	n := 0
	for i := range events {
		if events[i].EventType == ledger.WorkAccepted {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("acceptances = %d, want 2", n)
	}
}

func TestReportIdempotencyKey(t *testing.T) {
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
	r1, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportProgress, Body: "half", ContextID: ctxID, Key: "rep-key-1"})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportProgress, Body: "half", ContextID: ctxID, Key: "rep-key-1"})
	if err != nil {
		t.Fatal(err)
	}
	if r1.ID != r2.ID {
		t.Fatalf("same key must return original receipt: %s vs %s", r1.ID, r2.ID)
	}
	got, err := svc.Reports("demo", ses.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("reports = %d, want 1", len(got))
	}
}
