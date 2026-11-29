package service

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/ownerauth"
)

// legacyTree hand-crafts pre-ledger file shapes (sessions, reports,
// baselines, prompts, assessments, approvals) exactly as the old code wrote
// them, so migration is tested against real legacy bytes.
func legacyTree(t *testing.T, root string) {
	t.Helper()
	repo := t.TempDir()
	mk := func(rel, body string) {
		t.Helper()
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk("plans/projects/demo.json", `{"name":"demo","repos":[{"name":"r","path":"`+repo+`"}],"roadmap_sources":[{"path":"road.md","kind":"markdown"}],"policy_version":"v1.0.0"}`)
	mk("plans/policy/v1.0.0.md", "# Policy\n")
	mk("plans/baselines/demo/v1.json", `{"project":"demo","version":"v1","status":"proposed","created_at":"2026-11-20T00:00:00Z","approved_at":"2026-11-21T00:00:00Z","items":[{"id":"T1","title":"Task One","kind":"section","source_ref":"r:road.md#L1"}]}`)
	mk("plans/prompts/prm-abc.json", `{"id":"prm-abc","project":"demo","task":"T1","created_at":"2026-11-22T00:00:00Z","sha256":"sha256:x","repo_baseline":"r@h","roadmap_baseline":"v1","policy_version":"v1.0.0","body":"do it"}`)
	mk("plans/sessions/ses-1.json", `{"id":"ses-1","agent":"a","project":"demo","task":"T1","created_at":"2026-11-23T00:00:00Z"}`)
	mk("plans/sessions/ses-1.reports.jsonl", "{\"id\":\"ses-1-001\",\"session\":\"ses-1\",\"kind\":\"plan\",\"body\":\"p\",\"created_at\":\"2026-11-23T01:00:00Z\"}\n")
	mk("plans/assessments/demo/asm-1.json", `{"id":"asm-1","project":"demo","baseline":"v1","created_at":"2026-11-24T00:00:00Z","items":[{"item_id":"T1","status":"in-progress"}]}`)
	mk("plans/records/accept-demo-T1.json", `{"project":"demo","task":"T1","note":"ok","accepted_at":"2026-11-25T00:00:00Z"}`)
}

func digestTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(filepath.Join(root, "plans"), func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if len(rel) >= 13 && rel[:13] == "plans/ledger/" {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		out[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	return out
}

func TestMigrateDryRunPure(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	legacyTree(t, root)
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	before := digestTree(t, root)
	rep, err := svc.MigrateLedger(true, ownerauth.Grant{})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.DryRun || rep.Events == 0 {
		t.Fatalf("dry run report = %+v", rep)
	}
	after := digestTree(t, root)
	if len(before) != len(after) {
		t.Fatal("dry run must not write")
	}
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("dry run modified %s", k)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "plans", "ledger", "demo.jsonl")); !os.IsNotExist(err) {
		t.Fatal("dry run must not create a ledger")
	}
}

func TestMigrateApplyAndIdempotent(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	legacyTree(t, root)
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	before := digestTree(t, root)
	rep, err := svc.MigrateLedger(false, migrateGrant(svc))
	if err != nil {
		t.Fatal(err)
	}
	if rep.DryRun || rep.Events == 0 {
		t.Fatalf("apply report = %+v", rep)
	}
	// Originals byte-identical.
	after := digestTree(t, root)
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("migration modified %s", k)
		}
	}
	// Chain verifies; every event imported with source evidence.
	l, err := svc.ledgerFor("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Verify(); err != nil {
		t.Fatal(err)
	}
	events, err := l.Read()
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]int{}
	for i := range events {
		e := &events[i]
		if e.Origin != "imported" || e.SourcePath == "" || e.SourceSHA256 == "" {
			t.Fatalf("import provenance missing: %+v", e)
		}
		types[string(e.EventType)]++
	}
	for _, want := range []string{"ProjectRegistered", "RepositoryRegistered", "BaselineProposed", "BaselineApproved", "TaskDefined", "TaxonomyDefined", "PromptPersisted", "PolicyPublished", "AgentSessionStarted", "AgentPlanSubmitted", "AssessmentCreated", "WorkAccepted"} {
		if types[want] == 0 {
			t.Fatalf("missing %s in %v", want, types)
		}
	}
	// Timestamps preserved, not fabricated.
	for i := range events {
		if events[i].EventType == "WorkAccepted" && events[i].RecordedAt != "2026-11-25T00:00:00Z" {
			t.Fatalf("acceptance time = %s", events[i].RecordedAt)
		}
	}
	// Legacy report ID preserved: old assessment refs still resolve.
	reps, err := svc.Reports("demo", "ses-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(reps) != 1 || reps[0].ID != "ses-1-001" {
		t.Fatalf("reports = %+v", reps)
	}
	// Idempotent re-apply: zero new events, identical chain.
	n0 := len(events)
	rep2, err := svc.MigrateLedger(false, migrateGrant(svc))
	if err != nil {
		t.Fatal(err)
	}
	events2, _ := l.Read()
	if len(events2) != n0 {
		t.Fatalf("re-apply appended: %d -> %d", n0, len(events2))
	}
	_ = rep2
	if events[n0-1].EventHash != events2[n0-1].EventHash {
		t.Fatal("chain hash changed on re-apply")
	}
}
