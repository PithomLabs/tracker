package service

import (
	"fmt"
	"strings"

	"github.com/PithomLabs/tracker/internal/depgraph"
	"github.com/PithomLabs/tracker/internal/domain"
)

// Queue buckets. Unmapped observations and proposed-baseline items never
// appear; verified-but-unaccepted stays out of Ready by design.
const (
	BucketReady      = "ready"
	BucketInProgress = "in-progress"
	BucketWaiting    = "waiting"
	BucketAccepted   = "accepted"
)

// PrereqRef is one prerequisite with its acceptance and verification
// state. A prerequisite satisfies dependents only when independently
// verified AND explicitly accepted (F-02): acceptance alone records
// owner judgment but never unblocks dependent work by itself.
type PrereqRef struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Accepted bool   `json:"accepted"`
	Verified bool   `json:"verified"`
}

// QueueEntry is one classified task. Blocking lists exact prerequisite
// IDs; Reasons explains in words.
type QueueEntry struct {
	ID             string      `json:"id"`
	Title          string      `json:"title"`
	Classification string      `json:"classification"`
	Outcome        string      `json:"outcome,omitempty"`
	Bucket         string      `json:"bucket"`
	State          string      `json:"state,omitempty"`
	Blocking       []string    `json:"blocking,omitempty"`
	Reasons        []string    `json:"reasons,omitempty"`
	Prereqs        []PrereqRef `json:"prereqs,omitempty"`
	Blockers       []string    `json:"blockers,omitempty"`
	HasProposal    bool        `json:"has_proposal"`
}

// QueueResult is the deterministic agent work queue for a project.
type QueueResult struct {
	Project  string       `json:"project"`
	Baseline string       `json:"baseline,omitempty"`
	Reason   string       `json:"reason,omitempty"`
	Entries  []QueueEntry `json:"entries"`
}

// Queue derives the agent work queue from the latest approved baseline,
// latest assessment, open reports, and acceptances. Pure derivation: no
// stored flags, roadmap order preserved.
func (s *Service) Queue(project string) (*QueueResult, error) {
	base, err := s.LatestBaseline(project, true)
	if err != nil {
		return &QueueResult{Project: project, Reason: "no approved baseline; adopt and approve one before work is actionable"}, nil
	}
	res := &QueueResult{Project: project, Baseline: base.Version}
	verdicts := map[string]*domain.ItemAssessment{}
	if a, err := s.GetAssessment(project, ""); err == nil {
		for i := range a.Items {
			verdicts[a.Items[i].ItemID] = &a.Items[i]
		}
	}
	accepted, err := s.acceptances(project)
	if err != nil {
		return nil, err
	}
	byID := map[string]*domain.RoadmapItem{}
	for i := range base.Items {
		byID[base.Items[i].ID] = &base.Items[i]
	}
	inCycle := map[string]bool{}
	if cycle := depgraph.FindCycle(base.Items); cycle != nil {
		for _, id := range cycle {
			inCycle[id] = true
		}
	}
	sessions, err := s.allSessions(project)
	if err != nil {
		return nil, err
	}
	active := map[string]bool{}
	blockers := map[string][]string{}
	proposals := map[string]bool{}
	decided, err := s.decidedProposals(project)
	if err != nil {
		return nil, err
	}
	for i := range sessions {
		reps, err := s.Reports(project, sessions[i].ID)
		if err != nil {
			return nil, err
		}
		for j := range reps {
			switch reps[j].Kind {
			case domain.ReportBlockers:
				blockers[sessions[i].Task] = append(blockers[sessions[i].Task], reps[j].Body)
				active[sessions[i].Task] = true
			case domain.ReportScope:
				if !decided[reps[j].ID] {
					proposals[sessions[i].Task] = true
				}
			default:
				active[sessions[i].Task] = true
			}
		}
	}
	for i := range base.Items {
		it := &base.Items[i]
		if !it.Actionable() {
			continue
		}
		e := QueueEntry{ID: it.ID, Title: it.Title, Classification: it.Kind, Outcome: excerpt(it.Scope, 200)}
		for _, dep := range it.DependsOn {
			title := dep
			if d, ok := byID[dep]; ok {
				title = d.Title
			}
			_, ok := accepted[dep]
			ver := false
			if v, vok := verdicts[dep]; vok && v.Status == domain.StatusVerified {
				ver = true
			}
			e.Prereqs = append(e.Prereqs, PrereqRef{ID: dep, Title: title, Accepted: ok, Verified: ver})
		}
		e.Blockers = blockers[it.ID]
		e.HasProposal = proposals[it.ID]
		if v, ok := verdicts[it.ID]; ok {
			e.State = v.Status
		}
		_, isAccepted := accepted[it.ID]
		switch {
		case isAccepted:
			e.Bucket = BucketAccepted
		case inCycle[it.ID]:
			e.Bucket = BucketWaiting
			e.Reasons = append(e.Reasons, "in dependency cycle; amend to resolve")
		default:
			var unaccepted, unverified []string
			for _, p := range e.Prereqs {
				if !p.Accepted {
					unaccepted = append(unaccepted, p.ID)
				} else if !p.Verified {
					unverified = append(unverified, p.ID)
				}
			}
			switch {
			case len(unaccepted) > 0:
				e.Bucket = BucketWaiting
				e.Blocking = unaccepted
				e.Reasons = append(e.Reasons, fmt.Sprintf("waiting on prerequisite acceptance: %s", strings.Join(unaccepted, ", ")))
			case len(unverified) > 0:
				e.Bucket = BucketWaiting
				e.Blocking = unverified
				e.Reasons = append(e.Reasons, fmt.Sprintf("waiting on prerequisite verification: %s", strings.Join(unverified, ", ")))
			case len(e.Blockers) > 0:
				e.Bucket = BucketWaiting
				e.Reasons = append(e.Reasons, fmt.Sprintf("%d unresolved blocker(s)", len(e.Blockers)))
			case e.HasProposal:
				e.Bucket = BucketWaiting
				e.Reasons = append(e.Reasons, "open scope proposal under review")
			case e.State == domain.StatusVerified:
				e.Bucket = BucketInProgress
			case active[it.ID]:
				e.Bucket = BucketInProgress
			default:
				e.Bucket = BucketReady
			}
		}
		res.Entries = append(res.Entries, e)
	}
	return res, nil
}

func excerpt(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}
