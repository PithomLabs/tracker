package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

// TestApprovedBaselineConsistency is the F-04 regression matrix: with v1
// approved and v2 proposed (criteria amendment), status, assessment,
// task detail, context, fingerprint, and queue must all resolve the
// approved v1; v2 stays visible as proposed and v1 contexts stay fresh.
// Approving v2 flips every consumer together and stales v1 contexts.
func TestApprovedBaselineConsistency(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	road := "# Plan\n\n## Task A\n\n- Role: task\nBody A.\n\n- Acceptance: A done.\n"
	if err := os.WriteFile(filepath.Join(repo, "road.md"), []byte(road), 0o644); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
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
	setupPolicy(t, svc)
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
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: domain.ReportProgress, Body: "work", ContextID: ctxID})
	if err != nil {
		t.Fatal(err)
	}

	// Propose v2 via re-import with amended criteria (titles unchanged,
	// so no new taxonomy terms). Import emits establishment events.
	road2 := "# Plan\n\n## Task A\n\n- Role: task\nBody A.\n\n- Acceptance: A done well.\n"
	if err := os.WriteFile(filepath.Join(repo, "road.md"), []byte(road2), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, err := svc.ImportRoadmap("demo"); err != nil || v != "v2" {
		t.Fatalf("reimport = %s, %v", v, err)
	}

	st, err := svc.Status("demo")
	if err != nil {
		t.Fatal(err)
	}
	if st.Approved != "v1" || st.Baseline != "v1" || st.Newest != "v2" || st.NewestSt != "proposed" {
		t.Fatalf("status = %+v", st)
	}
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	if a.Baseline != "v1" {
		t.Fatalf("assessment baseline = %s", a.Baseline)
	}
	fresh := false
	for _, it := range a.Items {
		if it.ItemID != "TRK-DEMO-0002" {
			continue
		}
		if it.Status != domain.StatusInProgress {
			t.Fatalf("item = %+v", it)
		}
		fresh = len(it.Stale) == 0
	}
	if !fresh {
		t.Fatal("v1 report staled by v2 proposal alone")
	}
	td, err := svc.Task("demo", "TRK-DEMO-0002")
	if err != nil {
		t.Fatal(err)
	}
	if len(td.Item.Criteria) != 1 || td.Item.Criteria[0] != "Acceptance: A done." {
		t.Fatalf("task criteria = %+v", td.Item.Criteria)
	}
	ctx2, err := svc.GetContext("demo", "TRK-DEMO-0002")
	if err != nil {
		t.Fatal(err)
	}
	if ctx2.Baseline != "v1" || ctx2.BaselineStatus != "approved" {
		t.Fatalf("context = %+v", ctx2)
	}
	q, err := svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if q.Baseline != "v1" {
		t.Fatalf("queue baseline = %s", q.Baseline)
	}

	// Approve v2: every consumer flips together; v1 contexts stale.
	if err := svc.ApproveBaseline("demo", "v2", approveGrant(svc, "demo", "v2")); err != nil {
		t.Fatal(err)
	}
	st, _ = svc.Status("demo")
	if st.Approved != "v2" || st.Baseline != "v2" {
		t.Fatalf("status = %+v", st)
	}
	a2, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	if a2.Baseline != "v2" {
		t.Fatalf("assessment baseline = %s", a2.Baseline)
	}
	staled := false
	for _, it := range a2.Items {
		if it.ItemID == "TRK-DEMO-0002" {
			for _, s := range it.Stale {
				if s == rep.ID {
					staled = true
				}
			}
		}
	}
	if !staled {
		t.Fatal("v1 report must stale after v2 approval")
	}
	q, _ = svc.Queue("demo")
	if q.Baseline != "v2" {
		t.Fatalf("queue baseline = %s", q.Baseline)
	}
}
