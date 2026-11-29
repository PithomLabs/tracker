package service

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

// transitiveFixture builds an approved baseline from doc and wires the
// given dependencies through owner-accepted + approved amendments.
func transitiveFixture(t *testing.T, doc string, wires [][2]string) *Service {
	t.Helper()
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", doc)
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
	for _, w := range wires {
		wireDep(t, svc, w[0], w[1])
		latest, err := svc.LatestBaseline("demo", false)
		if err != nil {
			t.Fatal(err)
		}
		if err := svc.ApproveBaseline("demo", latest.Version, approveGrant(svc, "demo", latest.Version)); err != nil {
			t.Fatal(err)
		}
	}
	return svc
}

func amendCriteria(t *testing.T, svc *Service, task string, criteria []string) {
	t.Helper()
	ses, err := svc.RegisterSession("a", "demo", task, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", task)
	q := ""
	for i, c := range criteria {
		if i > 0 {
			q += ","
		}
		q += `"` + c + `"`
	}
	prop, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: "scope-proposal", Body: "tighten", ContextID: ctx,
		Amendment: []byte(`{"kind":"criteria","task":"` + task + `","criteria":[` + q + `]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", prop.ID, "accept", "yes", resolveGrant(svc, "demo", prop.ID, "accept", "yes")); err != nil {
		t.Fatal(err)
	}
}

func staleSet(t *testing.T, svc *Service) map[string][]string {
	t.Helper()
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for i := range a.Items {
		out[a.Items[i].ItemID] = a.Items[i].Stale
	}
	return out
}

// A -> B -> C: amending the tail criteria stales head and middle but
// not the unrelated task. Covers prompt5 §5 F-05 chain case.
func TestTransitiveStaleChain(t *testing.T) {
	doc := "# Plan\n\n## Task A\n\n- Role: task\nBody A.\n\n## Task B\n\n- Role: task\nBody B.\n\n## Task C\n\n- Role: task\nBody C.\n\n## Task U\n\n- Role: task\nBody U.\n"
	A, B, C, U := "TRK-DEMO-0002", "TRK-DEMO-0003", "TRK-DEMO-0004", "TRK-DEMO-0005"
	svc := transitiveFixture(t, doc, [][2]string{{A, B}, {B, C}})
	mine := map[string]string{}
	for _, task := range []string{A, B, C, U} {
		ses, err := svc.RegisterSession("a", "demo", task, "")
		if err != nil {
			t.Fatal(err)
		}
		ctx := mustContext(t, svc, "demo", task)
		rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
			Kind: domain.ReportProgress, Body: "work", ContextID: ctx})
		if err != nil {
			t.Fatal(err)
		}
		mine[task] = rep.ID
	}
	fresh := staleSet(t, svc)
	for _, task := range []string{A, B, C, U} {
		for _, id := range fresh[task] {
			if id == mine[task] {
				t.Fatalf("%s progress report stale before amendment", task)
			}
		}
	}
	amendCriteria(t, svc, C, []string{"Acceptance: C done well."})
	staled := staleSet(t, svc)
	has := func(task string) bool {
		for _, id := range staled[task] {
			if id == mine[task] {
				return true
			}
		}
		return false
	}
	if !has(A) || !has(B) || !has(C) {
		t.Fatalf("chain progress reports must stale head+middle+tail: %v", staled)
	}
	if has(U) {
		t.Fatalf("unrelated progress report must stay fresh: %v", staled[U])
	}
}

// Diamond: D -> {B, C}, B -> A, C -> A. Amending shared root A stales
// every dependent exactly once; unrelated task stays fresh.
func TestTransitiveStaleDiamond(t *testing.T) {
	doc := "# Plan\n\n## Task A\n\n- Role: task\nBody A.\n\n## Task B\n\n- Role: task\nBody B.\n\n## Task C\n\n- Role: task\nBody C.\n\n## Task D\n\n- Role: task\nBody D.\n\n## Task U\n\n- Role: task\nBody U.\n"
	A, B, C, D, U := "TRK-DEMO-0002", "TRK-DEMO-0003", "TRK-DEMO-0004", "TRK-DEMO-0005", "TRK-DEMO-0006"
	svc := transitiveFixture(t, doc, [][2]string{{B, A}, {C, A}, {D, B}, {D, C}})
	mine := map[string]string{}
	for _, task := range []string{A, B, C, D, U} {
		ses, err := svc.RegisterSession("a", "demo", task, "")
		if err != nil {
			t.Fatal(err)
		}
		ctx := mustContext(t, svc, "demo", task)
		rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
			Kind: domain.ReportProgress, Body: "work", ContextID: ctx})
		if err != nil {
			t.Fatal(err)
		}
		mine[task] = rep.ID
	}
	amendCriteria(t, svc, A, []string{"Acceptance: A done well."})
	staled := staleSet(t, svc)
	has := func(task string) bool {
		for _, id := range staled[task] {
			if id == mine[task] {
				return true
			}
		}
		return false
	}
	for _, task := range []string{A, B, C, D} {
		if !has(task) {
			t.Fatalf("%s progress report must stale: %v", task, staled)
		}
	}
	if has(U) {
		t.Fatalf("unrelated progress report must stay fresh: %v", staled[U])
	}
}

// Deep linear chain (10 tasks): tail amendment stales the head.
// Performance sanity: the full assess must complete (bounded BFS).
func TestTransitiveStaleDeepChain(t *testing.T) {
	doc := "# Plan\n"
	for i := 0; i < 10; i++ {
		doc += "\n## Task N" + string(rune('0'+i)) + "\n\n- Role: task\nBody.\n"
	}
	var wires [][2]string
	for i := 0; i < 9; i++ {
		head := "TRK-DEMO-000" + string(rune('0'+i+2))
		tail := "TRK-DEMO-000" + string(rune('0'+i+3))
		if i+2 >= 10 {
			head = "TRK-DEMO-001" + string(rune('0'+i+2-10))
		}
		if i+3 >= 10 {
			tail = "TRK-DEMO-001" + string(rune('0'+i+3-10))
		}
		wires = append(wires, [2]string{head, tail})
	}
	svc := transitiveFixture(t, doc, wires)
	head, tail := "TRK-DEMO-0002", "TRK-DEMO-0011"
	ses, err := svc.RegisterSession("a", "demo", head, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", head)
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: domain.ReportProgress, Body: "work", ContextID: ctx})
	if err != nil {
		t.Fatal(err)
	}
	amendCriteria(t, svc, tail, []string{"Acceptance: tail done well."})
	staled := staleSet(t, svc)
	found := false
	for _, id := range staled[head] {
		if id == rep.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("deep head progress report must stale: %v", staled[head])
	}
}

// Oversized closures fail explicitly instead of truncating silently.
func TestDepClosureBound(t *testing.T) {
	var items []domain.RoadmapItem
	for i := 0; i < 1100; i++ {
		id := "T" + string(rune(i))
		items = append(items, domain.RoadmapItem{ID: id})
	}
	// Wire linear chain T0 -> T1 -> ... (dep = next).
	for i := 0; i+1 < len(items); i++ {
		items[i].DependsOn = []string{items[i+1].ID}
	}
	if _, err := depClosure(items, items[0].ID); err == nil {
		t.Fatal("1100-deep closure must exceed the bound")
	}
	if _, err := depClosure(items[:100], items[0].ID); err != nil {
		t.Fatalf("100-deep closure must pass: %v", err)
	}
}
