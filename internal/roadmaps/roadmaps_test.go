package roadmaps

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

const fixture = `# Project Plan

## Phase 0 Foundations

Bootstrap the repository. Exit criteria: suite green.

- Role: task

- Acceptance: full suite passes.
- Depends on: nothing yet.

## Phase 1 B2 Runtime

Build the runtime. Blocked by Phase 0.

- Role: task

- Requires: TRK-DEMO-0002 done.
- Acceptance: kill-and-resume green.
`

func TestInterpretTree(t *testing.T) {
	seq := 0
	items, _, err := interpretMarkdown(func() string {
		seq++
		return "ID-" + string(rune('0'+seq))
	}, "r:doc.md", fixture)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("items = %d, want 3", len(items))
	}
	if items[0].Title != "Project Plan" || items[0].ParentID != "" {
		t.Fatalf("root = %+v", items[0])
	}
	if items[1].ParentID != items[0].ID || items[2].ParentID != items[0].ID {
		t.Fatalf("parents wrong: %+v %+v", items[1], items[2])
	}
	if len(items[0].Children) != 2 {
		t.Fatalf("children = %v", items[0].Children)
	}
	if !strings.Contains(items[0].SourceRef, "#L1") {
		t.Fatalf("sourceref = %s", items[0].SourceRef)
	}
}

func TestAliasesAndCriteria(t *testing.T) {
	seq := 0
	items, _, err := interpretMarkdown(func() string {
		seq++
		return "ID"
	}, "r:doc.md", fixture)
	if err != nil {
		t.Fatal(err)
	}
	ph1 := items[2]
	found := false
	for _, a := range ph1.Aliases {
		if a == "B2" {
			found = true
		}
	}
	if !found {
		t.Fatalf("aliases = %v, want B2", ph1.Aliases)
	}
	if len(ph1.Criteria) == 0 {
		t.Fatal("expected criteria bullets")
	}
	if ph1.Scope == "" {
		t.Fatal("expected scope paragraph")
	}
}

func TestDependsResolution(t *testing.T) {
	ids := []string{"TRK-DEMO-0001", "TRK-DEMO-0002", "TRK-DEMO-0003"}
	seq := 0
	got, _, err := interpretMarkdown(func() string {
		id := ids[seq]
		seq++
		return id
	}, "r:doc.md", fixture)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resolveDepends(got); err != nil {
		t.Fatal(err)
	}
	if len(got[2].DependsOn) != 1 || got[2].DependsOn[0] != "TRK-DEMO-0002" {
		t.Fatalf("depends = %v", got[2].DependsOn)
	}
}

func TestHarvestWarnings(t *testing.T) {
	dir := t.TempDir()
	doc := "# Plan\n\n## Task One\n\n- Requires TRK-FOREIGN-0001 for launch.\n\n## Task Two\n\n- Acceptance depends on Task One.\n"
	if err := os.WriteFile(filepath.Join(dir, "road.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &domain.Project{Name: "demo",
		Repos:          []domain.RepoRef{{Name: "r", Path: dir}},
		RoadmapSources: []domain.RoadmapSource{{Path: "road.md", Kind: "markdown"}}}
	base, err := Harvest(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(base.Warnings) == 0 {
		t.Fatal("expected warnings for unresolvable + prose refs")
	}
	found := false
	for _, w := range base.Warnings {
		if strings.Contains(w, "TRK-FOREIGN-0001") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings = %v", base.Warnings)
	}
	if len(base.Items) != 3 {
		t.Fatalf("verbatim items must survive: %d", len(base.Items))
	}
}

func TestFencesIgnored(t *testing.T) {
	body := "# Real\n\n```\n# Not a heading\n```\n\n## Child\n"
	seq := 0
	items, _, err := interpretMarkdown(func() string {
		seq++
		return "ID"
	}, "r:x.md", body)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2 (fence ignored)", len(items))
	}
}

const roleFixture = `# Roadmap

## Phase 1 Alpha

Workstream intro (structural, no criteria).

### P1-1 Widget

Build the widget.

- Role: task
- Acceptance: widget renders.
- Requires P1-2

### P1-2 Sprocket

Build the sprocket.

- Role: task
- Acceptance: sprocket turns.

## Closed records

### G0-D9 Old numbering (CLOSED, no work)

Historical note. Not actionable: no Role marker, no criteria.

## Phase 2 Beta

### P2-1 Gadget

- Role: task
- Acceptance: gadget works.
- Requires P1-1
`

func TestRoleClassification(t *testing.T) {
	seq := 0
	items, warns, err := interpretMarkdown(func() string {
		seq++
		return fmt.Sprintf("ID-%d", seq)
	}, "r:doc.md", roleFixture)
	if err != nil {
		t.Fatal(err)
	}
	byTitle := map[string]domain.RoadmapItem{}
	for _, it := range items {
		byTitle[it.Title] = it
	}
	for _, want := range []string{"P1-1 Widget", "P1-2 Sprocket", "P2-1 Gadget"} {
		if got := byTitle[want]; got.Role != domain.RoleTask {
			t.Fatalf("%s role = %q", want, got.Role)
		}
	}
	for _, want := range []string{"Roadmap", "Phase 1 Alpha", "Closed records", "G0-D9 Old numbering (CLOSED, no work)", "Phase 2 Beta"} {
		if got := byTitle[want]; got.Role != domain.RoleSection {
			t.Fatalf("%s role = %q", want, got.Role)
		}
	}
	if len(warns) != 0 {
		t.Fatalf("clean fixture must not warn: %v", warns)
	}
	if _, err := resolveDepends(items); err != nil {
		t.Fatal(err)
	}
	edges := map[string][]string{}
	for _, it := range items {
		edges[it.Title] = it.DependsOn
	}
	if len(edges["P1-1 Widget"]) != 1 || len(edges["P2-1 Gadget"]) != 1 {
		t.Fatalf("edges = %v", edges)
	}
}

func TestRoleMalformed(t *testing.T) {
	for _, body := range []string{
		"# R\n\n## T\n\n- Role: banana\n",
		"# R\n\n## T\n\n- Role: task\n- Role: section\n",
	} {
		seq := 0
		if _, _, err := interpretMarkdown(func() string { seq++; return "ID" }, "r:x.md", body); err == nil {
			t.Fatalf("malformed role must fail: %q", body)
		}
	}
}

func TestRoleUnmarkedCriteriaWarns(t *testing.T) {
	body := "# R\n\n## Taskish\n\n- Acceptance: something ships.\n"
	seq := 0
	items, warns, err := interpretMarkdown(func() string { seq++; return "ID" }, "r:x.md", body)
	if err != nil {
		t.Fatal(err)
	}
	if items[1].Role != domain.RoleSection {
		t.Fatalf("unmarked must default section: %+v", items[1])
	}
	found := false
	for _, w := range warns {
		if strings.Contains(w, "Taskish") {
			found = true
		}
	}
	if !found {
		t.Fatalf("unmarked criteria-bearing leaf must warn: %v", warns)
	}
}

func TestStructuralTargetRejected(t *testing.T) {
	body := "# R\n\n## Phase 9 Beta\n\n- Role: task\n- Acceptance: x.\n- Requires Phase9\n\n## Phase9\n\nStructural group.\n"
	seq := 0
	items, _, err := interpretMarkdown(func() string { seq++; return fmt.Sprintf("ID-%d", seq) }, "r:x.md", body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resolveDepends(items); err == nil {
		t.Fatal("edge targeting structural node must fail")
	} else if !strings.Contains(err.Error(), "structural-only node") {
		t.Fatalf("error must name the offense: %v", err)
	}
}

func TestAliasCollisionFirstWins(t *testing.T) {
	// Established rule (unchanged): duplicate aliases resolve silently
	// to the first occurrence. Pinned so future work cannot drift.
	body := "# R\n\n## P1-1 Alpha\n\n- Role: task\n- Acceptance: a.\n\n## P1-1 Alpha copy\n\n- Role: task\n- Acceptance: b.\n- Requires P1-1\n"
	seq := 0
	mk := func() string { seq++; return "ID" }
	_ = mk
	ids := []string{"A", "B", "C"}
	seq = 0
	items, _, err := interpretMarkdown(func() string { id := ids[seq]; seq++; return id }, "r:x.md", body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resolveDepends(items); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, it := range items {
		if it.ID == "C" {
			got = it.DependsOn
		}
	}
	if len(got) != 1 || got[0] != "B" {
		t.Fatalf("collision must resolve first-wins: %v", got)
	}
}

func TestRoleRoundTrip(t *testing.T) {
	in := domain.RoadmapItem{ID: "T", Title: "T", Kind: "section", Role: domain.RoleTask}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out domain.RoadmapItem
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.Role != domain.RoleTask || out.Kind != "section" {
		t.Fatalf("round trip = %+v", out)
	}
	var legacy domain.RoadmapItem
	if err := json.Unmarshal([]byte(`{"id":"L","title":"L","kind":"section"}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.Role != "" || !legacy.Actionable() {
		t.Fatalf("absent role must mean actionable: %+v", legacy)
	}
	if err := (domain.RoadmapItem{ID: "X", Role: "banana"}).ValidateRole(); err == nil {
		t.Fatal("unknown role must fail validation")
	}
}
