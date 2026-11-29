package reconcile

import (
	"testing"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
)

func mkItem(id string) domain.RoadmapItem {
	return domain.RoadmapItem{ID: id, Title: id, Kind: "section"}
}

func rep(id, kind, body string, files []string, test *domain.TestEvidence) domain.Report {
	return domain.Report{ID: id, Session: "s", Kind: kind, Body: body, Files: files, Test: test, CreatedAt: time.Now().UTC()}
}

func TestStatuses(t *testing.T) {
	now := time.Now().UTC()
	ind := func(task string, exit int, digest string) domain.IndependentResult {
		return domain.IndependentResult{Project: "d", Task: task, Name: "t",
			Command: []string{"go", "test"}, ExitCode: exit, At: now,
			Digest: digest, Executor: "tracker-assess"}
	}
	in := Inputs{
		Items: []domain.RoadmapItem{mkItem("A"), mkItem("B"), mkItem("C"), mkItem("D"), mkItem("E"), mkItem("F"), mkItem("G"), mkItem("H"), mkItem("I")},
		Reports: map[string][]domain.Report{
			"B": {rep("r1", domain.ReportPlan, "plan", nil, nil)},
			"C": {rep("r2", domain.ReportFiles, "", []string{"x.go"}, nil)},
			"D": {
				rep("r3", domain.ReportFiles, "", []string{"y.go"}, nil),
				rep("r4", domain.ReportTests, "", nil, &domain.TestEvidence{Command: "go test", ExitCode: 0}),
			},
			"E": {rep("r5", domain.ReportBlockers, "stuck", nil, nil)},
			"F": {rep("r6", domain.ReportScope, "expand", nil, nil)},
			"G": {
				rep("r7", domain.ReportFiles, "", []string{"g.go"}, nil),
				rep("r8", domain.ReportTests, "", nil, &domain.TestEvidence{Command: "go test", ExitCode: 0}),
			},
			"H": {rep("r9", domain.ReportFiles, "", []string{"h.go"}, nil)},
			"I": {rep("r10", domain.ReportFiles, "", []string{"i.go"}, nil)},
		},
		Changed: []string{"r:y.go", "r:g.go", "r:h.go", "r:i.go"},
		Independent: map[string][]domain.IndependentResult{
			// G: independent pass on current state -> verified.
			"G": {ind("G", 0, "sha256:cur")},
			// H: independent failure blocks despite files.
			"H": {ind("H", 1, "sha256:cur")},
			// I: passing run against a stale state verifies nothing.
			"I": {ind("I", 0, "sha256:old")},
		},
		CurrentDigest: "sha256:cur",
		Now:           now,
	}
	got := map[string]domain.ItemAssessment{}
	for _, v := range Reconcile(in) {
		got[v.ItemID] = v
	}
	want := map[string]string{
		"A": domain.StatusNotStarted, "B": domain.StatusInProgress,
		"C": domain.StatusImplementedUnverified, "D": domain.StatusImplementedUnverified,
		"E": domain.StatusBlocked, "F": domain.StatusDeviationReview,
		"G": domain.StatusVerified, "H": domain.StatusImplementedUnverified,
		"I": domain.StatusImplementedUnverified,
	}
	for id, status := range want {
		if got[id].Status != status {
			t.Fatalf("%s = %s, want %s (%+v)", id, got[id].Status, status, got[id])
		}
	}
	if got["G"].VerifiedAt == nil || got["G"].ImplAt == nil {
		t.Fatal("verified item needs timestamps")
	}
	if len(got["G"].Evidence) == 0 {
		t.Fatal("verified item needs evidence refs")
	}
	// Agent claims alone (D) must name the verification gap, not verify.
	found := false
	for _, g := range got["D"].Gaps {
		if g == "no Tracker validation covers this task" {
			found = true
		}
	}
	if !found {
		t.Fatalf("D gaps = %v", got["D"].Gaps)
	}
}

func TestCompletionAloneUnverified(t *testing.T) {
	in := Inputs{
		Items:   []domain.RoadmapItem{mkItem("A")},
		Reports: map[string][]domain.Report{"A": {rep("r1", domain.ReportCompletion, "done!", nil, nil)}},
		Now:     time.Now().UTC(),
	}
	v := Reconcile(in)[0]
	if v.Status != domain.StatusImplementedUnverified {
		t.Fatalf("status = %s", v.Status)
	}
}

func TestUnmapped(t *testing.T) {
	changed := []string{"r:a.go", "r:b.go"}
	reps := map[string][]domain.Report{"T": {rep("r1", domain.ReportFiles, "", []string{"a.go"}, nil)}}
	un := Unmapped(changed, reps)
	if len(un) != 1 || un[0] != "r:b.go" {
		t.Fatalf("unmapped = %v", un)
	}
}

func TestBundle(t *testing.T) {
	v := ReconcileBundle(Bundle{
		Items:   []domain.RoadmapItem{mkItem("A")},
		Reports: map[string][]domain.Report{"A": {rep("r1", domain.ReportPlan, "p", nil, nil)}},
	}, time.Now().UTC())
	if len(v) != 1 || v[0].Status != domain.StatusInProgress {
		t.Fatalf("bundle verdict = %+v", v)
	}
}
