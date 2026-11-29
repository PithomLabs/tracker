package service

import (
	"encoding/json"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
)

func TestResolveAcceptCriteria(t *testing.T) {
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
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctxID := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	prop, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: "scope-proposal",
		Body: "tighten criteria", ContextID: ctxID,
		Amendment: []byte(`{"kind":"criteria","task":"TRK-DEMO-0002","criteria":["Acceptance: done well."]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", prop.ID, "accept", "", ownerauth.Grant{}); err == nil {
		t.Fatal("non-owner resolution must fail")
	}
	l, _ := svc.ledgerFor("demo")
	_, govBefore, _ := l.Head()
	res, err := svc.ResolveProposal("demo", prop.ID, "accept", "agreed", resolveGrant(svc, "demo", prop.ID, "accept", "agreed"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != "v2" || len(res.Applied) == 0 {
		t.Fatalf("resolution = %+v", res)
	}
	base, err := svc.GetBaseline("demo", "v2")
	if err != nil {
		t.Fatal(err)
	}
	if len(base.Items[1].Criteria) != 1 || base.Items[1].Criteria[0] != "Acceptance: done well." {
		t.Fatalf("v2 items = %+v", base.Items)
	}
	if base.Status != "proposed" {
		t.Fatalf("amended baseline must be proposed: %s", base.Status)
	}
	_, govAfter, _ := l.Head()
	if govAfter <= govBefore {
		t.Fatal("accepted amendment must advance governance revision")
	}
	if _, err := svc.ResolveProposal("demo", prop.ID, "accept", "", resolveGrant(svc, "demo", prop.ID, "accept", "")); err == nil {
		t.Fatal("double resolution must fail")
	}
}

func TestResolveRejectDeferNoop(t *testing.T) {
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
	ses, _ := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	ctxID := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	mk := func(body string) string {
		t.Helper()
		rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: "scope-proposal", Body: body, ContextID: ctxID,
			Amendment: []byte(`{"kind":"criteria","task":"TRK-DEMO-0002","criteria":["X"]}`)})
		if err != nil {
			t.Fatal(err)
		}
		return rep.ID
	}
	p1 := mk("one")
	r1, err := svc.ResolveProposal("demo", p1, "reject", "no", resolveGrant(svc, "demo", p1, "reject", "no"))
	if err != nil {
		t.Fatal(err)
	}
	if r1.Version != "" || len(r1.Applied) != 0 {
		t.Fatalf("reject must not apply: %+v", r1)
	}
	p2 := mk("two")
	r2, err := svc.ResolveProposal("demo", p2, "defer", "later", resolveGrant(svc, "demo", p2, "defer", "later"))
	if err != nil {
		t.Fatal(err)
	}
	if r2.Version != "" {
		t.Fatalf("defer must not apply: %+v", r2)
	}
	if _, err := svc.GetBaseline("demo", "v2"); err == nil {
		t.Fatal("no v2 must exist after reject/defer")
	}
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range a.Items {
		if it.ItemID == "TRK-DEMO-0002" && it.Status == domain.StatusDeviationReview {
			t.Fatalf("decided proposals must not force deviation-review: %+v", it)
		}
	}
}

func proposeForResolve(t *testing.T, svc *Service, task, amend string) string {
	t.Helper()
	ses, err := svc.RegisterSession("a", "demo", task, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := svc.GetContext("demo", task)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportScope,
		Body: "propose", ContextID: ctx.Snapshot.ID, Amendment: json.RawMessage(amend)})
	if err != nil {
		t.Fatal(err)
	}
	return rep.ID
}

func TestResolveRejectsBadGraph(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n\n## Task Two\n\n- Role: task\nBody.\n")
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
	cases := map[string]string{
		"self":      `{"kind":"depends","task":"TRK-DEMO-0002","depends":["TRK-DEMO-0002"]}`,
		"dup":       `{"kind":"depends","task":"TRK-DEMO-0002","depends":["TRK-DEMO-0003","TRK-DEMO-0003"]}`,
		"unknown":   `{"kind":"depends","task":"TRK-DEMO-0002","depends":["TRK-DEMO-0099"]}`,
		"cross":     `{"kind":"depends","task":"TRK-DEMO-0002","depends":["TRK-OTHER-0001"]}`,
		"cycle":     `{"kind":"depends","task":"TRK-DEMO-0002","depends":["TRK-DEMO-0003"]}`,
		"cycleback": `{"kind":"depends","task":"TRK-DEMO-0003","depends":["TRK-DEMO-0002"]}`,
	}
	// First establish 0002 -> 0003 so the back-edge closes a cycle.
	id := proposeForResolve(t, svc, "TRK-DEMO-0002", cases["cycle"])
	if _, err := svc.ResolveProposal("demo", id, "accept", "", resolveGrant(svc, "demo", id, "accept", "")); err != nil {
		t.Fatal(err)
	}
	for name, amend := range cases {
		if name == "cycle" {
			continue
		}
		task := "TRK-DEMO-0002"
		if name == "cycleback" {
			task = "TRK-DEMO-0003"
		}
		pid := proposeForResolve(t, svc, task, amend)
		if _, err := svc.ResolveProposal("demo", pid, "accept", "", resolveGrant(svc, "demo", pid, "accept", "")); err == nil {
			t.Fatalf("%s: bad graph accepted", name)
		}
	}
}

func TestResolveRejectLeavesBytesIdentical(t *testing.T) {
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
	before, err := svc.Store.ReadFile("plans/baselines/demo/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	ses, _ := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	ctx, _ := svc.GetContext("demo", "TRK-DEMO-0002")
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportScope,
		Body: "x", ContextID: ctx.Snapshot.ID,
		Amendment: json.RawMessage(`{"kind":"criteria","task":"TRK-DEMO-0002","criteria":["New."]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", rep.ID, "reject", "no", resolveGrant(svc, "demo", rep.ID, "reject", "no")); err != nil {
		t.Fatal(err)
	}
	after, err := svc.Store.ReadFile("plans/baselines/demo/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("reject must leave baseline bytes identical")
	}
	if _, err := svc.GetBaseline("demo", "v2"); err == nil {
		t.Fatal("reject must not materialize v2")
	}
}

func TestResolveBadAmendment(t *testing.T) {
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
	ses, _ := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	ctxID := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: "scope-proposal",
		Body: "bad", ContextID: ctxID, Amendment: []byte(`{"kind":"bogus"}`)}); err == nil {
		t.Fatal("unknown amendment kind must fail at submit")
	}
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: "scope-proposal",
		Body: "wip", ContextID: ctxID, Amendment: []byte(`{"kind":"depends","task":"TRK-DEMO-0002","depends":["TRK-DEMO-NOPE"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", rep.ID, "accept", "", resolveGrant(svc, "demo", rep.ID, "accept", "")); err == nil {
		t.Fatal("unknown dependency must fail at apply")
	}
	var _ = ledger.ScopeChangeApproved
}
