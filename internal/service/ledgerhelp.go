package service

import (
	"path/filepath"

	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/semantics"
)

// ledgerFor opens the project's event log.
func (s *Service) ledgerFor(project string) (*ledger.Ledger, error) {
	return ledger.Open(filepath.Join(s.Store.Root(), "plans", "ledger"), project)
}

// emit appends one event, treating duplicates as success with the
// original. existed reports whether the event was already recorded.
func emit(l *ledger.Ledger, in ledger.Input) (e *ledger.Envelope, existed bool, err error) {
	e, err = l.Append(in)
	if err == ledger.ErrDuplicate {
		return e, true, nil
	}
	return e, false, err
}

// Taxonomy projects the current semantic contract from the ledger.
func (s *Service) Taxonomy(project string) (semantics.Contract, error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return semantics.Contract{}, err
	}
	events, err := l.Read()
	if err != nil {
		return semantics.Contract{}, err
	}
	c, err := semantics.Project(events)
	if err != nil {
		return semantics.Contract{}, err
	}
	c.Project = project
	return c, nil
}
