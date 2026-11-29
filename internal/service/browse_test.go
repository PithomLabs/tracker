package service

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func TestBrowse(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n")
	svc, err := Open(root)
	if err != nil {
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
	bl, err := svc.ListBaselines("demo")
	if err != nil || len(bl) != 1 || bl[0].Items != 2 {
		t.Fatalf("baselines = %+v, %v", bl, err)
	}
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctxID := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportProgress, Body: "half", ContextID: ctxID, Key: ""}); err != nil {
		t.Fatal(err)
	}
	act, err := svc.Activity("demo")
	if err != nil || len(act) != 1 || len(act[0].Reports) != 1 {
		t.Fatalf("activity = %+v, %v", act, err)
	}
	if _, err := svc.GetPrompt("demo", "TRK-DEMO-0002", ctxID); err != nil {
		t.Fatal(err)
	}
	pm, err := svc.ListPrompts()
	if err != nil || len(pm) != 1 || pm[0].Task != "TRK-DEMO-0002" {
		t.Fatalf("prompts = %+v, %v", pm, err)
	}
}
