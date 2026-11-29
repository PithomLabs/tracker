package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func openTest(t *testing.T) *Ledger {
	t.Helper()
	l, err := Open(t.TempDir(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestAppendOrderAndChain(t *testing.T) {
	l := openTest(t)
	var last *Envelope
	for i, typ := range []EventType{ProjectRegistered, TaxonomyDefined, AgentPlanSubmitted} {
		e, err := l.Append(Input{ProjectID: "demo", EventType: typ, Actor: ActorTracker})
		if err != nil {
			t.Fatal(err)
		}
		if e.Sequence != i+1 {
			t.Fatalf("seq = %d", e.Sequence)
		}
		last = e
	}
	if last.GovernanceRev != 1 {
		t.Fatalf("gov rev = %d, want 1 (only TaxonomyDefined advances)", last.GovernanceRev)
	}
	if err := l.Verify(); err != nil {
		t.Fatal(err)
	}
	seq, gov, err := l.Head()
	if err != nil || seq != 3 || gov != 1 {
		t.Fatalf("head = %d/%d, %v", seq, gov, err)
	}
}

func TestDuplicateIDAndKey(t *testing.T) {
	l := openTest(t)
	first, err := l.Append(Input{ProjectID: "demo", EventType: AgentPlanSubmitted, Actor: ActorAgent, EventID: "evt-fixed", IdempotencyKey: "k1"})
	if err != nil {
		t.Fatal(err)
	}
	dup, err := l.Append(Input{ProjectID: "demo", EventType: AgentPlanSubmitted, Actor: ActorAgent, EventID: "evt-fixed"})
	if err != ErrDuplicate || dup.EventID != first.EventID {
		t.Fatalf("dup id: %v %+v", err, dup)
	}
	dup, err = l.Append(Input{ProjectID: "demo", EventType: AgentProgressSubmitted, Actor: ActorAgent, IdempotencyKey: "k1"})
	if err != ErrDuplicate || dup.EventID != first.EventID {
		t.Fatalf("dup key: %v %+v", err, dup)
	}
	all, _ := l.Read()
	if len(all) != 1 {
		t.Fatalf("events = %d, want 1", len(all))
	}
}

func TestTamperDetected(t *testing.T) {
	dir := t.TempDir()
	l, err := Open(dir, "demo")
	if err != nil {
		t.Fatal(err)
	}
	for _, typ := range []EventType{ProjectRegistered, TaxonomyDefined, AgentPlanSubmitted} {
		if _, err := l.Append(Input{ProjectID: "demo", EventType: typ, Actor: ActorTracker}); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "demo.jsonl")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Flip one byte in the second line's payload area (keep JSON valid-ish
	// by altering a value character, breaking the hash regardless).
	lines := strings.Split(string(raw), "\n")
	if len(lines) < 3 {
		t.Fatal("expected 3 lines")
	}
	b := []byte(lines[1])
	b[len(b)-10] ^= 0x01
	lines[1] = string(b)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	err = l.Verify()
	if err == nil || !strings.Contains(err.Error(), "seq 2") {
		t.Fatalf("verify should name seq 2: %v", err)
	}
}

func TestConcurrentAppend(t *testing.T) {
	l := openTest(t)
	const n = 50
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := l.Append(Input{ProjectID: "demo", EventType: AgentProgressSubmitted, Actor: ActorAgent, IdempotencyKey: fmt.Sprintf("k-%d", i)})
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	all, err := l.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != n {
		t.Fatalf("events = %d, want %d", len(all), n)
	}
	for i, e := range all {
		if e.Sequence != i+1 {
			t.Fatalf("gap at %d: %+v", i, e)
		}
	}
	if err := l.Verify(); err != nil {
		t.Fatal(err)
	}
}

func TestSummarizeDeterministic(t *testing.T) {
	l := openTest(t)
	for _, typ := range []EventType{ProjectRegistered, TaxonomyDefined, AgentPlanSubmitted} {
		if _, err := l.Append(Input{ProjectID: "demo", EventType: typ, Actor: ActorTracker}); err != nil {
			t.Fatal(err)
		}
	}
	a, err := l.Summarize()
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.Summarize()
	if err != nil {
		t.Fatal(err)
	}
	if a.Events != 3 || a.Head != 3 || a.GovRev != 1 || len(a.ByType) != 3 {
		t.Fatalf("summary = %+v", a)
	}
	if fmt.Sprintf("%v", a) != fmt.Sprintf("%v", b) {
		t.Fatal("replay must be deterministic")
	}
}

func TestExhaustiveAdvanceTable(t *testing.T) {
	seen := map[EventType]bool{}
	for _, typ := range AllTypes() {
		seen[typ] = true
		_ = AdvancesGovernance(typ)
	}
	// Every advancing type must be one of the thirteen normative ones.
	want := map[EventType]bool{
		TaxonomyDefined: true, TaxonomyAmended: true, SemanticMappingAdded: true,
		RoadmapImported: true, RoadmapAmended: true, TaskDefined: true,
		TaskAmended: true, DependencyChanged: true, CriteriaAmended: true,
		CoverageAmended:  true,
		BaselineApproved: true, PolicyPublished: true, ScopeChangeApproved: true,
	}
	for typ := range seen {
		if AdvancesGovernance(typ) != want[typ] {
			t.Fatalf("advance(%s) wrong", typ)
		}
	}
	if len(seen) != len(AllTypes()) {
		t.Fatal("AllTypes has duplicates or gaps vs switch")
	}
}

func TestGoldenVectors(t *testing.T) {
	// Pinned canonical bytes -> hash. If this fails after an innocent
	// refactor, the canonical form changed: that is a breaking change.
	e := Envelope{
		EventID: "evt-0123456789abcdef", ProjectID: "demo", Sequence: 1,
		GovernanceRev: 0, EventType: ProjectRegistered, SchemaVersion: "v1",
		Actor: ActorTracker, Origin: "native", RecordedAt: "2026-11-29T00:00:00Z",
		Payload: []byte(`{"project":"demo"}`), PreviousEventHash: GenesisPrev,
	}
	canonical, err := CanonicalBytes(e)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes := `{"event_id":"evt-0123456789abcdef","project_id":"demo","sequence":1,"governance_revision":0,"event_type":"ProjectRegistered","schema_version":"v1","actor":"tracker","origin":"native","recorded_at":"2026-11-29T00:00:00Z","payload":{"project":"demo"},"previous_event_hash":"genesis","event_hash":""}`
	if string(canonical) != wantBytes {
		t.Fatalf("canonical drift:\n%s", canonical)
	}
	sum := sha256.Sum256(canonical)
	if got := HashOf(canonical); got != "sha256:"+hex.EncodeToString(sum[:]) {
		t.Fatalf("hash = %s", got)
	}
	// Order check: field order in bytes must match declaration order.
	for _, pair := range [][2]string{
		{"event_id", "project_id"}, {"project_id", "sequence"},
		{"sequence", "governance_revision"}, {"payload", "previous_event_hash"},
		{"previous_event_hash", "event_hash"},
	} {
		if strings.Index(string(canonical), `"`+pair[0]+`"`) > strings.Index(string(canonical), `"`+pair[1]+`"`) {
			t.Fatalf("field order drift: %s before %s", pair[0], pair[1])
		}
	}
}
