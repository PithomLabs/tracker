// Package domain holds Tracker's generic project/roadmap/evidence types.
// It imports nothing Miniapp-specific: project taxonomies live in data.
package domain

import (
	"fmt"
	"time"
)

// Item lifecycle statuses. Planned/implemented/verified/accepted are
// distinct timestamps on ItemAssessment, never one boolean.
const (
	StatusNotStarted            = "not-started"
	StatusInProgress            = "in-progress"
	StatusImplementedUnverified = "implemented-unverified"
	StatusVerified              = "verified"
	StatusBlocked               = "blocked"
	StatusDeviationReview       = "deviation-review"
)

// Baseline approval states. Proposed roadmaps are never treated as approved.
const (
	BaselineProposed = "proposed"
	BaselineApproved = "approved"
)

// Item roles: structural nodes organize the roadmap and are never work;
// actionable tasks are assessed, queued, and statused. Absent role (all
// records predating the distinction) means ACTIONABLE, preserving
// historical assessment/queue behavior exactly.
const (
	RoleTask    = "task"
	RoleSection = "section"
)

// Actionable reports whether the item is work under the role rule.
func (it RoadmapItem) Actionable() bool {
	return it.Role == "" || it.Role == RoleTask
}

// ValidateRole rejects unknown non-empty role values loudly; absent is
// valid (historical actionable).
func (it RoadmapItem) ValidateRole() error {
	switch it.Role {
	case "", RoleTask, RoleSection:
		return nil
	default:
		return fmt.Errorf("item %s: unknown role %q", it.ID, it.Role)
	}
}

// Agent report kinds (protocol rows 4-8).
const (
	ReportPlan       = "plan"
	ReportProgress   = "progress"
	ReportFiles      = "files"
	ReportTests      = "tests"
	ReportBlockers   = "blockers"
	ReportFindings   = "findings"
	ReportScope      = "scope-proposal"
	ReportCompletion = "completion"
)

// Project is one governed project and its local configuration.
type Project struct {
	Name           string          `json:"name"`
	Repos          []RepoRef       `json:"repos"`
	RoadmapSources []RoadmapSource `json:"roadmap_sources"`
	TestCommands   []TestCommand   `json:"test_commands"`
	PolicyVersion  string          `json:"policy_version"`
}

// RepoRef names one explicitly allowlisted local checkout.
type RepoRef struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Remote string `json:"remote"`
}

// RoadmapSource is one planning document harvested for the baseline.
type RoadmapSource struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// TestCommand is one owner-authorized command (argv-exact, no shell).
// Suggested commands come from probe drafts and must be confirmed by the
// owner (flag removed) before the executor will run them.
type TestCommand struct {
	Name      string   `json:"name"`
	Argv      []string `json:"argv"`
	Workdir   string   `json:"workdir"`
	Timeout   string   `json:"timeout,omitempty"`
	Suggested bool     `json:"suggested,omitempty"`
}

// RepoState is one observed checkout snapshot.
type RepoState struct {
	Project   string    `json:"project"`
	Repo      string    `json:"repo"`
	Path      string    `json:"path"`
	Remote    string    `json:"remote"`
	Branch    string    `json:"branch"`
	HEAD      string    `json:"head"`
	Clean     bool      `json:"clean"`
	Status    string    `json:"status_porcelain"`
	Note      string    `json:"note,omitempty"`
	Inspected time.Time `json:"inspected_at"`
}

// SourceDoc records one harvested document and its hash.
type SourceDoc struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// RoadmapItem is one generic node preserving source hierarchy and terms.
type RoadmapItem struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Kind      string   `json:"kind"`
	ParentID  string   `json:"parent_id,omitempty"`
	Children  []string `json:"children,omitempty"`
	DependsOn []string `json:"depends_on,omitempty"`
	Criteria  []string `json:"criteria,omitempty"`
	Scope     string   `json:"scope,omitempty"`
	SourceRef string   `json:"source_ref"`
	Aliases   []string `json:"aliases,omitempty"`
	Role      string   `json:"role,omitempty"`
}

// RoadmapBaseline is one versioned, approval-stamped roadmap snapshot.
type RoadmapBaseline struct {
	Project    string        `json:"project"`
	Version    string        `json:"version"`
	Status     string        `json:"status"`
	CreatedAt  time.Time     `json:"created_at"`
	ApprovedAt *time.Time    `json:"approved_at,omitempty"`
	Repos      []RepoState   `json:"repo_states"`
	Sources    []SourceDoc   `json:"sources"`
	Items      []RoadmapItem `json:"items"`
	Warnings   []string      `json:"warnings,omitempty"`
	// ValidationCoverage maps an authorized test-command name to the task
	// IDs its independent runs validate ("*" = every task, explicit
	// owner-approved project-wide opt-in only). Versioned with the
	// baseline: import seeds empty (nothing verified until the owner
	// approves coverage); changes flow through `coverage` amendments.
	ValidationCoverage map[string][]string `json:"validation_coverage,omitempty"`
}

// PromptRecord is one persisted dynamic prompt with full provenance.
type PromptRecord struct {
	ID          string    `json:"id"`
	Project     string    `json:"project"`
	Task        string    `json:"task"`
	CreatedAt   time.Time `json:"created_at"`
	SHA256      string    `json:"sha256"`
	RepoBase    string    `json:"repo_baseline"`
	RoadmapBase string    `json:"roadmap_baseline"`
	Policy      string    `json:"policy_version"`
	Body        string    `json:"body"`
}

// Session is one registered agent work session.
type Session struct {
	ID        string    `json:"id"`
	Agent     string    `json:"agent"`
	Project   string    `json:"project"`
	Task      string    `json:"task"`
	Key       string    `json:"key,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Report is one agent report of a given kind. ContextSnapshotID names the
// context the agent worked under; empty means pre-context history.
type Report struct {
	ID                string        `json:"id"`
	Session           string        `json:"session"`
	Kind              string        `json:"kind"`
	Body              string        `json:"body,omitempty"`
	Files             []string      `json:"files,omitempty"`
	Test              *TestEvidence `json:"test,omitempty"`
	ContextSnapshotID string        `json:"context_snapshot_id,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
}

// ContextSnapshot is one immutable authorized context issuance. Repo
// states are informational only and never enter the fingerprint: normal
// source-code movement must not invalidate governance context.
type ContextSnapshot struct {
	ID              string      `json:"id"`
	Project         string      `json:"project"`
	Task            string      `json:"task"`
	LedgerSeq       int         `json:"ledger_sequence"`
	GovRev          int         `json:"governance_revision"`
	Fingerprint     string      `json:"fingerprint"`
	TaxonomyVersion string      `json:"taxonomy_version"`
	RoadmapVersion  string      `json:"roadmap_version"`
	PolicyVersion   string      `json:"policy_version"`
	Baseline        string      `json:"baseline"`
	AssessmentID    string      `json:"assessment_id,omitempty"`
	Repos           []RepoState `json:"repos"`
	IssuedAt        time.Time   `json:"issued_at"`
}

// TestEvidence is one reported or observed test outcome.
type TestEvidence struct {
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
	Output   string `json:"output,omitempty"`
	Suite    string `json:"suite,omitempty"`
}

// ExecRecord is one local command execution with provenance. Commands
// always run in an isolated copy; Source names the pristine original and
// SourceChanged reports whether it differed before vs after (any change is
// external, since execution never touches it).
type ExecRecord struct {
	Name          string    `json:"name,omitempty"`
	Command       []string  `json:"command"`
	Workdir       string    `json:"workdir"`
	BinaryHash    string    `json:"binary_sha256"`
	StartedAt     time.Time `json:"started_at"`
	ExitCode      int       `json:"exit_code"`
	OutputSHA     string    `json:"output_sha256"`
	Output        string    `json:"output"`
	Truncated     bool      `json:"truncated"`
	Isolated      bool      `json:"isolated"`
	Source        string    `json:"source,omitempty"`
	SourceChanged bool      `json:"source_changed"`
	// WorktreeDigest identifies the exact effective worktree the command
	// executed against (content hash over the disposable copy, .git
	// excluded). Verification binds runs to the assessed state through
	// it; HEAD pins below are additional provenance, never sole identity.
	WorktreeDigest string            `json:"worktree_digest,omitempty"`
	Heads          map[string]string `json:"heads,omitempty"`
	Executor       string            `json:"executor,omitempty"`
}

// IndependentResult is one Tracker-executed validation attributed to a
// task. Unlike agent test claims, these runs execute in Tracker's
// disposable copies with recorded provenance, and only they can satisfy
// independent verification. Digest binds the run to the exact effective
// worktree it validated.
type IndependentResult struct {
	Project  string            `json:"project"`
	Task     string            `json:"task"`
	Name     string            `json:"name"`
	Command  []string          `json:"command"`
	ExitCode int               `json:"exit_code"`
	At       time.Time         `json:"at"`
	Digest   string            `json:"digest"`
	Heads    map[string]string `json:"heads,omitempty"`
	Executor string            `json:"executor,omitempty"`
}

// EvidenceItem is one independently observed evidence record.
type EvidenceItem struct {
	Kind     string      `json:"kind"`
	Repo     string      `json:"repo,omitempty"`
	Ref      string      `json:"ref,omitempty"`
	SHA256   string      `json:"sha256,omitempty"`
	Observed time.Time   `json:"observed_at"`
	Detail   string      `json:"detail,omitempty"`
	Exec     *ExecRecord `json:"exec,omitempty"`
}

// ItemAssessment is the verdict for one roadmap item.
type ItemAssessment struct {
	ItemID     string     `json:"item_id"`
	Status     string     `json:"status"`
	PlannedAt  *time.Time `json:"planned_at,omitempty"`
	ImplAt     *time.Time `json:"implemented_at,omitempty"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	Evidence   []string   `json:"evidence,omitempty"`
	Gaps       []string   `json:"gaps,omitempty"`
	Stale      []string   `json:"stale_reports,omitempty"`
	Note       string     `json:"note,omitempty"`
}

// Assessment is one full reconcilement pass over a project.
type Assessment struct {
	ID        string           `json:"id"`
	Project   string           `json:"project"`
	Baseline  string           `json:"baseline"`
	CreatedAt time.Time        `json:"created_at"`
	Items     []ItemAssessment `json:"items"`
	Unmapped  []string         `json:"unmapped_changes,omitempty"`
	Evidence  []EvidenceItem   `json:"evidence,omitempty"`
}
