package semantics

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

func TestSeedPreservesVerbatim(t *testing.T) {
	base := &domain.RoadmapBaseline{Project: "demo", Items: []domain.RoadmapItem{
		{ID: "T1", Title: "Phase 0 Boot", Kind: "phase", SourceRef: "r:d.md#L1", Aliases: []string{"B0"}},
		{ID: "T2", Title: "Objective: Ship", Kind: "objective", SourceRef: "r:d.md#L5"},
	}}
	terms := SeedFromBaseline(base)
	if len(terms) != 3 {
		t.Fatalf("terms = %+v", terms)
	}
	for _, term := range terms {
		if term.Definition != "" || term.Status != "unreviewed" || len(term.SourceRefs) == 0 {
			t.Fatalf("seeded term must be verbatim+unreviewed: %+v", term)
		}
	}
}

func TestProjectVersions(t *testing.T) {
	defs := []ledger.Envelope{
		{EventType: ledger.TaxonomyDefined, Payload: []byte(`{"version":"v1","terms":[{"term":"phase","kind":"item-kind","status":"unreviewed"}]}`)},
		{EventType: ledger.TaxonomyAmended, Payload: []byte(`{"version":"v2","changes":[{"term":"phase","field":"definition","to":"A delivery stage."}]}`)},
		{EventType: ledger.SemanticMappingAdded, Payload: []byte(`{"version":"v2","mappings":[{"from":"phase","to":"RoadmapItem.kind"}]}`)},
		{EventType: ledger.AgentPlanSubmitted, Payload: []byte(`{}`)},
	}
	c, err := Project(defs)
	if err != nil {
		t.Fatal(err)
	}
	if c.Version != "v2" || len(c.Terms) != 1 {
		t.Fatalf("contract = %+v", c)
	}
	if c.Terms[0].Definition != "A delivery stage." || c.Terms[0].Status != "defined" {
		t.Fatalf("term = %+v", c.Terms[0])
	}
	if len(c.Mappings) != 1 {
		t.Fatalf("mappings = %+v", c.Mappings)
	}
}

func TestDefinedAfterAmendedKeepsAmendment(t *testing.T) {
	// Genesis imports can land after native amendments; establishment
	// must not clobber amended definitions.
	defs := []ledger.Envelope{
		{EventType: ledger.TaxonomyAmended, Payload: []byte(`{"version":"v1","changes":[{"term":"a","field":"definition","to":"D."}]}`)},
		{EventType: ledger.TaxonomyDefined, Payload: []byte(`{"version":"v1","terms":[{"term":"a","kind":"k","status":"unreviewed"},{"term":"b","kind":"k","status":"unreviewed"}]}`)},
	}
	c, err := Project(defs)
	if err != nil {
		t.Fatal(err)
	}
	if c.Version != "v2" || len(c.Terms) != 2 {
		t.Fatalf("contract = %+v", c)
	}
	for _, term := range c.Terms {
		if term.Term == "a" && (term.Definition != "D." || term.Status != "defined") {
			t.Fatalf("amendment lost: %+v", term)
		}
	}
}

func TestProjectRejectsUnknownField(t *testing.T) {
	defs := []ledger.Envelope{
		{EventType: ledger.TaxonomyAmended, Payload: []byte(`{"version":"v2","changes":[{"term":"x","field":"bogus","to":"y"}]}`)},
	}
	if _, err := Project(defs); err == nil {
		t.Fatal("unknown field must fail")
	}
}
