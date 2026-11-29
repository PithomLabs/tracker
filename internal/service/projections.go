package service

import (
	"os"
	"path/filepath"
)

// Rebuild drops and regenerates a project's derived projections from the
// ledger. Projections are caches: deleting them never loses history, and
// rebuilding twice yields identical bytes.
func (s *Service) Rebuild(project string) error {
	dir := filepath.Join(s.Store.Root(), "plans", "projections", project)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return err
	}
	events, err := l.Read()
	if err != nil {
		return err
	}
	tax, err := s.Taxonomy(project)
	if err != nil {
		return err
	}
	if err := s.Store.WriteJSON("plans/projections/"+project+"/taxonomy-"+tax.Version+".json", tax); err != nil {
		return err
	}
	sum, err := l.Summarize()
	if err != nil {
		return err
	}
	_ = events
	return s.Store.WriteJSON("plans/projections/"+project+"/summary.json", map[string]any{
		"events": sum.Events, "head": sum.Head, "governance_revision": sum.GovRev,
	})
}

// LedgerHead returns the tail sequence and governance revision.
func (s *Service) LedgerHead(project string) (seq, gov int, err error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return 0, 0, err
	}
	return l.Head()
}
