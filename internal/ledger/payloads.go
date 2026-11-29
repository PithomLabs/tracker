package ledger

import "encoding/json"

// Payload structs: one explicit type per event. No maps anywhere in this
// file — hashed content must serialize deterministically by construction.

type ProjectRegisteredPayload struct {
	Project string `json:"project"`
}

type RepositoryRegisteredPayload struct {
	Repo   string `json:"repo"`
	Path   string `json:"path"`
	Remote string `json:"remote,omitempty"`
}

type SourceDocumentRecordedPayload struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type Term struct {
	Term       string   `json:"term"`
	Definition string   `json:"definition,omitempty"`
	Kind       string   `json:"kind,omitempty"`
	SourceRefs []string `json:"source_refs,omitempty"`
	Status     string   `json:"status,omitempty"`
	Since      string   `json:"since_version,omitempty"`
}

type TermChange struct {
	Term   string `json:"term"`
	Field  string `json:"field"`
	From   string `json:"from,omitempty"`
	To     string `json:"to"`
	Reason string `json:"reason,omitempty"`
}

type TaxonomyDefinedPayload struct {
	Version string `json:"version"`
	Terms   []Term `json:"terms"`
}

type TaxonomyAmendedPayload struct {
	Version  string       `json:"version"`
	Changes  []TermChange `json:"changes,omitempty"`
	AddTerms []Term       `json:"add_terms,omitempty"`
	Decision string       `json:"decision,omitempty"`
}

type Mapping struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type SemanticMappingAddedPayload struct {
	Version  string    `json:"version"`
	Mappings []Mapping `json:"mappings"`
	Decision string    `json:"decision,omitempty"`
}

type DocRef struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type RoadmapImportedPayload struct {
	Version string   `json:"version"`
	Sources []DocRef `json:"sources"`
	Items   int      `json:"items"`
}

type RoadmapAmendedPayload struct {
	Version  string `json:"version"`
	Summary  string `json:"summary"`
	Decision string `json:"decision,omitempty"`
}

type BaselineProposedPayload struct {
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

type BaselineApprovedPayload struct {
	Version string `json:"version"`
	By      string `json:"by"`
}

type BaselineRejectedPayload struct {
	Version string `json:"version"`
	By      string `json:"by"`
	Reason  string `json:"reason,omitempty"`
}

type BaselineAcceptedPayload struct {
	Version string `json:"version"`
	By      string `json:"by"`
}

type ItemDef struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Kind      string   `json:"kind"`
	ParentID  string   `json:"parent_id,omitempty"`
	Criteria  []string `json:"criteria,omitempty"`
	Scope     string   `json:"scope,omitempty"`
	SourceRef string   `json:"source_ref,omitempty"`
	Aliases   []string `json:"aliases,omitempty"`
}

type TaskDefinedPayload struct {
	Task ItemDef `json:"task"`
}

type FieldChange struct {
	Field string `json:"field"`
	From  string `json:"from,omitempty"`
	To    string `json:"to"`
}

type TaskAmendedPayload struct {
	Task     string        `json:"task"`
	Changes  []FieldChange `json:"changes"`
	Reason   string        `json:"reason,omitempty"`
	Decision string        `json:"decision,omitempty"`
}

type DependencyChangedPayload struct {
	Task     string   `json:"task"`
	Depends  []string `json:"depends"`
	Decision string   `json:"decision,omitempty"`
}

type CriteriaAmendedPayload struct {
	Task     string   `json:"task"`
	Criteria []string `json:"criteria"`
	Decision string   `json:"decision,omitempty"`
}

type CoverageAmendedPayload struct {
	Command  string   `json:"command"`
	Tasks    []string `json:"tasks"`
	Decision string   `json:"decision,omitempty"`
}

type RoadmapSourceUpdatedPayload struct {
	Previous    []DocRef `json:"previous"`
	New         []DocRef `json:"new"`
	Fingerprint string   `json:"fingerprint"`
}

type PolicyPublishedPayload struct {
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

type ContextIssuedPayload struct {
	SnapshotID         string `json:"snapshot_id"`
	Task               string `json:"task"`
	GovernanceRevision int    `json:"governance_revision"`
	Fingerprint        string `json:"fingerprint"`
	TaxonomyVersion    string `json:"taxonomy_version"`
	RoadmapVersion     string `json:"roadmap_version"`
	PolicyVersion      string `json:"policy_version"`
}

type AgentSessionStartedPayload struct {
	Session string `json:"session"`
	Agent   string `json:"agent"`
	Task    string `json:"task"`
	Key     string `json:"key,omitempty"`
}

type ClaimPayload struct {
	Session  string     `json:"session"`
	Task     string     `json:"task"`
	Body     string     `json:"body,omitempty"`
	Files    []string   `json:"files,omitempty"`
	Test     *TestClaim `json:"test,omitempty"`
	LegacyID string     `json:"legacy_id,omitempty"`
}

type TestClaim struct {
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
	Output   string `json:"output,omitempty"`
	Suite    string `json:"suite,omitempty"`
}

type AgentPlanSubmittedPayload struct {
	Claim ClaimPayload `json:"claim"`
}
type AgentProgressSubmittedPayload struct {
	Claim ClaimPayload `json:"claim"`
}
type AgentFilesClaimedPayload struct {
	Claim ClaimPayload `json:"claim"`
}
type AgentTestsClaimedPayload struct {
	Claim ClaimPayload `json:"claim"`
}
type AgentBlockerReportedPayload struct {
	Claim ClaimPayload `json:"claim"`
}
type AgentFindingReportedPayload struct {
	Claim ClaimPayload `json:"claim"`
}

type ScopeChangeProposedPayload struct {
	Session   string          `json:"session"`
	Task      string          `json:"task"`
	Body      string          `json:"body"`
	Amendment json.RawMessage `json:"amendment,omitempty"`
	LegacyID  string          `json:"legacy_id,omitempty"`
}

type CompletionClaimSubmittedPayload struct {
	Session  string `json:"session"`
	Task     string `json:"task"`
	Body     string `json:"body,omitempty"`
	LegacyID string `json:"legacy_id,omitempty"`
}

type ObservationRecordedPayload struct {
	Repo   string `json:"repo"`
	Branch string `json:"branch,omitempty"`
	HEAD   string `json:"head,omitempty"`
	Clean  bool   `json:"clean"`
	Status string `json:"status,omitempty"`
	Note   string `json:"note,omitempty"`
}

type TestExecutionRecordedPayload struct {
	Command       []string `json:"command"`
	Workdir       string   `json:"workdir"`
	BinaryHash    string   `json:"binary_sha256"`
	ExitCode      int      `json:"exit_code"`
	OutputSHA     string   `json:"output_sha256"`
	Output        string   `json:"output,omitempty"`
	Truncated     bool     `json:"truncated"`
	Isolated      bool     `json:"isolated"`
	Source        string   `json:"source,omitempty"`
	SourceChanged bool     `json:"source_changed"`
}

type EvidenceValidatedPayload struct {
	Task   string  `json:"task"`
	Checks []Check `json:"checks"`
}

type Check struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail,omitempty"`
}

type AssessmentCreatedPayload struct {
	Assessment string        `json:"assessment"`
	Baseline   string        `json:"baseline"`
	Counts     []StatusCount `json:"counts"`
	Digest     string        `json:"digest"`
}

type StatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type DeviationIdentifiedPayload struct {
	Task   string `json:"task"`
	Detail string `json:"detail"`
}

type ReportRejectedPayload struct {
	Report string `json:"report"`
	Reason string `json:"reason"`
}

type ReportSupersededPayload struct {
	Report string `json:"report"`
	By     string `json:"by"`
}

type ScopeDecisionPayload struct {
	Proposal string `json:"proposal"`
	By       string `json:"by"`
	Reason   string `json:"reason,omitempty"`
}

type WorkAcceptedPayload struct {
	Task string `json:"task"`
	By   string `json:"by"`
	Note string `json:"note,omitempty"`
}

type WorkRejectedPayload struct {
	Task   string `json:"task"`
	By     string `json:"by"`
	Reason string `json:"reason,omitempty"`
}

type PromptPersistedPayload struct {
	PromptID string `json:"prompt_id"`
	Task     string `json:"task"`
	SHA256   string `json:"sha256"`
	Snapshot string `json:"snapshot,omitempty"`
}
