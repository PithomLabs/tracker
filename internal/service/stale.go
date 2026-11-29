package service

import (
	"fmt"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

// staleReports determines which reports predate governance changes. A
// report is stale when a governance-affecting event newer than its
// snapshot applies to its task (project-wide scope, the task itself, or
// its snapshot-recorded dependency closure), or when the recomputed
// fingerprint mismatches. Reports with unknown context (pre-context
// history and imports) are grandfathered, never rewritten.
func (s *Service) staleReports(project string, reports map[string][]domain.Report) (map[string]bool, error) {
	stale := map[string]bool{}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	for task, reps := range reports {
		fpNow, deps, err := s.currentFingerprint(project, task)
		if err != nil {
			// Task vanished from the baseline: its reports can no longer
			// be verified against requirements — stale, never fatal.
			for i := range reps {
				stale[reps[i].ID] = true
			}
			continue
		}
		for i := range reps {
			r := &reps[i]
			if r.ContextSnapshotID == "" {
				continue
			}
			snap, err := s.GetSnapshot(r.ContextSnapshotID)
			if err != nil {
				continue // unknown snapshot reads as valid history
			}
			if snap.Fingerprint != "" && fpNow != "" && snap.Fingerprint != fpNow {
				stale[r.ID] = true
				continue
			}
			if govChangedSince(events, snap, task, deps) {
				stale[r.ID] = true
			}
		}
	}
	return stale, nil
}

// currentFingerprint recomputes the task fingerprint from live inputs.
func (s *Service) currentFingerprint(project, task string) (string, []string, error) {
	base, err := s.LatestBaseline(project, true)
	if err != nil {
		return "", nil, err
	}
	p, err := s.GetProject(project)
	if err != nil {
		return "", nil, err
	}
	byID := map[string]*domain.RoadmapItem{}
	for i := range base.Items {
		byID[base.Items[i].ID] = &base.Items[i]
	}
	item, ok := byID[task]
	if !ok {
		return "", nil, fmt.Errorf("unknown task %s", task)
	}
	fp, err := s.fingerprint(project, item, byID, base, p.PolicyVersion)
	if err != nil {
		return "", nil, err
	}
	closure, err := depClosure(base.Items, task)
	if err != nil {
		return "", nil, err
	}
	return fp, closure, nil
}

// govChangedSince reports whether a governance-affecting event newer than
// the snapshot applies to the task scope.
func govChangedSince(events []ledger.Envelope, snap *domain.ContextSnapshot, task string, deps []string) bool {
	inScope := map[string]bool{task: true}
	for _, d := range deps {
		inScope[d] = true
	}
	for i := range events {
		e := &events[i]
		if e.Sequence <= snap.LedgerSeq || !ledger.SignalsStaleness(e.EventType) {
			continue
		}
		if e.TaskID == "" || inScope[e.TaskID] {
			return true
		}
	}
	return false
}
