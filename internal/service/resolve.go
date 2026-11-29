package service

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/PithomLabs/tracker/internal/depgraph"
	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
)

// Amendment is the structured payload of a scope proposal. Kind selects
// the applied event(s); unknown kinds are rejected, never ignored.
type Amendment struct {
	Kind     string   `json:"kind"`
	Task     string   `json:"task,omitempty"`
	Title    string   `json:"title,omitempty"`
	Scope    string   `json:"scope,omitempty"`
	Criteria []string `json:"criteria,omitempty"`
	Depends  []string `json:"depends,omitempty"`
	Term     string   `json:"term,omitempty"`
	Field    string   `json:"field,omitempty"`
	To       string   `json:"to,omitempty"`
	From     string   `json:"from,omitempty"`
	Command  string   `json:"command,omitempty"`
	Tasks    []string `json:"tasks,omitempty"`
}

var amendmentKinds = map[string]bool{
	"item": true, "criteria": true, "depends": true,
	"taxonomy-term": true, "taxonomy-mapping": true, "scope-note": true,
	"coverage": true,
}

func parseAmendment(raw json.RawMessage) (*Amendment, error) {
	var a Amendment
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, fmt.Errorf("amendment: %w", err)
	}
	if !amendmentKinds[a.Kind] {
		return nil, fmt.Errorf("amendment: unknown kind %q", a.Kind)
	}
	switch a.Kind {
	case "item":
		if a.Task == "" || (a.Title == "" && a.Scope == "") {
			return nil, fmt.Errorf("amendment: item needs task + title/scope")
		}
	case "criteria":
		if a.Task == "" || a.Criteria == nil {
			return nil, fmt.Errorf("amendment: criteria needs task + criteria")
		}
	case "depends":
		if a.Task == "" || a.Depends == nil {
			return nil, fmt.Errorf("amendment: depends needs task + depends")
		}
	case "taxonomy-term":
		if a.Term == "" || (a.Field != "definition" && a.Field != "status" && a.Field != "kind") {
			return nil, fmt.Errorf("amendment: taxonomy-term needs term + field")
		}
	case "taxonomy-mapping":
		if a.From == "" || a.To == "" {
			return nil, fmt.Errorf("amendment: taxonomy-mapping needs from + to")
		}
	case "coverage":
		if a.Command == "" || len(a.Tasks) == 0 {
			return nil, fmt.Errorf("amendment: coverage needs command + tasks")
		}
	}
	return &a, nil
}

// Resolution is the receipt for a decided proposal.
type Resolution struct {
	Proposal string   `json:"proposal"`
	Decision string   `json:"decision"`
	EventID  string   `json:"event_id"`
	Applied  []string `json:"applied,omitempty"`
	Version  string   `json:"version,omitempty"`
}

// ResolveProposal records an owner decision on a scope proposal. Owner-only:
// the grant must cover this exact operation; caller-supplied actor strings
// are never consulted. Accepting an amendment-bearing proposal applies its
// events and materializes a new proposed baseline version.
func (s *Service) ResolveProposal(project, proposalID, decision, reason string, auth ownerauth.Grant) (*Resolution, error) {
	if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "resolve-proposal", project, proposalID, decision+"\x00"+reason)); err != nil {
		return nil, err
	}
	if decision != "accept" && decision != "reject" && decision != "defer" {
		return nil, fmt.Errorf("decision must be accept, reject, or defer")
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	prop, err := s.findProposal(l, proposalID)
	if err != nil {
		return nil, err
	}
	if existing := s.proposalDecision(l, proposalID); existing != "" {
		return nil, fmt.Errorf("proposal %s already %s", proposalID, existing)
	}
	var typ ledger.EventType
	switch decision {
	case "accept":
		typ = ledger.ScopeChangeApproved
	case "reject":
		typ = ledger.ScopeChangeRejected
	default:
		typ = ledger.ScopeChangeDeferred
	}
	dec, err := l.Append(ledger.Input{
		ProjectID: project, EventType: typ, Actor: ledger.ActorOwner, TaskID: prop.TaskID,
		Payload: ledger.ScopeDecisionPayload{Proposal: proposalID, By: ledger.ActorOwner, Reason: reason},
	})
	if err != nil {
		return nil, err
	}
	res := &Resolution{Proposal: proposalID, Decision: decision, EventID: dec.EventID}
	if decision != "accept" {
		return res, nil
	}
	var p ledger.ScopeChangeProposedPayload
	if err := jsonUnmarshal(prop.Payload, &p); err != nil {
		return nil, err
	}
	if len(p.Amendment) == 0 {
		return res, nil // scope-note approval: decision only
	}
	amend, err := parseAmendment(p.Amendment)
	if err != nil {
		return nil, err
	}
	applied, version, err := s.applyAmendment(l, project, amend, dec.EventID, prop.TaskID)
	if err != nil {
		return nil, err
	}
	res.Applied = applied
	res.Version = version
	return res, nil
}

func (s *Service) findProposal(l *ledger.Ledger, reportID string) (*ledger.Envelope, error) {
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	// Report IDs embed the ledger sequence as <session>-<NNN>.
	seq := -1
	if i := strings.LastIndex(reportID, "-"); i >= 0 {
		if n, err := strconv.Atoi(reportID[i+1:]); err == nil {
			seq = n
		}
	}
	for i := range events {
		e := &events[i]
		if e.EventType != ledger.ScopeChangeProposed {
			continue
		}
		if e.Sequence == seq || proposalMatches(e, reportID) {
			out := *e
			return &out, nil
		}
	}
	return nil, fmt.Errorf("proposal %s: not found", reportID)
}

func proposalMatches(e *ledger.Envelope, reportID string) bool {
	return fmt.Sprintf("%s-%03d", e.AgentSessionID, e.Sequence) == reportID
}

func (s *Service) proposalDecision(l *ledger.Ledger, proposalID string) string {
	events, err := l.Read()
	if err != nil {
		return ""
	}
	decision := ""
	for i := range events {
		var p ledger.ScopeDecisionPayload
		switch events[i].EventType {
		case ledger.ScopeChangeApproved, ledger.ScopeChangeRejected, ledger.ScopeChangeDeferred:
			if jsonUnmarshal(events[i].Payload, &p) != nil || p.Proposal != proposalID {
				continue
			}
			switch events[i].EventType {
			case ledger.ScopeChangeApproved:
				decision = "accepted"
			case ledger.ScopeChangeRejected:
				decision = "rejected"
			default:
				decision = "deferred"
			}
		}
	}
	return decision
}

// applyAmendment validates and applies one amendment, materializing a new
// baseline version for task-scoped changes. Returns applied event IDs.
func (s *Service) applyAmendment(l *ledger.Ledger, project string, amend *Amendment, decisionID, proposalTask string) ([]string, string, error) {
	var applied []string
	emitOwned := func(typ ledger.EventType, task string, payload any) (string, error) {
		e, err := l.Append(ledger.Input{
			ProjectID: project, EventType: typ, Actor: ledger.ActorOwner, TaskID: task, Payload: payload,
		})
		if err != nil {
			return "", err
		}
		applied = append(applied, e.EventID)
		return e.EventID, nil
	}
	switch amend.Kind {
	case "scope-note":
		return nil, "", nil
	case "taxonomy-term":
		version, err := s.nextTaxonomyVersion(project)
		if err != nil {
			return nil, "", err
		}
		_, err = emitOwned(ledger.TaxonomyAmended, "", ledger.TaxonomyAmendedPayload{
			Version: version, Decision: decisionID,
			Changes: []ledger.TermChange{{Term: amend.Term, Field: amend.Field, To: amend.To}},
		})
		return applied, "", err
	case "taxonomy-mapping":
		version, err := s.nextTaxonomyVersion(project)
		if err != nil {
			return nil, "", err
		}
		_, err = emitOwned(ledger.SemanticMappingAdded, "", ledger.SemanticMappingAddedPayload{
			Version: version, Mappings: []ledger.Mapping{{From: amend.From, To: amend.To}},
		})
		return applied, "", err
	}
	if amend.Kind == "coverage" {
		return s.applyCoverageAmendment(l, project, amend, decisionID, emitOwned)
	}
	// Task-scoped amendments validate against the latest baseline, apply
	// events, then materialize a new proposed baseline version.
	base, err := s.LatestBaseline(project, false)
	if err != nil {
		return nil, "", err
	}
	task := amend.Task
	if task == "" {
		task = proposalTask
	}
	var item *domain.RoadmapItem
	for i := range base.Items {
		if base.Items[i].ID == task {
			item = &base.Items[i]
		}
	}
	if item == nil {
		return nil, "", fmt.Errorf("amendment: unknown task %s", task)
	}
	switch amend.Kind {
	case "item":
		var changes []ledger.FieldChange
		if amend.Title != "" && amend.Title != item.Title {
			changes = append(changes, ledger.FieldChange{Field: "title", From: item.Title, To: amend.Title})
		}
		if amend.Scope != "" && amend.Scope != item.Scope {
			changes = append(changes, ledger.FieldChange{Field: "scope", From: item.Scope, To: amend.Scope})
		}
		if len(changes) == 0 {
			return nil, "", fmt.Errorf("amendment: item change is empty")
		}
		if err := depgraph.Validate(project, base.Items); err != nil {
			return nil, "", fmt.Errorf("amendment rejected: baseline graph invalid: %w", err)
		}
		if _, err := emitOwned(ledger.TaskAmended, task, ledger.TaskAmendedPayload{Task: task, Changes: changes, Decision: decisionID}); err != nil {
			return nil, "", err
		}
	case "criteria":
		if !item.Actionable() {
			return nil, "", fmt.Errorf("amendment: criteria task %s is structural, not actionable work", task)
		}
		if _, err := emitOwned(ledger.CriteriaAmended, task, ledger.CriteriaAmendedPayload{Task: task, Criteria: amend.Criteria, Decision: decisionID}); err != nil {
			return nil, "", err
		}
	case "depends":
		depByID := map[string]*domain.RoadmapItem{}
		for i := range base.Items {
			depByID[base.Items[i].ID] = &base.Items[i]
		}
		for _, d := range amend.Depends {
			tg, ok := depByID[d]
			if !ok {
				return nil, "", fmt.Errorf("amendment: depends target %s unknown", d)
			}
			if !tg.Actionable() {
				return nil, "", fmt.Errorf("amendment: depends target %s is structural, not actionable work", d)
			}
		}
		wouldBe := append([]domain.RoadmapItem(nil), base.Items...)
		for i := range wouldBe {
			if wouldBe[i].ID == task {
				wouldBe[i].DependsOn = append([]string(nil), amend.Depends...)
			}
		}
		if err := depgraph.Validate(project, wouldBe); err != nil {
			return nil, "", fmt.Errorf("amendment rejected: %w", err)
		}
		if _, err := emitOwned(ledger.DependencyChanged, task, ledger.DependencyChangedPayload{Task: task, Depends: amend.Depends, Decision: decisionID}); err != nil {
			return nil, "", err
		}
	default:
		return nil, "", fmt.Errorf("amendment: cannot apply kind %q", amend.Kind)
	}
	version, err := s.materializeAmendedBaseline(project, base, amend, task)
	if err != nil {
		return nil, "", err
	}
	return applied, version, nil
}

func (s *Service) nextTaxonomyVersion(project string) (string, error) {
	c, err := s.Taxonomy(project)
	if err != nil {
		return "", err
	}
	return "v" + nextTaxVersionNum(c.Version), nil
}

func nextTaxVersionNum(v string) string {
	n, err := strconv.Atoi(strings.TrimPrefix(v, "v"))
	if err != nil || n < 0 {
		return "?"
	}
	return strconv.Itoa(n + 1)
}

// applyCoverageAmendment validates covered tasks against the newest
// baseline, emits per-task CoverageAmended events (one project-wide event
// for explicit "*" coverage), and materializes a new proposed baseline
// carrying the updated validation coverage map.
func (s *Service) applyCoverageAmendment(l *ledger.Ledger, project string, amend *Amendment, decisionID string, emitOwned func(ledger.EventType, string, any) (string, error)) ([]string, string, error) {
	base, err := s.LatestBaseline(project, false)
	if err != nil {
		return nil, "", err
	}
	known := map[string]bool{}
	byID := map[string]*domain.RoadmapItem{}
	for i := range base.Items {
		known[base.Items[i].ID] = true
		byID[base.Items[i].ID] = &base.Items[i]
	}
	wide := false
	for _, t := range amend.Tasks {
		if t == "*" {
			wide = true
			continue
		}
		if !known[t] {
			return nil, "", fmt.Errorf("amendment: coverage task %s unknown", t)
		}
		if !byID[t].Actionable() {
			return nil, "", fmt.Errorf("amendment: coverage task %s is structural, not actionable work", t)
		}
	}
	var applied []string
	task := ""
	if wide {
		id, err := emitOwned(ledger.CoverageAmended, "", ledger.CoverageAmendedPayload{Command: amend.Command, Tasks: amend.Tasks, Decision: decisionID})
		if err != nil {
			return nil, "", err
		}
		applied = append(applied, id)
	} else {
		task = amend.Tasks[0]
		for _, t := range amend.Tasks {
			id, err := emitOwned(ledger.CoverageAmended, t, ledger.CoverageAmendedPayload{Command: amend.Command, Tasks: []string{t}, Decision: decisionID})
			if err != nil {
				return nil, "", err
			}
			applied = append(applied, id)
		}
	}
	version, err := s.materializeAmendedBaseline(project, base, amend, task)
	if err != nil {
		return nil, "", err
	}
	return applied, version, nil
}

// materializeAmendedBaseline writes vN+1 with the patch applied and emits
// RoadmapAmended + BaselineProposed.
func (s *Service) materializeAmendedBaseline(project string, base *domain.RoadmapBaseline, amend *Amendment, task string) (string, error) {
	version, err := s.nextVersion(project)
	if err != nil {
		return "", err
	}
	next := *base
	next.Version = version
	next.Status = domain.BaselineProposed
	next.ApprovedAt = nil
	next.Items = append([]domain.RoadmapItem(nil), base.Items...)
	if base.ValidationCoverage != nil || amend.Kind == "coverage" {
		next.ValidationCoverage = map[string][]string{}
		for k, v := range base.ValidationCoverage {
			next.ValidationCoverage[k] = append([]string(nil), v...)
		}
	}
	if amend.Kind == "coverage" {
		next.ValidationCoverage[amend.Command] = append([]string(nil), amend.Tasks...)
	}
	for i := range next.Items {
		if next.Items[i].ID != task {
			continue
		}
		switch amend.Kind {
		case "item":
			if amend.Title != "" {
				next.Items[i].Title = amend.Title
			}
			if amend.Scope != "" {
				next.Items[i].Scope = amend.Scope
			}
		case "criteria":
			next.Items[i].Criteria = amend.Criteria
		case "depends":
			next.Items[i].DependsOn = amend.Depends
		}
	}
	rel := "plans/baselines/" + project + "/" + version + ".json"
	if err := s.Store.WriteJSON(rel, &next); err != nil {
		return "", err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return "", err
	}
	summary := fmt.Sprintf("%s amendment on %s", amend.Kind, task)
	if _, _, err := emit(l, ledger.Input{
		ProjectID: project, EventType: ledger.RoadmapAmended, Actor: ledger.ActorOwner, TaskID: task,
		Payload: ledger.RoadmapAmendedPayload{Version: version, Summary: summary},
	}); err != nil {
		return "", err
	}
	digest, err := s.baselineDigest(project, version)
	if err != nil {
		return "", err
	}
	if _, _, err := emit(l, ledger.Input{
		ProjectID: project, EventType: ledger.BaselineProposed, Actor: ledger.ActorOwner,
		Payload: ledger.BaselineProposedPayload{Version: version, Digest: digest},
	}); err != nil {
		return "", err
	}
	return version, nil
}
