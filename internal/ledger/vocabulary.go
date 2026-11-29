// Package ledger is Tracker's append-only event log: one hash-chained JSONL
// log per project. It is the authoritative source of governance state;
// everything else is a deterministic projection rebuilt from history.
package ledger

// EventType names one governance event. The vocabulary is closed: adding a
// type requires extending AdvancesGovernance (the exhaustive test fails
// otherwise) and a schema-version decision.
type EventType string

// Project and semantic events.
const (
	ProjectRegistered      EventType = "ProjectRegistered"
	RepositoryRegistered   EventType = "RepositoryRegistered"
	SourceDocumentRecorded EventType = "SourceDocumentRecorded"
	TaxonomyDefined        EventType = "TaxonomyDefined"
	TaxonomyAmended        EventType = "TaxonomyAmended"
	SemanticMappingAdded   EventType = "SemanticMappingAdded"
	RoadmapImported        EventType = "RoadmapImported"
	RoadmapAmended         EventType = "RoadmapAmended"
	BaselineProposed       EventType = "BaselineProposed"
	BaselineApproved       EventType = "BaselineApproved"
	BaselineRejected       EventType = "BaselineRejected"
	BaselineAccepted       EventType = "BaselineAccepted"
	TaskDefined            EventType = "TaskDefined"
	TaskAmended            EventType = "TaskAmended"
	DependencyChanged      EventType = "DependencyChanged"
	CriteriaAmended        EventType = "AcceptanceCriteriaAmended"
	CoverageAmended        EventType = "CoverageAmended"
	RoadmapSourceUpdated   EventType = "RoadmapSourceUpdated"
	PolicyPublished        EventType = "PolicyPublished"
)

// Agent interaction events.
const (
	ContextIssued            EventType = "ContextIssued"
	AgentSessionStarted      EventType = "AgentSessionStarted"
	AgentPlanSubmitted       EventType = "AgentPlanSubmitted"
	AgentProgressSubmitted   EventType = "AgentProgressSubmitted"
	AgentFilesClaimed        EventType = "AgentFilesClaimed"
	AgentTestsClaimed        EventType = "AgentTestsClaimed"
	AgentBlockerReported     EventType = "AgentBlockerReported"
	AgentFindingReported     EventType = "AgentFindingReported"
	ScopeChangeProposed      EventType = "ScopeChangeProposed"
	CompletionClaimSubmitted EventType = "CompletionClaimSubmitted"
)

// Tracker evaluation events.
const (
	ObservationRecorded   EventType = "RepositoryObservationRecorded"
	TestExecutionRecorded EventType = "TestExecutionRecorded"
	EvidenceValidated     EventType = "EvidenceValidated"
	AssessmentCreated     EventType = "AssessmentCreated"
	DeviationIdentified   EventType = "DeviationIdentified"
	ReportRejected        EventType = "ReportRejected"
	ReportSuperseded      EventType = "ReportSuperseded"
)

// Human authority events.
const (
	ScopeChangeApproved EventType = "ScopeChangeApproved"
	ScopeChangeRejected EventType = "ScopeChangeRejected"
	ScopeChangeDeferred EventType = "ScopeChangeDeferred"
	WorkAccepted        EventType = "WorkAccepted"
	WorkRejected        EventType = "WorkRejected"
)

// Prompt lifecycle event (prompt2 §7 requires persisted prompt bytes).
const (
	PromptPersisted EventType = "PromptPersisted"
)

// AllTypes lists every event type for exhaustive validation.
func AllTypes() []EventType {
	return []EventType{
		ProjectRegistered, RepositoryRegistered, SourceDocumentRecorded,
		TaxonomyDefined, TaxonomyAmended, SemanticMappingAdded,
		RoadmapImported, RoadmapAmended, BaselineProposed, BaselineApproved,
		BaselineRejected, BaselineAccepted, TaskDefined, TaskAmended,
		DependencyChanged, CriteriaAmended, CoverageAmended, RoadmapSourceUpdated, PolicyPublished,
		ContextIssued, AgentSessionStarted, AgentPlanSubmitted,
		AgentProgressSubmitted, AgentFilesClaimed, AgentTestsClaimed,
		AgentBlockerReported, AgentFindingReported, ScopeChangeProposed,
		CompletionClaimSubmitted,
		ObservationRecorded, TestExecutionRecorded, EvidenceValidated,
		AssessmentCreated, DeviationIdentified, ReportRejected, ReportSuperseded,
		ScopeChangeApproved, ScopeChangeRejected, ScopeChangeDeferred,
		WorkAccepted, WorkRejected,
		PromptPersisted,
	}
}

// AdvancesGovernance reports whether an event type changes authoritative
// requirements or semantics (and therefore bumps governance_revision).
// Establishment counts: initial definitions set the requirements they define.
// Authorization (approving, accepting, rejecting) is NOT a requirements
// change, except the three acts that adopt new requirements into force:
// BaselineApproved, PolicyPublished, ScopeChangeApproved.
func AdvancesGovernance(t EventType) bool {
	switch t {
	case TaxonomyDefined, TaxonomyAmended, SemanticMappingAdded,
		RoadmapImported, RoadmapAmended, TaskDefined, TaskAmended,
		DependencyChanged, CriteriaAmended, CoverageAmended, BaselineApproved,
		PolicyPublished, ScopeChangeApproved:
		return true
	default:
		return false
	}
}

// SignalsStaleness reports whether an advancing event invalidates
// outstanding contexts. Establishment/observation events are excluded:
// importing (or re-importing) roadmap content and defining the initial
// taxonomy observe proposed scope but decide nothing, so a bare
// proposal must never stale approved work (F-04). Decisions,
// amendments, approvals, and live policy/taxonomy changes are kept:
// they change effective inputs and therefore invalidate.
func SignalsStaleness(t EventType) bool {
	switch t {
	case TaxonomyDefined, RoadmapImported, TaskDefined:
		return false
	default:
		return AdvancesGovernance(t)
	}
}
