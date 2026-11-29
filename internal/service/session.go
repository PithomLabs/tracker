package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

var validKinds = map[string]bool{
	domain.ReportPlan: true, domain.ReportProgress: true,
	domain.ReportFiles: true, domain.ReportTests: true,
	domain.ReportBlockers: true, domain.ReportFindings: true,
	domain.ReportScope: true, domain.ReportCompletion: true,
}

var kindToEvent = map[string]ledger.EventType{
	domain.ReportPlan:       ledger.AgentPlanSubmitted,
	domain.ReportProgress:   ledger.AgentProgressSubmitted,
	domain.ReportFiles:      ledger.AgentFilesClaimed,
	domain.ReportTests:      ledger.AgentTestsClaimed,
	domain.ReportBlockers:   ledger.AgentBlockerReported,
	domain.ReportFindings:   ledger.AgentFindingReported,
	domain.ReportScope:      ledger.ScopeChangeProposed,
	domain.ReportCompletion: ledger.CompletionClaimSubmitted,
}

var eventToKind = map[ledger.EventType]string{}

// RegisterSession creates a session, idempotent on non-empty key. The
// session is an AgentSessionStarted event; no session files are written.
func (s *Service) RegisterSession(agent, project, task, key string) (*domain.Session, error) {
	if agent == "" || project == "" || task == "" {
		return nil, fmt.Errorf("agent, project, and task are required")
	}
	if _, err := s.GetProject(project); err != nil {
		return nil, err
	}
	base, err := s.LatestBaseline(project, true)
	if err != nil {
		return nil, err
	}
	var item *domain.RoadmapItem
	for i := range base.Items {
		if base.Items[i].ID == task {
			item = &base.Items[i]
			break
		}
	}
	if item == nil {
		return nil, fmt.Errorf("unknown task %s in %s %s", task, project, base.Version)
	}
	if !item.Actionable() {
		return nil, fmt.Errorf("task %s in %s %s is structural, not actionable work", task, project, base.Version)
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	if key != "" {
		if existing := findByKey(l, key); existing != nil {
			return sessionFromEvent(existing)
		}
	}
	tok := make([]byte, 4)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	ses := &domain.Session{
		ID:        fmt.Sprintf("ses-%s-%s", time.Now().UTC().Format("20060102"), hex.EncodeToString(tok)),
		Agent:     agent,
		Project:   project,
		Task:      task,
		Key:       key,
		CreatedAt: time.Now().UTC(),
	}
	e, existed, err := emit(l, ledger.Input{
		ProjectID: project, EventType: ledger.AgentSessionStarted, Actor: ledger.ActorAgent,
		AgentSessionID: ses.ID, TaskID: task, IdempotencyKey: key,
		Payload: ledger.AgentSessionStartedPayload{Session: ses.ID, Agent: agent, Task: task, Key: key},
	})
	if err != nil {
		return nil, err
	}
	if existed {
		return sessionFromEvent(e)
	}
	return ses, nil
}

func findByKey(l *ledger.Ledger, key string) *ledger.Envelope {
	events, err := l.Read()
	if err != nil {
		return nil
	}
	for i := range events {
		if events[i].IdempotencyKey == key {
			return &events[i]
		}
	}
	return nil
}

func sessionFromEvent(e *ledger.Envelope) (*domain.Session, error) {
	var p ledger.AgentSessionStartedPayload
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return nil, err
	}
	created, _ := time.Parse(time.RFC3339Nano, e.RecordedAt)
	return &domain.Session{ID: p.Session, Agent: p.Agent, Project: e.ProjectID, Task: p.Task, Key: p.Key, CreatedAt: created}, nil
}

// GetSession loads one session projected from the ledger.
func (s *Service) GetSession(project, id string) (*domain.Session, error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	for i := range events {
		if events[i].EventType != ledger.AgentSessionStarted {
			continue
		}
		ses, err := sessionFromEvent(&events[i])
		if err != nil {
			return nil, err
		}
		if ses.ID == id {
			return ses, nil
		}
	}
	return nil, fmt.Errorf("session %s: not found", id)
}

// ReportInput carries one agent submission. Amendment is only meaningful
// for scope proposals; it must be empty for every other kind.
type ReportInput struct {
	Project   string
	Session   string
	Kind      string
	Body      string
	Files     []string
	Test      *domain.TestEvidence
	ContextID string
	Key       string
	Amendment json.RawMessage
}

// PutReport validates and appends one agent report as a ledger event. A
// context snapshot ID is required and must belong to the session's
// project and task.
func (s *Service) PutReport(in ReportInput) (*domain.Report, error) {
	typ, ok := kindToEvent[in.Kind]
	if !ok {
		return nil, fmt.Errorf("invalid report kind %q", in.Kind)
	}
	ses, err := s.GetSession(in.Project, in.Session)
	if err != nil {
		return nil, err
	}
	if in.ContextID == "" {
		return nil, fmt.Errorf("context snapshot is required (get-context first)")
	}
	snap, err := s.GetSnapshot(in.ContextID)
	if err != nil {
		return nil, err
	}
	if snap.Project != ses.Project || snap.Task != ses.Task {
		return nil, fmt.Errorf("context %s is for %s/%s, not this session's task", in.ContextID, snap.Project, snap.Task)
	}
	if len(in.Amendment) > 0 && in.Kind != domain.ReportScope {
		return nil, fmt.Errorf("amendment payloads ride on scope proposals only")
	}
	l, err := s.ledgerFor(in.Project)
	if err != nil {
		return nil, err
	}
	var payload any
	claim := ledger.ClaimPayload{Session: in.Session, Task: ses.Task, Body: in.Body, Files: in.Files}
	if in.Test != nil {
		claim.Test = &ledger.TestClaim{Command: in.Test.Command, ExitCode: in.Test.ExitCode, Output: in.Test.Output, Suite: in.Test.Suite}
	}
	switch in.Kind {
	case domain.ReportPlan:
		payload = ledger.AgentPlanSubmittedPayload{Claim: claim}
	case domain.ReportProgress:
		payload = ledger.AgentProgressSubmittedPayload{Claim: claim}
	case domain.ReportFiles:
		payload = ledger.AgentFilesClaimedPayload{Claim: claim}
	case domain.ReportTests:
		payload = ledger.AgentTestsClaimedPayload{Claim: claim}
	case domain.ReportBlockers:
		payload = ledger.AgentBlockerReportedPayload{Claim: claim}
	case domain.ReportFindings:
		payload = ledger.AgentFindingReportedPayload{Claim: claim}
	case domain.ReportScope:
		if len(in.Amendment) > 0 {
			if _, err := parseAmendment(in.Amendment); err != nil {
				return nil, err
			}
		}
		payload = ledger.ScopeChangeProposedPayload{Session: in.Session, Task: ses.Task, Body: in.Body, Amendment: in.Amendment}
	case domain.ReportCompletion:
		payload = ledger.CompletionClaimSubmittedPayload{Session: in.Session, Task: ses.Task, Body: in.Body}
	}
	e, _, err := emit(l, ledger.Input{
		ProjectID: in.Project, EventType: typ, Actor: ledger.ActorAgent,
		AgentSessionID: in.Session, TaskID: ses.Task, ContextID: in.ContextID,
		IdempotencyKey: in.Key, Payload: payload,
	})
	if err != nil {
		return nil, err
	}
	return reportFromEvent(e)
}

// legacyReportID returns the preserved pre-ledger report ID, if any.
func legacyReportID(e *ledger.Envelope) string {
	switch e.EventType {
	case ledger.ScopeChangeProposed:
		var p ledger.ScopeChangeProposedPayload
		if jsonUnmarshal(e.Payload, &p) == nil {
			return p.LegacyID
		}
	case ledger.CompletionClaimSubmitted:
		var p ledger.CompletionClaimSubmittedPayload
		if jsonUnmarshal(e.Payload, &p) == nil {
			return p.LegacyID
		}
	default:
		var w struct {
			Claim ledger.ClaimPayload `json:"claim"`
		}
		if jsonUnmarshal(e.Payload, &w) == nil {
			return w.Claim.LegacyID
		}
	}
	return ""
}

func reportFromEvent(e *ledger.Envelope) (*domain.Report, error) {
	kind, ok := eventToKind[e.EventType]
	if !ok {
		return nil, fmt.Errorf("not a report event: %s", e.EventType)
	}
	created, _ := time.Parse(time.RFC3339Nano, e.RecordedAt)
	rep := &domain.Report{
		ID:      fmt.Sprintf("%s-%03d", e.AgentSessionID, e.Sequence),
		Session: e.AgentSessionID, Kind: kind,
		ContextSnapshotID: e.ContextSnapshotID, CreatedAt: created,
	}
	if legacy := legacyReportID(e); legacy != "" {
		rep.ID = legacy
	}
	switch e.EventType {
	case ledger.ScopeChangeProposed:
		var p ledger.ScopeChangeProposedPayload
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return nil, err
		}
		rep.Body = p.Body
	case ledger.CompletionClaimSubmitted:
		var p ledger.CompletionClaimSubmittedPayload
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return nil, err
		}
		rep.Body = p.Body
	default:
		var wrapper struct {
			Claim ledger.ClaimPayload `json:"claim"`
		}
		if err := json.Unmarshal(e.Payload, &wrapper); err != nil {
			return nil, err
		}
		rep.Body = wrapper.Claim.Body
		rep.Files = wrapper.Claim.Files
		if wrapper.Claim.Test != nil {
			rep.Test = &domain.TestEvidence{
				Command: wrapper.Claim.Test.Command, ExitCode: wrapper.Claim.Test.ExitCode,
				Output: wrapper.Claim.Test.Output, Suite: wrapper.Claim.Test.Suite,
			}
		}
	}
	return rep, nil
}

// Reports lists a session's reports in ledger order.
func (s *Service) Reports(project, sessionID string) ([]domain.Report, error) {
	if _, err := s.GetSession(project, sessionID); err != nil {
		return nil, err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	var out []domain.Report
	for i := range events {
		if events[i].AgentSessionID != sessionID {
			continue
		}
		if _, ok := eventToKind[events[i].EventType]; !ok {
			continue
		}
		r, err := reportFromEvent(&events[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, nil
}

// decidedProposals returns IDs of scope proposals with an owner decision.
func (s *Service) decidedProposals(project string) (map[string]bool, error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for i := range events {
		switch events[i].EventType {
		case ledger.ScopeChangeApproved, ledger.ScopeChangeRejected, ledger.ScopeChangeDeferred:
			var p ledger.ScopeDecisionPayload
			if jsonUnmarshal(events[i].Payload, &p) == nil && p.Proposal != "" {
				out[p.Proposal] = true
			}
		}
	}
	return out, nil
}

// openProposals lists a task's scope reports without an owner decision.
func (s *Service) openProposals(project, task string) ([]domain.Report, error) {
	decided, err := s.decidedProposals(project)
	if err != nil {
		return nil, err
	}
	sessions, err := s.SessionsForTask(project, task)
	if err != nil {
		return nil, err
	}
	var out []domain.Report
	for i := range sessions {
		reps, err := s.Reports(project, sessions[i].ID)
		if err != nil {
			return nil, err
		}
		for j := range reps {
			if reps[j].Kind == domain.ReportScope && !decided[reps[j].ID] {
				out = append(out, reps[j])
			}
		}
	}
	return out, nil
}

// SessionsForTask lists sessions registered for one task.
func (s *Service) SessionsForTask(project, task string) ([]domain.Session, error) {
	all, err := s.allSessions(project)
	if err != nil {
		return nil, err
	}
	var out []domain.Session
	for i := range all {
		if all[i].Task == task {
			out = append(out, all[i])
		}
	}
	return out, nil
}

// allSessions projects every session from the ledger in append order.
func (s *Service) allSessions(project string) ([]domain.Session, error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	var out []domain.Session
	for i := range events {
		if events[i].EventType != ledger.AgentSessionStarted {
			continue
		}
		ses, err := sessionFromEvent(&events[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *ses)
	}
	return out, nil
}

func init() {
	for kind, typ := range kindToEvent {
		eventToKind[typ] = kind
	}
}
