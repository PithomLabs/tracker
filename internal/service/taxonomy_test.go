package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/semantics"
)

type semanticsContract = semantics.Contract

func TestTaxonomyVersionsOnImport(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	doc := filepath.Join(repo, "road.md")
	os.WriteFile(doc, []byte("# Plan\n\n## Phase 0 Boot\n\nBody.\n"), 0o644)
	writeProj(t, mustOpen(t, root), "demo", repo)
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	c, err := svc.Taxonomy("demo")
	if err != nil {
		t.Fatal(err)
	}
	if c.Version != "v1" || len(c.Terms) == 0 {
		t.Fatalf("contract = %+v", c)
	}
	for _, term := range c.Terms {
		if term.Status != "unreviewed" || term.Definition != "" {
			t.Fatalf("seeded terms must be verbatim+unreviewed: %+v", term)
		}
	}
	// New terms on re-import amend the contract; nothing is rewritten.
	os.WriteFile(doc, []byte("# Plan\n\n## Phase 0 Boot\n\nBody.\n\n## Objective: Ship R2\n\nMore.\n"), 0o644)
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	c2, err := svc.Taxonomy("demo")
	if err != nil {
		t.Fatal(err)
	}
	if c2.Version != "v2" || len(c2.Terms) <= len(c.Terms) {
		t.Fatalf("v1=%d terms v2=%d terms", len(c.Terms), len(c2.Terms))
	}
	found := false
	for _, term := range c2.Terms {
		if term.Term == "R2" {
			found = true
		}
	}
	if !found {
		t.Fatalf("R2 missing: %+v", c2.Terms)
	}
}

func TestTaxonomiesCoexist(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	mk := func(name, body string) {
		t.Helper()
		repo := t.TempDir()
		os.WriteFile(filepath.Join(repo, "road.md"), []byte(body), 0o644)
		writeProj(t, svc, name, repo)
		if _, err := svc.ImportRoadmap(name); err != nil {
			t.Fatal(err)
		}
	}
	mk("fw", "# FW\n\n## G0 Gate\n\nBody.\n")
	mk("studio", "# Studio\n\n## Phase 0 Foundations B0\n\nBody.\n")
	mk("okr", "# OKR\n\n## Objective: Grow\n\nBody.\n")
	fw, _ := svc.Taxonomy("fw")
	st, _ := svc.Taxonomy("studio")
	okr, _ := svc.Taxonomy("okr")
	has := func(c semanticsContract, term string) bool {
		for _, x := range c.Terms {
			if x.Term == term {
				return true
			}
		}
		return false
	}
	if !has(fw, "G0") || !has(st, "B0") || has(okr, "B0") || has(okr, "G0") {
		t.Fatalf("registries not disjoint: %+v %+v %+v", fw.Terms, st.Terms, okr.Terms)
	}
}

func mustOpen(t *testing.T, root string) *Service {
	t.Helper()
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}
