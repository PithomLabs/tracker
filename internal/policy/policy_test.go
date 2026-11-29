package policy

import (
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func testInput() Input {
	return Input{
		Policy:   Version{Name: "v1.0.0", Text: "Be good.\n", SHA256: "sha256:abc"},
		Project:  "demo",
		Item:     domain.RoadmapItem{ID: "TRK-DEMO-0001", Title: "Build it", Kind: "section", Scope: "Do the thing.", Criteria: []string{"Acceptance: works."}, SourceRef: "r:doc.md#L1", Aliases: []string{"B1"}},
		Baseline: "v1",
		Repos:    []domain.RepoState{{Repo: "r", Path: "/tmp/r", Branch: "main", HEAD: "abc123", Clean: true}},
		Sources:  []domain.SourceDoc{{Path: "r:doc.md", SHA256: "sha256:def"}},
		Tests:    []domain.TestCommand{{Name: "t", Argv: []string{"go", "test", "./..."}}},
	}
}

func TestAssembleDeterministic(t *testing.T) {
	a := Assemble(testInput())
	b := Assemble(testInput())
	if a != b {
		t.Fatal("assembly must be deterministic")
	}
	for _, want := range []string{"TRK-DEMO-0001", "B1", "Acceptance: works.", "go test ./...", "Be good.", "Scope boundaries"} {
		if !strings.Contains(a, want) {
			t.Fatalf("body missing %q", want)
		}
	}
}

func TestIDStable(t *testing.T) {
	body := Assemble(testInput())
	if ID(body) != ID(body) {
		t.Fatal("ID must be stable")
	}
	if !strings.HasPrefix(ID(body), "prm-") || !strings.HasPrefix(Hash(body), "sha256:") {
		t.Fatalf("bad id/hash: %s %s", ID(body), Hash(body))
	}
}

func TestLoad(t *testing.T) {
	v, err := Load(func(rel string) ([]byte, error) {
		if rel != "plans/policy/v1.0.0.md" {
			t.Fatalf("rel = %s", rel)
		}
		return []byte("text"), nil
	}, "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if v.Name != "v1.0.0" || v.Text != "text" || v.SHA256 == "" {
		t.Fatalf("version = %+v", v)
	}
}
