// Package semantics maintains per-project versioned term registries: the
// project's native vocabulary preserved verbatim with source traceability.
// Terms are never invented: harvested terms start unreviewed without
// definitions; meaning arrives only through the amendment flow.
package semantics

import (
	"fmt"
	"sort"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

// Contract is one project's semantic state at a version.
type Contract struct {
	Project  string           `json:"project"`
	Version  string           `json:"version"`
	Terms    []ledger.Term    `json:"terms"`
	Mappings []ledger.Mapping `json:"mappings,omitempty"`
}

// SeedFromBaseline derives the initial term registry from harvested items.
// Every term keeps its native wording and source refs; definitions stay
// empty (status "unreviewed") until amended by an approved flow.
func SeedFromBaseline(base *domain.RoadmapBaseline) []ledger.Term {
	byTerm := map[string]*ledger.Term{}
	add := func(term, kind, ref string) {
		t, ok := byTerm[term]
		if !ok {
			t = &ledger.Term{Term: term, Kind: kind, Status: "unreviewed"}
			byTerm[term] = t
		}
		for _, r := range t.SourceRefs {
			if r == ref {
				return
			}
		}
		t.SourceRefs = append(t.SourceRefs, ref)
	}
	for i := range base.Items {
		it := &base.Items[i]
		if it.Kind != "" {
			add(it.Kind, "item-kind", it.SourceRef)
		}
		for _, a := range it.Aliases {
			add(a, "reference-id", it.SourceRef)
		}
	}
	var out []ledger.Term
	for _, t := range byTerm {
		sort.Strings(t.SourceRefs)
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Term < out[j].Term
	})
	return out
}

// Project reduces taxonomy events into the current contract. Later versions
// supersede earlier ones per term; history stays in the log.
func Project(events []ledger.Envelope) (Contract, error) {
	c := Contract{Version: "v0"}
	terms := map[string]ledger.Term{}
	var mappings []ledger.Mapping
	version := 0
	for i := range events {
		e := &events[i]
		switch e.EventType {
		case ledger.TaxonomyDefined:
			var p ledger.TaxonomyDefinedPayload
			if err := unmarshal(e.Payload, &p); err != nil {
				return c, err
			}
			version++
			c.Version = fmt.Sprintf("v%d", version)
			// Additive establishment: imports may land after native
			// amendments, so Defined only adds terms not already present
			// and never overwrites amended definitions.
			for _, t := range p.Terms {
				if _, ok := terms[t.Term]; ok {
					continue
				}
				t.Since = c.Version
				terms[t.Term] = t
			}
		case ledger.TaxonomyAmended:
			var p ledger.TaxonomyAmendedPayload
			if err := unmarshal(e.Payload, &p); err != nil {
				return c, err
			}
			version++
			c.Version = fmt.Sprintf("v%d", version)
			for _, t := range p.AddTerms {
				t.Since = c.Version
				if _, ok := terms[t.Term]; !ok {
					terms[t.Term] = t
				}
			}
			for _, ch := range p.Changes {
				t := terms[ch.Term]
				t.Term = ch.Term
				t.Since = c.Version
				switch ch.Field {
				case "definition":
					t.Definition = ch.To
					t.Status = "defined"
				case "status":
					t.Status = ch.To
				case "kind":
					t.Kind = ch.To
				default:
					return c, fmt.Errorf("semantics: unknown term field %q", ch.Field)
				}
				terms[ch.Term] = t
			}
		case ledger.SemanticMappingAdded:
			var p ledger.SemanticMappingAddedPayload
			if err := unmarshal(e.Payload, &p); err != nil {
				return c, err
			}
			mappings = append(mappings, p.Mappings...)
		}
	}
	if len(events) > 0 {
		c.Project = events[0].ProjectID
	}
	for _, t := range terms {
		c.Terms = append(c.Terms, t)
	}
	sort.Slice(c.Terms, func(i, j int) bool { return c.Terms[i].Term < c.Terms[j].Term })
	c.Mappings = mappings
	return c, nil
}

func unmarshal(raw []byte, v any) error {
	return jsonUnmarshal(raw, v)
}
