package service

import (
	"strings"
	"testing"
)

const roleFixtureDoc = `# Roadmap

## Phase One

Workstream intro.

- Role: section

### P1-A Widget

Build the widget.

- Role: task
- Acceptance: widget renders.

### P1-B Sprocket

Build the sprocket.

- Role: task
- Acceptance: sprocket turns.
- Requires P1-A

## Closed

### G9-D9 Old numbering note

Historical record, explicitly closed. No work remains.
`

// roleFixture imports + approves the role-bearing doc above.
func roleFixture(t *testing.T) (*Service, map[string]string) {
	t.Helper()
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", roleFixtureDoc)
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
	ids := map[string]string{}
	base, err := svc.GetBaseline("demo", "v1")
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range base.Items {
		ids[it.Title] = it.ID
	}
	return svc, ids
}

func TestStructuralExcludedFromAssessQueue(t *testing.T) {
	svc, ids := roleFixture(t)
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Items) != 2 {
		t.Fatalf("assessed items = %d, want 2 tasks", len(a.Items))
	}
	q, err := svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Entries) != 2 {
		t.Fatalf("queue entries = %d, want 2 tasks", len(q.Entries))
	}
	for _, e := range q.Entries {
		if e.ID != ids["P1-A Widget"] && e.ID != ids["P1-B Sprocket"] {
			t.Fatalf("non-task queued: %+v", e)
		}
	}
	if got := q.Entries[1]; got.Bucket != BucketWaiting {
		t.Fatalf("dependent bucket = %s", got.Bucket)
	}
}

func TestStructuralOpsRejected(t *testing.T) {
	svc, ids := roleFixture(t)
	sec := ids["Phase One"]
	if _, err := svc.RegisterSession("a", "demo", sec, ""); err == nil ||
		!strings.Contains(err.Error(), "not actionable") {
		t.Fatalf("register on section: %v", err)
	}
	if _, err := svc.GetContext("demo", sec); err == nil ||
		!strings.Contains(err.Error(), "not actionable") {
		t.Fatalf("context on section: %v", err)
	}
	if _, err := svc.Task("demo", sec); err == nil ||
		!strings.Contains(err.Error(), "not actionable") {
		t.Fatalf("task on section: %v", err)
	}
	if err := svc.AcceptItem("demo", sec, "x", acceptGrant(svc, "demo", sec, "x")); err == nil ||
		!strings.Contains(err.Error(), "not actionable") {
		t.Fatalf("accept on section: %v", err)
	}
}

func TestStructuralAmendmentTargetsRejected(t *testing.T) {
	svc, ids := roleFixture(t)
	ses, err := svc.RegisterSession("a", "demo", ids["P1-A Widget"], "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", ids["P1-A Widget"])
	propose := func(body, amend string) string {
		t.Helper()
		rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
			Kind: "scope-proposal", Body: body, ContextID: ctx,
			Amendment: []byte(amend)})
		if err != nil {
			t.Fatal(err)
		}
		return rep.ID
	}
	// depends edge targeting a section must fail at apply.
	pid := propose("bad edge", `{"kind":"depends","task":"`+ids["P1-A Widget"]+`","depends":["`+ids["Phase One"]+`"]}`)
	if _, err := svc.ResolveProposal("demo", pid, "accept", "yes", resolveGrant(svc, "demo", pid, "accept", "yes")); err == nil ||
		!strings.Contains(err.Error(), "structural") {
		t.Fatalf("structural depends target: %v", err)
	}
	// criteria amendment on a structural node must fail.
	pid = propose("bad criteria", `{"kind":"criteria","task":"`+ids["Phase One"]+`","criteria":["X"]}`)
	if _, err := svc.ResolveProposal("demo", pid, "accept", "yes", resolveGrant(svc, "demo", pid, "accept", "yes")); err == nil ||
		!strings.Contains(err.Error(), "structural") {
		t.Fatalf("structural criteria target: %v", err)
	}
	// coverage naming a structural task must fail.
	pid = propose("bad coverage", `{"kind":"coverage","command":"c","tasks":["`+ids["Phase One"]+`"]}`)
	if _, err := svc.ResolveProposal("demo", pid, "accept", "yes", resolveGrant(svc, "demo", pid, "accept", "yes")); err == nil ||
		!strings.Contains(err.Error(), "structural") {
		t.Fatalf("structural coverage target: %v", err)
	}
}

func TestUnknownRoleFailsLoad(t *testing.T) {
	svc, _ := roleFixture(t)
	base, err := svc.GetBaseline("demo", "v1")
	if err != nil {
		t.Fatal(err)
	}
	base.Items[0].Role = "banana"
	base.Version = "v99"
	if err := svc.Store.WriteJSON("plans/baselines/demo/v99.json", base); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetBaseline("demo", "v99"); err == nil ||
		!strings.Contains(err.Error(), "unknown role") {
		t.Fatalf("unknown role load: %v", err)
	}
}
