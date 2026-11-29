package service

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

func TestStaleAfterAmendment(t *testing.T) {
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
	snap := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportFiles, Files: []string{"x.go"}, ContextID: snap}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportTests, Body: "", Test: &domain.TestEvidence{Command: "t", ExitCode: 0}, ContextID: snap, Key: ""}); err != nil {
		t.Fatal(err)
	}
	// Normal activity (non-advancing events) must NOT stale the context.
	l, err := svc.ledgerFor("demo")
	if err != nil {
		t.Fatal(err)
	}
	for _, typ := range []ledger.EventType{ledger.AgentProgressSubmitted, ledger.ObservationRecorded, ledger.AssessmentCreated} {
		if _, err := l.Append(ledger.Input{ProjectID: "demo", EventType: typ, Actor: ledger.ActorTracker}); err != nil {
			t.Fatal(err)
		}
	}
	a1, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(a1.Items) != 1 {
		t.Fatalf("only the task is assessed, not the structural root: %+v", a1.Items)
	}
	if a1.Items[0].Status != domain.StatusImplementedUnverified || len(a1.Items[0].Stale) != 0 {
		t.Fatalf("normal activity must not stale: %+v", a1.Items[0])
	}
	// An approved criteria amendment DOES stale reports under the old context.
	if _, err := l.Append(ledger.Input{
		ProjectID: "demo", EventType: ledger.CriteriaAmended, Actor: ledger.ActorOwner,
		TaskID:  "TRK-DEMO-0002",
		Payload: ledger.CriteriaAmendedPayload{Task: "TRK-DEMO-0002", Criteria: []string{"Acceptance: done well."}},
	}); err != nil {
		t.Fatal(err)
	}
	a2, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(a2.Items) != 1 {
		t.Fatalf("only the task is assessed: %+v", a2.Items)
	}
	got := a2.Items[0]
	if len(got.Stale) != 2 {
		t.Fatalf("expected 2 stale reports, got %+v", got)
	}
	if got.Status == domain.StatusVerified {
		t.Fatalf("stale evidence must not verify: %+v", got)
	}
	// History intact: original report bytes unchanged.
	reps, err := svc.Reports("demo", ses.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(reps) != 2 || reps[0].ContextSnapshotID != snap {
		t.Fatalf("history rewritten: %+v", reps)
	}
}
