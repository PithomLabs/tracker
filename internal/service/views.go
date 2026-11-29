package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/depgraph"
	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

// ProjectStatus is the overview header: revisions, versions, setup state.
type ProjectStatus struct {
	Project      string `json:"project"`
	Seq          int    `json:"sequence"`
	GovRev       int    `json:"governance_revision"`
	Baseline     string `json:"baseline_version"`
	BaselineSt   string `json:"baseline_status"`
	Approved     string `json:"approved_baseline,omitempty"`
	Newest       string `json:"newest_baseline,omitempty"`
	NewestSt     string `json:"newest_status,omitempty"`
	Taxonomy     string `json:"taxonomy_version"`
	Policy       string `json:"policy_version"`
	AssessmentID string `json:"assessment_id,omitempty"`
	AssessedAt   string `json:"assessed_at,omitempty"`
	Setup        string `json:"setup"`
}

// Status derives the project header. Setup ladder: registered (manifest
// only) → imported (a baseline exists) → approved (one is approved).
// baseline_version/baseline_status always describe the APPROVED effective
// baseline (empty when none is approved); newest_baseline/newest_status
// describe the newest proposal, which never governs operations (F-04).
func (s *Service) Status(project string) (*ProjectStatus, error) {
	p, err := s.GetProject(project)
	if err != nil {
		return nil, err
	}
	st := &ProjectStatus{Project: project, Policy: p.PolicyVersion, Setup: "registered"}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	if seq, gov, err := l.Head(); err == nil {
		st.Seq, st.GovRev = seq, gov
	}
	tax, err := s.Taxonomy(project)
	if err == nil {
		st.Taxonomy = tax.Version
	}
	if newb, err := s.LatestBaseline(project, false); err == nil {
		st.Newest = newb.Version
		st.NewestSt = newb.Status
		st.Setup = "imported"
	}
	if ab, err := s.LatestBaseline(project, true); err == nil {
		st.Baseline = ab.Version
		st.BaselineSt = ab.Status
		st.Approved = ab.Version
		st.Setup = "approved"
	}
	if name, err := s.latestAssessmentName(project); err == nil {
		var a domain.Assessment
		if err := s.Store.ReadJSON("plans/assessments/"+project+"/"+name, &a); err == nil {
			st.AssessmentID = a.ID
			st.AssessedAt = a.CreatedAt.UTC().Format(time.RFC3339)
		}
	}
	return st, nil
}

// TaskAcceptance is one owner acceptance record.
type TaskAcceptance struct {
	At   string `json:"at"`
	By   string `json:"by"`
	Note string `json:"note,omitempty"`
}

// TaskDetail aggregates everything known about one task. Composition
// only: every field comes from existing service reads.
type TaskDetail struct {
	Item        domain.RoadmapItem         `json:"item"`
	Depends     []string                   `json:"depends"`
	Transitive  []string                   `json:"transitive"`
	State       string                     `json:"state"`
	VerifiedAt  string                     `json:"verified_at,omitempty"`
	AcceptedAt  string                     `json:"accepted_at,omitempty"`
	Sessions    []domain.Session           `json:"sessions,omitempty"`
	Reports     []domain.Report            `json:"reports,omitempty"`
	Observed    []string                   `json:"observed_files,omitempty"`
	Tests       []domain.TestEvidence      `json:"test_results,omitempty"`
	Validations []domain.IndependentResult `json:"validations,omitempty"`
	Blockers    []string                   `json:"blockers,omitempty"`
	Proposals   []string                   `json:"proposals,omitempty"`
	Deviations  []string                   `json:"deviations,omitempty"`
	Snapshots   []domain.ContextSnapshot   `json:"snapshots,omitempty"`
	Stale       []string                   `json:"stale_reports,omitempty"`
	Acceptances []TaskAcceptance           `json:"acceptances,omitempty"`
	Gaps        []string                   `json:"gaps,omitempty"`
}

// Task aggregates the detail view for one task in the latest baseline.
func (s *Service) Task(project, task string) (*TaskDetail, error) {
	base, err := s.LatestBaseline(project, true)
	if err != nil {
		return nil, err
	}
	var item *domain.RoadmapItem
	for i := range base.Items {
		if base.Items[i].ID == task {
			item = &base.Items[i]
		}
	}
	if item == nil {
		return nil, fmt.Errorf("unknown task %s", task)
	}
	if !item.Actionable() {
		return nil, fmt.Errorf("task %s is structural, not actionable work", task)
	}
	d := &TaskDetail{Item: *item, Depends: item.DependsOn, State: domain.StatusNotStarted}
	d.Transitive = depgraph.Transitive(base.Items, task)
	if v, err := s.GetAssessment(project, task); err == nil && len(v.Items) > 0 {
		d.State = v.Items[0].Status
		d.Gaps = v.Items[0].Gaps
		d.Stale = v.Items[0].Stale
		if v.Items[0].VerifiedAt != nil {
			d.VerifiedAt = v.Items[0].VerifiedAt.UTC().Format(time.RFC3339)
		}
		if v.Items[0].AcceptedAt != nil {
			d.AcceptedAt = v.Items[0].AcceptedAt.UTC().Format(time.RFC3339)
		}
		if v.Items[0].Status == domain.StatusBlocked || v.Items[0].Status == domain.StatusDeviationReview {
			d.Deviations = v.Items[0].Gaps
		}
	}
	sessions, err := s.SessionsForTask(project, task)
	if err != nil {
		return nil, err
	}
	d.Sessions = sessions
	seenSnap := map[string]bool{}
	for i := range sessions {
		reps, err := s.Reports(project, sessions[i].ID)
		if err != nil {
			return nil, err
		}
		for j := range reps {
			d.Reports = append(d.Reports, reps[j])
			if reps[j].Test != nil {
				d.Tests = append(d.Tests, *reps[j].Test)
			}
			if sid := reps[j].ContextSnapshotID; sid != "" && !seenSnap[sid] {
				seenSnap[sid] = true
				if snap, err := s.GetSnapshot(sid); err == nil {
					d.Snapshots = append(d.Snapshots, *snap)
				}
			}
		}
	}
	blockers, proposals, err := s.openItems(project, task)
	if err != nil {
		return nil, err
	}
	d.Blockers, d.Proposals = blockers, proposals
	if a, err := s.GetAssessment(project, ""); err == nil {
		var recs []domain.ExecRecord
		for _, e := range a.Evidence {
			if e.Kind == "changed-file" {
				d.Observed = append(d.Observed, e.Repo+":"+e.Ref)
			}
			if e.Kind == "test-run" && e.Exec != nil {
				recs = append(recs, *e.Exec)
			}
		}
		if m, _ := s.attributeIndependent(project, base, recs); m != nil {
			d.Validations = m[task]
		}
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	for i := range events {
		if events[i].EventType != ledger.WorkAccepted {
			continue
		}
		var p ledger.WorkAcceptedPayload
		if jsonUnmarshal(events[i].Payload, &p) != nil || p.Task != task {
			continue
		}
		d.Acceptances = append(d.Acceptances, TaskAcceptance{At: events[i].RecordedAt, By: p.By, Note: p.Note})
	}
	return d, nil
}

// TimelineEntry is one curated history line, newest first.
type TimelineEntry struct {
	Seq     int    `json:"sequence"`
	Time    string `json:"time"`
	Type    string `json:"type"`
	Actor   string `json:"actor"`
	Task    string `json:"task,omitempty"`
	Summary string `json:"summary"`
}

var timelineCurated = map[ledger.EventType]bool{
	ledger.BaselineProposed: true, ledger.BaselineApproved: true,
	ledger.BaselineRejected: true, ledger.BaselineAccepted: true,
	ledger.ScopeChangeProposed: true, ledger.ScopeChangeApproved: true,
	ledger.ScopeChangeRejected: true, ledger.ScopeChangeDeferred: true,
	ledger.WorkAccepted: true, ledger.WorkRejected: true,
	ledger.AssessmentCreated: true, ledger.DeviationIdentified: true,
	ledger.AgentSessionStarted: true, ledger.TestExecutionRecorded: true,
	ledger.PolicyPublished: true, ledger.TaxonomyAmended: true,
	ledger.RoadmapAmended: true, ledger.TaskAmended: true,
	ledger.DependencyChanged: true, ledger.CriteriaAmended: true,
}

var timelineDecisions = map[ledger.EventType]bool{
	ledger.BaselineApproved: true, ledger.BaselineRejected: true,
	ledger.ScopeChangeApproved: true, ledger.ScopeChangeRejected: true,
	ledger.ScopeChangeDeferred: true, ledger.WorkAccepted: true,
	ledger.WorkRejected: true,
}

// Timeline projects the curated governance history, newest first.
// kinds: "" / "all" (curated set), "decisions", or comma event-type names.
func (s *Service) Timeline(project, kinds string, limit int) ([]TimelineEntry, error) {
	if limit <= 0 {
		limit = 30
	}
	if limit > 200 {
		limit = 200
	}
	filter := map[ledger.EventType]bool{}
	switch kinds {
	case "", "all":
		filter = timelineCurated
	case "decisions":
		filter = timelineDecisions
	default:
		for _, k := range strings.Split(kinds, ",") {
			filter[ledger.EventType(strings.TrimSpace(k))] = true
		}
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	var out []TimelineEntry
	for i := len(events) - 1; i >= 0 && len(out) < limit; i-- {
		e := &events[i]
		if !filter[e.EventType] {
			continue
		}
		out = append(out, TimelineEntry{
			Seq: e.Sequence, Time: e.RecordedAt, Type: string(e.EventType),
			Actor: e.Actor, Task: e.TaskID, Summary: summarizeEvent(e),
		})
	}
	return out, nil
}

func summarizeEvent(e *ledger.Envelope) string {
	var m struct {
		Version string `json:"version"`
		Task    string `json:"task"`
		Session string `json:"session"`
		Reason  string `json:"reason"`
		By      string `json:"by"`
		Detail  string `json:"detail"`
		Body    string `json:"body"`
	}
	_ = jsonUnmarshal(e.Payload, &m)
	switch e.EventType {
	case ledger.BaselineProposed, ledger.BaselineApproved, ledger.BaselineRejected, ledger.BaselineAccepted:
		return "baseline " + m.Version
	case ledger.ScopeChangeProposed:
		return "proposal for " + e.TaskID
	case ledger.ScopeChangeApproved, ledger.ScopeChangeRejected, ledger.ScopeChangeDeferred:
		return "proposal decided: " + m.Reason
	case ledger.WorkAccepted, ledger.WorkRejected:
		return "task " + e.TaskID
	case ledger.AssessmentCreated:
		return "assessment recorded"
	case ledger.DeviationIdentified:
		return m.Detail
	case ledger.AgentSessionStarted:
		return "session " + m.Session
	case ledger.TestExecutionRecorded:
		return "test run recorded"
	case ledger.PolicyPublished:
		return "policy " + m.Version
	default:
		if e.TaskID != "" {
			return "task " + e.TaskID
		}
		return string(e.EventType)
	}
}
