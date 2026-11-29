package service

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func queueFixture(t *testing.T) (*Service, string) {
	t.Helper()
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task A\n\n- Role: task\nDo A.\n\n- Acceptance: A done.\n\n## Task B\n\n- Role: task\nDo B.\n\n## Task C\n\n- Role: task\nDo C.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	setupPolicy(t, svc)
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	return svc, root
}

func bucketOf(t *testing.T, q *QueueResult, id string) QueueEntry {
	t.Helper()
	for _, e := range q.Entries {
		if e.ID == id {
			return e
		}
	}
	t.Fatalf("missing %s in %+v", id, q)
	return QueueEntry{}
}

func TestQueueUnapprovedExcluded(t *testing.T) {
	svc, _ := queueFixture(t)
	q, err := svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Entries) != 0 || q.Reason == "" {
		t.Fatalf("unapproved must yield empty queue with reason: %+v", q)
	}
}

func TestQueueLifecycle(t *testing.T) {
	svc, _ := queueFixture(t)
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	A, B, C := "TRK-DEMO-0002", "TRK-DEMO-0003", "TRK-DEMO-0004"
	// Wire B -> A, C -> B through owner-approved amendments.
	ses, _ := svc.RegisterSession("a", "demo", B, "")
	ctx := mustContext(t, svc, "demo", B)
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportScope,
		Body: "wire deps", ContextID: ctx,
		Amendment: json.RawMessage(`{"kind":"depends","task":"` + B + `","depends":["` + A + `"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", rep.ID, "accept", "yes", resolveGrant(svc, "demo", rep.ID, "accept", "yes")); err != nil {
		t.Fatal(err)
	}
	ses2, _ := svc.RegisterSession("a", "demo", C, "")
	ctx2 := mustContext(t, svc, "demo", C)
	rep2, err := svc.PutReport(ReportInput{Project: "demo", Session: ses2.ID, Kind: domain.ReportScope,
		Body: "wire deps", ContextID: ctx2,
		Amendment: json.RawMessage(`{"kind":"depends","task":"` + C + `","depends":["` + B + `"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", rep2.ID, "accept", "yes", resolveGrant(svc, "demo", rep2.ID, "accept", "yes")); err != nil {
		t.Fatal(err)
	}
	// Amendments materialize v2/v3 (proposed); approve the latest.
	latest, err := svc.LatestBaseline("demo", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", latest.Version, approveGrant(svc, "demo", latest.Version)); err != nil {
		t.Fatal(err)
	}
	q, err := svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if got := bucketOf(t, q, A); got.Bucket != BucketReady {
		t.Fatalf("A = %+v", got)
	}
	if got := bucketOf(t, q, B); got.Bucket != BucketWaiting || len(got.Blocking) != 1 || got.Blocking[0] != A {
		t.Fatalf("B = %+v", got)
	}
	if got := bucketOf(t, q, C); got.Bucket != BucketWaiting {
		t.Fatalf("C = %+v", got)
	}
	// Complete + claim + accept A WITHOUT independent verification:
	// A lands accepted, but B still waits -- acceptance alone never
	// unblocks (F-02). C still waits on B's acceptance.
	sesA, _ := svc.RegisterSession("a", "demo", A, "")
	ctxA := mustContext(t, svc, "demo", A)
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: sesA.ID, Kind: domain.ReportFiles, Files: []string{"a.go"}, ContextID: ctxA}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: sesA.ID, Kind: domain.ReportTests,
		Test: &domain.TestEvidence{Command: "t", ExitCode: 0}, ContextID: ctxA}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Assess("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptItem("demo", A, "good", acceptGrant(svc, "demo", A, "good")); err != nil {
		t.Fatal(err)
	}
	q, err = svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if got := bucketOf(t, q, A); got.Bucket != BucketAccepted {
		t.Fatalf("A = %+v", got)
	}
	if got := bucketOf(t, q, B); got.Bucket != BucketWaiting {
		t.Fatalf("B = %+v", got)
	} else {
		found := false
		for _, r := range bucketOf(t, q, B).Reasons {
			if strings.Contains(r, "waiting on prerequisite verification: "+A) {
				found = true
			}
		}
		if !found {
			t.Fatalf("B reasons = %+v", bucketOf(t, q, B))
		}
	}
	if got := bucketOf(t, q, C); got.Bucket != BucketWaiting || got.Blocking[0] != B {
		t.Fatalf("C = %+v", got)
	}
	// Blocker on B pins it back to waiting with reason.
	sesB, _ := svc.RegisterSession("a", "demo", B, "")
	ctxB := mustContext(t, svc, "demo", B)
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: sesB.ID, Kind: domain.ReportBlockers, Body: "stuck", ContextID: ctxB}); err != nil {
		t.Fatal(err)
	}
	q, err = svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if got := bucketOf(t, q, B); got.Bucket != BucketWaiting || len(got.Blockers) != 1 {
		t.Fatalf("B = %+v", got)
	}
	// Determinism: identical ledger state, identical bytes.
	raw1, _ := json.Marshal(q)
	q2, err := svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	raw2, _ := json.Marshal(q2)
	if string(raw1) != string(raw2) {
		t.Fatal("queue must be deterministic")
	}
}

// TestQueueRequiresVerifiedPlusAccepted is prompt5 §3 case 8: a
// prerequisite unblocks dependents only when independently verified
// AND explicitly accepted. Acceptance without verification leaves the
// dependent waiting; verification arriving later (same acceptance)
// releases it.
func TestQueueRequiresVerifiedPlusAccepted(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	mkGit(t, repo)
	writeFile(t, filepath.Join(repo, "road.md"), "# Plan\n\n## Task A\n\n- Role: task\nDo A.\n\n## Task B\n\n- Role: task\nDo B.\n")
	gitCommit(t, repo)
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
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
	A, B := "TRK-DEMO-0002", "TRK-DEMO-0003"
	wireDep(t, svc, B, A)
	latest, _ := svc.LatestBaseline("demo", false)
	if err := svc.ApproveBaseline("demo", latest.Version, approveGrant(svc, "demo", latest.Version)); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(repo, "a.go"), "package a\n")
	claimFiles(t, svc, A, "a.go")
	if _, err := svc.Assess("demo"); err != nil {
		t.Fatal(err)
	}
	// Accepted but unverified (no coverage yet): B waits on verification.
	if err := svc.AcceptItem("demo", A, "early", acceptGrant(svc, "demo", A, "early")); err != nil {
		t.Fatal(err)
	}
	q, err := svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if got := bucketOf(t, q, B); got.Bucket != BucketWaiting {
		t.Fatalf("B = %+v", got)
	}
	// Owner approves coverage; fresh report verifies A; B releases on
	// the standing acceptance (no re-accept needed).
	coverAmend(t, svc, A, "echo", []string{A})
	claimFiles(t, svc, A, "a.go")
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range a.Items {
		if it.ItemID == A && it.Status != domain.StatusVerified {
			t.Fatalf("A = %+v", it)
		}
	}
	q, err = svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if got := bucketOf(t, q, B); got.Bucket != BucketReady {
		t.Fatalf("B = %+v", got)
	}
}
