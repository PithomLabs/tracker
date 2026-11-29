package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/policy"
)

// TaskContext is everything an agent needs to start a task, bound to one
// immutable snapshot.
type TaskContext struct {
	Project         string                  `json:"project"`
	Task            string                  `json:"task"`
	Snapshot        *domain.ContextSnapshot `json:"snapshot"`
	Item            domain.RoadmapItem      `json:"item"`
	Depends         []domain.RoadmapItem    `json:"depends"`
	Baseline        string                  `json:"baseline"`
	BaselineStatus  string                  `json:"baseline_status"`
	Repos           []domain.RepoState      `json:"repos"`
	Sources         []domain.SourceDoc      `json:"sources"`
	Tests           []domain.TestCommand    `json:"tests"`
	Policy          string                  `json:"policy"`
	OpenBlockers    []string                `json:"open_blockers,omitempty"`
	OpenProposals   []string                `json:"open_proposals,omitempty"`
	ScopeBoundaries []string                `json:"scope_boundaries"`
}

// GetContext assembles the full task context and issues a persisted,
// immutable snapshot with a ContextIssued event.
func (s *Service) GetContext(project, task string) (*TaskContext, error) {
	p, err := s.GetProject(project)
	if err != nil {
		return nil, err
	}
	base, err := s.LatestBaseline(project, true)
	if err != nil {
		return nil, err
	}
	byID := map[string]*domain.RoadmapItem{}
	for i := range base.Items {
		byID[base.Items[i].ID] = &base.Items[i]
	}
	item, ok := byID[task]
	if !ok {
		return nil, fmt.Errorf("unknown task %s in %s %s", task, project, base.Version)
	}
	if !item.Actionable() {
		return nil, fmt.Errorf("task %s in %s %s is structural, not actionable work", task, project, base.Version)
	}
	var deps []domain.RoadmapItem
	for _, id := range item.DependsOn {
		if d, ok := byID[id]; ok {
			deps = append(deps, *d)
		}
	}
	var repos []domain.RepoState
	for _, r := range p.Repos {
		repos = append(repos, inspectRepo(p.Name, r))
	}
	blockers, proposals, err := s.openItems(project, task)
	if err != nil {
		return nil, err
	}
	tax, err := s.Taxonomy(project)
	if err != nil {
		return nil, err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	seq, gov, err := l.Head()
	if err != nil {
		return nil, err
	}
	fp, err := s.fingerprint(project, item, byID, base, p.PolicyVersion)
	if err != nil {
		return nil, err
	}
	snapID, err := newSnapshotID()
	if err != nil {
		return nil, err
	}
	latestAsm := ""
	if name, err := s.latestAssessmentName(project); err == nil {
		latestAsm = name
	}
	snap := &domain.ContextSnapshot{
		ID: snapID, Project: project, Task: task,
		LedgerSeq: seq, GovRev: gov, Fingerprint: fp,
		TaxonomyVersion: tax.Version, RoadmapVersion: base.Version,
		PolicyVersion: p.PolicyVersion, Baseline: base.Version,
		AssessmentID: latestAsm, Repos: repos, IssuedAt: time.Now().UTC(),
	}
	if err := s.Store.WriteJSON("plans/contexts/"+snapID+".json", snap); err != nil {
		return nil, err
	}
	if _, _, err := emit(l, ledger.Input{
		ProjectID: project, EventType: ledger.ContextIssued, Actor: ledger.ActorTracker,
		TaskID: task,
		Payload: ledger.ContextIssuedPayload{
			SnapshotID: snapID, Task: task, GovernanceRevision: gov,
			Fingerprint: fp, TaxonomyVersion: tax.Version,
			RoadmapVersion: base.Version, PolicyVersion: p.PolicyVersion,
		},
	}); err != nil {
		return nil, err
	}
	return &TaskContext{
		Project: project, Task: task, Snapshot: snap,
		Item: *item, Depends: deps, Baseline: base.Version,
		BaselineStatus: base.Status, Repos: repos, Sources: base.Sources,
		Tests: p.TestCommands, Policy: p.PolicyVersion,
		OpenBlockers: blockers, OpenProposals: proposals,
		ScopeBoundaries: []string{
			"Work ONLY the assigned requirement.",
			"Do not expand scope without an approved scope proposal.",
			"Baseline " + base.Version + " is " + base.Status + "; a proposed baseline is not approval.",
			"Reference context " + snapID + " on every submission.",
		},
	}, nil
}

// GetSnapshot loads one persisted snapshot.
func (s *Service) GetSnapshot(id string) (*domain.ContextSnapshot, error) {
	var snap domain.ContextSnapshot
	if err := s.Store.ReadJSON("plans/contexts/"+id+".json", &snap); err != nil {
		return nil, fmt.Errorf("context %s: %w", id, err)
	}
	return &snap, nil
}

// openItems collects blocker bodies and undecided proposal bodies for a
// task. Blockers stay open once reported (no unblock operation exists);
// proposals close when an owner decision references them.
func (s *Service) openItems(project, task string) (blockers, proposals []string, err error) {
	sessions, err := s.SessionsForTask(project, task)
	if err != nil {
		return nil, nil, err
	}
	for _, ses := range sessions {
		reps, err := s.Reports(project, ses.ID)
		if err != nil {
			return nil, nil, err
		}
		for _, r := range reps {
			if r.Kind == domain.ReportBlockers {
				blockers = append(blockers, r.Body)
			}
		}
	}
	open, err := s.openProposals(project, task)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range open {
		proposals = append(proposals, r.Body)
	}
	return blockers, proposals, nil
}

// GetPrompt returns the persisted prompt bound to a snapshot, assembling
// and storing a new one when no prompt matches the current inputs.
// Identical snapshots return the identical record.
func (s *Service) GetPrompt(project, task, snapshotID string) (*domain.PromptRecord, error) {
	snap, err := s.GetSnapshot(snapshotID)
	if err != nil {
		return nil, err
	}
	if snap.Project != project || snap.Task != task {
		return nil, fmt.Errorf("context %s is for %s/%s", snapshotID, snap.Project, snap.Task)
	}
	p, err := s.GetProject(project)
	if err != nil {
		return nil, err
	}
	base, err := s.GetBaseline(project, snap.Baseline)
	if err != nil {
		return nil, err
	}
	var item *domain.RoadmapItem
	byID := map[string]*domain.RoadmapItem{}
	for i := range base.Items {
		byID[base.Items[i].ID] = &base.Items[i]
	}
	item, ok := byID[task]
	if !ok {
		return nil, fmt.Errorf("unknown task %s in %s %s", task, project, base.Version)
	}
	if !item.Actionable() {
		return nil, fmt.Errorf("task %s in %s %s is structural, not actionable work", task, project, base.Version)
	}
	var deps []domain.RoadmapItem
	for _, id := range item.DependsOn {
		if d, ok := byID[id]; ok {
			deps = append(deps, *d)
		}
	}
	pol, err := policy.Load(s.Store.ReadFile, snap.PolicyVersion)
	if err != nil {
		return nil, fmt.Errorf("policy %s: %w", snap.PolicyVersion, err)
	}
	blockers, proposals, err := s.openItems(project, task)
	if err != nil {
		return nil, err
	}
	body := policy.Assemble(policy.Input{
		Policy: pol, Project: project, Item: *item, Depends: deps,
		Baseline: snap.Baseline, Repos: snap.Repos, Sources: base.Sources,
		Tests: p.TestCommands, Blockers: blockers, Proposals: proposals,
	})
	id := policy.ID(body)
	if s.Store.Exists("plans/prompts/" + id + ".md") {
		return s.loadPrompt(id)
	}
	rec := &domain.PromptRecord{
		ID: id, Project: project, Task: task,
		CreatedAt: time.Now().UTC(), SHA256: policy.Hash(body),
		RepoBase: repoBase(snap.Repos), RoadmapBase: snap.Baseline, Policy: pol.Name,
		Body: body,
	}
	meta, err := json.MarshalIndent(struct {
		ID, Project, Task, SHA256, RepoBase, RoadmapBase, Policy, Snapshot string
		CreatedAt                                                          time.Time
	}{id, project, task, rec.SHA256, rec.RepoBase, rec.RoadmapBase, pol.Name, snapshotID, rec.CreatedAt}, "", "  ")
	if err != nil {
		return nil, err
	}
	md := "# Prompt " + id + "\n\n```json\n" + string(meta) + "\n```\n\n" + body
	if err := s.Store.WriteFile("plans/prompts/"+id+".md", []byte(md), 0o644); err != nil {
		return nil, err
	}
	if err := s.Store.WriteJSON("plans/prompts/"+id+".json", rec); err != nil {
		return nil, err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	if _, _, err := emit(l, ledger.Input{
		ProjectID: project, EventType: ledger.PromptPersisted, Actor: ledger.ActorTracker,
		TaskID:  task,
		Payload: ledger.PromptPersistedPayload{PromptID: id, Task: task, SHA256: rec.SHA256, Snapshot: snapshotID},
	}); err != nil {
		return nil, err
	}
	return rec, nil
}

func repoBase(repos []domain.RepoState) string {
	var parts []string
	for _, r := range repos {
		flag := "dirty"
		if r.Clean {
			flag = "clean"
		}
		parts = append(parts, r.Repo+"@"+r.HEAD+":"+flag)
	}
	return strings.Join(parts, " ")
}

// GetPromptByID loads a persisted prompt.
func (s *Service) GetPromptByID(id string) (*domain.PromptRecord, error) {
	return s.loadPrompt(id)
}

func (s *Service) loadPrompt(id string) (*domain.PromptRecord, error) {
	var rec domain.PromptRecord
	if err := s.Store.ReadJSON("plans/prompts/"+id+".json", &rec); err != nil {
		return nil, fmt.Errorf("prompt %s: %w", id, err)
	}
	return &rec, nil
}
