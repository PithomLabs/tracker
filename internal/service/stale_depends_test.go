package service

import (
	"encoding/json"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

// TestDownstreamStaleAfterAmendment proves dependency-aware staleness: an
// approved amendment stales reports on the amended task AND on downstream
// dependents, while unrelated tasks and all history stay intact.
func TestDownstreamStaleAfterAmendment(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task A\n\n- Role: task\nBody A.\n\n- Acceptance: A done.\n\n## Task B\n\n- Role: task\nBody B.\n\n## Task C\n\n- Role: task\nBody C.\n")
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
	A, B, C := "TRK-DEMO-0002", "TRK-DEMO-0003", "TRK-DEMO-0004"
	wire := func(task, dep string) {
		t.Helper()
		ses, err := svc.RegisterSession("a", "demo", task, "")
		if err != nil {
			t.Fatal(err)
		}
		ctx := mustContext(t, svc, "demo", task)
		rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportScope,
			Body: "wire", ContextID: ctx,
			Amendment: json.RawMessage(`{"kind":"depends","task":"` + task + `","depends":["` + dep + `"]}`)})
		if err != nil {
			t.Fatal(err)
		}
		res, err := svc.ResolveProposal("demo", rep.ID, "accept", "yes", resolveGrant(svc, "demo", rep.ID, "accept", "yes"))
		if err != nil {
			t.Fatal(err)
		}
		// Accepted wiring materializes a proposed baseline; approve it so
		// the dependency takes effect in operational scope (F-04).
		if err := svc.ApproveBaseline("demo", res.Version, approveGrant(svc, "demo", res.Version)); err != nil {
			t.Fatal(err)
		}
	}
	wire(B, A)
	wire(C, B)
	report := func(task, kind string) string {
		t.Helper()
		ses, err := svc.RegisterSession("a", "demo", task, "")
		if err != nil {
			t.Fatal(err)
		}
		ctx := mustContext(t, svc, "demo", task)
		rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: kind, Body: "work", ContextID: ctx})
		if err != nil {
			t.Fatal(err)
		}
		return rep.ID
	}
	repA := report(A, domain.ReportProgress)
	repB := report(B, domain.ReportProgress)
	repC := report(C, domain.ReportProgress)
	a1, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*domain.ItemAssessment{}
	for i := range a1.Items {
		byID[a1.Items[i].ItemID] = &a1.Items[i]
	}
	inStale := func(v *domain.ItemAssessment, id string) bool {
		for _, s := range v.Stale {
			if s == id {
				return true
			}
		}
		return false
	}
	if inStale(byID[A], repA) || inStale(byID[B], repB) || inStale(byID[C], repC) {
		t.Fatal("fresh reports must not be stale")
	}
	// Amend B's criteria through the approved flow.
	ses, _ := svc.RegisterSession("a", "demo", B, "")
	ctx := mustContext(t, svc, "demo", B)
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportScope,
		Body: "tighten", ContextID: ctx,
		Amendment: json.RawMessage(`{"kind":"criteria","task":"` + B + `","criteria":["Acceptance: B done well."]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", rep.ID, "accept", "yes", resolveGrant(svc, "demo", rep.ID, "accept", "yes")); err != nil {
		t.Fatal(err)
	}
	a2, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	byID = map[string]*domain.ItemAssessment{}
	for i := range a2.Items {
		byID[a2.Items[i].ItemID] = &a2.Items[i]
	}
	if !inStale(byID[B], repB) {
		t.Fatal("amended task reports must be stale")
	}
	if !inStale(byID[C], repC) {
		t.Fatal("downstream dependent reports must be stale")
	}
	if inStale(byID[A], repA) {
		t.Fatal("unrelated task must stay valid")
	}
}
