package service

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func TestStatusTaskTimeline(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody text here.\n\n- Acceptance: done.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	setupPolicy(t, svc)
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	st, err := svc.Status("demo")
	if err != nil {
		t.Fatal(err)
	}
	if st.Setup != "imported" || st.Baseline != "" || st.Newest != "v1" || st.NewestSt != "proposed" || st.Taxonomy == "" || st.Seq == 0 {
		t.Fatalf("status = %+v", st)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	st, _ = svc.Status("demo")
	if st.Setup != "approved" || st.Baseline != "v1" || st.Approved != "v1" || st.Newest != "v1" {
		t.Fatalf("status = %+v", st)
	}
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportProgress, Body: "half", ContextID: ctx}); err != nil {
		t.Fatal(err)
	}
	d, err := svc.Task("demo", "TRK-DEMO-0002")
	if err != nil {
		t.Fatal(err)
	}
	if d.Item.Title != "Task One" || len(d.Reports) != 1 || len(d.Snapshots) != 1 {
		t.Fatalf("detail = %+v", d)
	}
	if _, err := svc.Task("demo", "TRK-DEMO-NOPE"); err == nil {
		t.Fatal("unknown task must fail")
	}
	tl, err := svc.Timeline("demo", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(tl) == 0 || len(tl) > 30 {
		t.Fatalf("timeline len = %d", len(tl))
	}
	for i := 1; i < len(tl); i++ {
		if tl[i-1].Seq < tl[i].Seq {
			t.Fatal("timeline must be newest-first")
		}
	}
	dec, err := svc.Timeline("demo", "decisions", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range dec {
		switch e.Type {
		case "BaselineApproved", "BaselineRejected", "ScopeChangeApproved", "ScopeChangeRejected", "ScopeChangeDeferred", "WorkAccepted", "WorkRejected":
		default:
			t.Fatalf("non-decision in decisions feed: %s", e.Type)
		}
	}
	found := false
	for _, e := range dec {
		if e.Type == "BaselineApproved" {
			found = true
		}
	}
	if !found {
		t.Fatal("approval missing from decisions feed")
	}
	capped, err := svc.Timeline("demo", "", 2)
	if err != nil || len(capped) != 2 {
		t.Fatalf("capped = %d, %v", len(capped), err)
	}
}
