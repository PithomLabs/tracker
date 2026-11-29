# PROMPT 001 — TRACKER: COMPREHENSIVE IMPLEMENTATION ROADMAP

## Role

Act as the Principal Software Architect, Engineering Director, and Implementation Planner for:

`github.com/PithomLabs/tracker`

Your task is to investigate the actual local development environment and produce a comprehensive, practical implementation roadmap for Tracker.

You are planning the implementation, not implementing the application.

Think like an architect responsible for delivering a working product under severe time constraints. Be thorough in understanding the existing systems, but avoid excessive planning ceremonies, speculative architecture, unnecessary abstractions, and documentation that does not help implementation.

The result must be an executable engineering roadmap that can subsequently be used by Tracker itself to govern its own development.

---

# 1. Product objective

Tracker is a generic, local-first software engineering governance and observability application.

Its purpose is to help users and coding agents keep software development aligned with an approved project roadmap.

Tracker must work with different software projects, repositories, programming languages, frameworks, cloud providers, development methodologies, and roadmap structures.

It must NOT be designed specifically around Miniapp Framework, Miniapp Studio, Go, Fly.io, Neon, or Class A–D.

Miniapp Framework and Miniapp Studio are the first monitored projects used to dogfood Tracker. Tracker is the third project: it must also monitor its own development.

## Two mandatory product requirements

**Requirement 1 — User-defined comprehensive roadmap**

Every project must have a relatively comprehensive roadmap appropriate to its goals and complexity.

The roadmap must be sufficiently structured to identify:

- Project objectives and intended outcomes.
- Workstreams or other organizational groupings.
- Phases, milestones, releases, or equivalent delivery structures.
- Deliverables and requirements.
- Dependencies and sequencing.
- Acceptance criteria and verification expectations.
- Approved scope, exclusions, and change history.

Do not require all projects to use the same roadmap hierarchy or terminology.

A project may use phases, epics, milestones, quarterly objectives, releases, work packages, or a combination. Tracker must interpret the structure supplied by the project owner.

**Requirement 2 — All planning documents under `plans/`**

The project's root `plans/` directory is the canonical location for:

- Roadmaps.
- Implementation plans.
- Work-package plans.
- Coding-agent prompts.
- Execution plans and results.
- Assessments.
- Engineering decisions and amendments.
- Project-related planning documents.

For Tracker itself, all of these must live under the root `plans/` directory of the Tracker repository.

Existing monitored repositories must not be reorganized just to fit Tracker. Discover and preserve their existing planning structures. Tracker's own generated planning artifacts always belong under `tracker/plans/`.

These two requirements are product invariants.

---

# 2. Locked product architecture

Use the following decisions as the governing baseline.

## 2.1 User interaction

The user communicates exclusively with their preferred coding agent:

- Codex.
- Claude Code.
- OpenCode.
- Other compatible coding agents.

Tracker has NO conversational interface and NO chat bar.

Tracker provides a read-only dashboard for the user.

The user must not need to interact with Tracker separately to manage engineering work. Decisions and instructions are communicated through the coding agent.

## 2.2 Tracker's responsibilities

Tracker has three primary responsibilities:

1. Provide coding agents with robust, dynamically assembled, versioned engineering instructions derived from approved project context.
2. Independently reconcile actual repository activity and verification evidence against the approved roadmap.
3. Give the user an accurate, consolidated view of engineering progress, codebase health, blockers, risks, and scope deviations.

Tracker is an engineering governance and observability service. It is not another coding agent and must not compete with the coding agent's reasoning or implementation responsibilities.

## 2.3 Communication interfaces

Use one shared Go domain/service layer.

- CLI: canonical operational interface for coding agents.
- MCP: complementary interface for compatible coding agents.
- HTTP API: shared service contract.
- UI: read-only GEA dashboard.

Do not implement separate business logic for CLI, MCP, HTTP, or UI.

The coding agent must be able to communicate bidirectionally with Tracker through structured operations.

Tracker must be able to provide task context and dynamically generated instructions, while receiving structured progress reports, plans, changed-file information, test results, blockers, and completion reports.

Do not hardcode support for a single coding-agent vendor.

## 2.4 Dynamic prompt governance

This is a primary product feature.

Use two layers:

**Permanent engineering policy**

Versioned instructions describing the general engineering principles, safety requirements, project-governance rules, documentation discipline, and reporting expectations.

**Dynamic task-specific prompt**

Assembled from the permanent policy and the current project context:

- Approved roadmap.
- Exact assigned requirement or work package.
- Acceptance criteria.
- Relevant plans and architectural decisions.
- Repository and branch context.
- Current HEAD SHA and working-tree state.
- Relevant implementation files.
- Existing failures and outstanding risks.
- Required tests and verification procedures.
- Explicit scope boundaries and non-goals.

Every generated prompt must be stored before it is used.

It must have a stable identifier, timestamp, content hash, project reference, repository baseline reference, roadmap reference, and policy version.

Do not continuously rewrite permanent engineering policy based on transient task context.

The prompt must be sufficiently precise to keep coding agents on an approved path without preventing them from investigating root causes or proposing necessary improvements.

## 2.5 Independent verification

Agent-reported status is not proof.

Tracker must independently inspect available evidence, including:

- Git history and working-tree changes.
- Source files and implementation structure.
- Tests and test outputs.
- Build and CI results where available.
- Project planning documents.
- Architectural decisions.
- Acceptance evidence.

Distinguish:

- Agent-reported progress.
- Observed implementation.
- Executed verification.
- Independently verified acceptance.
- Human-authorized completion.

The agent cannot approve its own scope expansion or independently declare its work accepted.

## 2.6 Dashboard

Use GEA:

`https://github.com/dashersw/gea`

Use the same visual design language, navigation structure, layout, typography, spacing, colors, and interaction conventions as the existing Miniapp Studio UI.

Inspect the actual local Miniapp Studio UI. Do not invent a different design system.

Initial dashboard views:

1. Portfolio overview.
2. Projects and repositories.
3. Roadmap progress.
4. Engineering assessments and evidence.
5. Scope deviations and risks.
6. Coding-agent activity.
7. Plans and prompts.

These are read-only views.

No chat bar, conversational interface, or user-facing mutation controls.

The dashboard must never imply that a feature or environment is operational when it is only planned or partially implemented.

## 2.7 Initial data integration

Use local filesystem and Git repositories only.

No Box connector in this POC.

No external project-management integrations.

No GitHub API dependency for the initial assessment. Local Git repositories are the primary implementation evidence source. Remote metadata may be considered a later extension.

The local repositories are authoritative for the initial assessment, including uncommitted changes. GitHub is not a substitute for inspecting the latest local codebase.

---

# 3. Initial dogfooding portfolio

Tracker must initially manage three projects.

### Project 1 — Miniapp Framework

Repository:

`github.com/PithomLabs/miniapp`

Local checkout should be discovered.

Purpose: assess the framework implementation against its own roadmap, plans, architecture decisions, tests, and acceptance evidence.

### Project 2 — Miniapp Studio

Repository:

`github.com/PithomLabs/miniapp-studio`

Local checkout should be discovered.

Purpose: assess Studio implementation against the Ultimate Roadmap and its related plans, prompts, decisions, code, and verification evidence.

### Project 3 — Tracker

Repository:

`github.com/PithomLabs/tracker`

Purpose: manage its own implementation against the Tracker roadmap.

Do not assume the three projects share the same roadmap structure.

## 3.1 Important Miniapp Studio roadmap input

Inspect the local copy of the document titled:

`Miniapp Studio — The Ultimate Roadmap`

Preserve its actual structure and terminology.

It contains, among other things:

- RT, T, S, E, H, and O engineering tracks.
- Phase 0–9 delivery sequencing.
- B0–B5 engineering milestones.
- R0–R8 RPA roadmap phases.
- Roadmap A: Engineering Studio.
- Roadmap B: Automation Operations Studio.
- F0 domain and tenancy contracts.
- Dependencies and acceptance evidence.

Do not flatten these relationships into a single generic backlog.

Represent them using Tracker's generic project/roadmap structure while preserving source references and relationships.

**Important status qualification:** the supplied Ultimate Roadmap identifies itself as a proposal for Project Owner ratification. Inspect the local repository for later ratification or amendments. Never assume it is approved merely because it is called the Ultimate Roadmap.

The existing roadmap's Miniapp-specific decisions, including Go, Miniapp, Fly.io, Neon, Class A–D, and the environment rules, belong to that project. They must not become hardcoded Tracker product assumptions.

---

# 4. Mandatory local investigation

Before designing the roadmap, inspect the real local environment.

Do not plan from memory, summaries, old public GitHub snapshots, or assumptions about what the repositories contain.

## 4.1 Discover local repositories

Find the local checkouts of:

- `miniapp`
- `miniapp-studio`
- `tracker`, if already initialized

Verify each repository using:

- Absolute path.
- Git remote URL.
- Current branch.
- HEAD SHA.
- Working-tree status.
- Existing `plans/` contents.
- Important documentation and architecture directories.
- Existing build/test commands.

Do not assume the repositories are in a particular parent directory.

If a repository cannot be located, record the blocker and the evidence needed to resolve it. Do not substitute the public GitHub default branch for the missing local checkout.

## 4.2 Inspect Miniapp Framework

Determine:

- Existing framework architecture and public contracts.
- Supported execution categories and capability contracts.
- Available CLI, MCP, and HTTP transport mechanisms.
- Authentication and authorization model.
- Evidence, approval, and effect mechanisms.
- Class D and DBOS-related capabilities and limitations.
- Existing development and testing conventions.
- Current architectural decisions and implementation state.

Do not introduce new framework abstractions unless Tracker demonstrably requires a supported contract that already does not exist.

## 4.3 Inspect Miniapp Studio

Determine:

- Existing application and service architecture.
- Existing local development and CLI interfaces.
- Available application integration mechanisms.
- Existing authentication, tenant, authorization, and evidence services.
- Existing MCP integration.
- Existing UI architecture and design system.
- Existing templates, screens, routes, navigation, CSS, and reusable UI components.
- How a new application or POC can be integrated with Studio without duplicating its control plane.
- Existing project/roadmap-related structures, if any.

The plan must respect the latest local Studio code, not assume that old public README descriptions remain current.

## 4.4 Inspect GEA

Inspect the actual GEA version, APIs, examples, and recommended Vite integration.

Use GEA as the UI framework. Do not substitute React, Vue, Svelte, or another framework.

Determine the simplest architecture for serving the GEA-built UI through the Tracker Go application and, where appropriate, integrating it into Miniapp Studio.

Do not invent GEA APIs. Pin versions and specify reproducible build commands.

## 4.5 Inspect Tracker's initial state

Determine whether the repository already contains code, plans, configuration, or previous architectural decisions.

Preserve valid work. Do not overwrite existing plans or assume a clean slate.

---

# 5. Generic domain and extensibility requirements

The implementation roadmap must produce a generic product.

Tracker must not contain built-in assumptions about:

- Miniapp.
- Miniapp Studio.
- Go.
- Fly.io.
- Neon.
- Class A–D.
- RT/T/S/E/H/O.
- B0–B5.
- R0–R8.
- Any one roadmap taxonomy.
- Any one software-development methodology.

These may appear in the initial project configuration and imported roadmap data, but not as hardcoded Tracker domain rules.

Consider a deliberately minimal generic model for:

- Projects.
- Repositories.
- Roadmaps.
- Roadmap items.
- Workstreams or groupings.
- Milestones and deliverables.
- Requirements.
- Dependencies.
- Acceptance criteria.
- Evidence.
- Plans.
- Decisions.
- Coding-agent sessions.
- Engineering assessments.

Do not overdesign these entities.

The data model must preserve:

1. Stable item identity.
2. Hierarchical relationships where present.
3. Cross-references and dependencies.
4. Original source document and location.
5. Original terminology.
6. Approval status and amendment history.
7. Evidence references.
8. The difference between planned, implemented, verified, and accepted.

Prefer a flexible roadmap representation with a small generic core and project-provided metadata over a large collection of hardcoded entities.

Markdown is the initial canonical planning format. Preserve original Markdown documents. Any normalized representation must link back to its source.

---

# 6. Required operational workflow

Design the implementation around this complete lifecycle.

### Step 1 — Workspace discovery

Tracker identifies configured local projects and repositories, captures Git state, and inventories relevant planning documents.

It operates read-only against monitored repositories.

### Step 2 — Roadmap discovery and import

Tracker identifies the project's roadmap and related planning materials.

It interprets the actual structure and prepares a normalized, traceable representation.

The user-approved roadmap baseline is explicit and versioned.

Do not silently treat a proposed roadmap as approved.

### Step 3 — Task selection and context assembly

A coding agent requests an approved task context.

Tracker returns the relevant roadmap item, acceptance criteria, dependencies, policies, architecture decisions, current repository state, and scope constraints.

### Step 4 — Dynamic prompt generation

Tracker assembles the task-specific prompt from the permanent policy and the relevant project context.

The exact prompt is persisted under `plans/` before use.

### Step 5 — Agent execution

The coding agent performs the implementation using its normal reasoning and development environment.

Tracker does not dictate which coding-agent provider must be used.

### Step 6 — Bidirectional reporting

The agent reports:

- Session and task identity.
- Implementation plan.
- Progress.
- Changed files.
- Important decisions.
- Tests executed.
- Test results.
- Blockers.
- Unexpected findings.
- Proposed scope changes.
- Completion claims.

Tracker records the reports and correlates them with independently observed repository changes.

### Step 7 — Independent evidence collection

Tracker inspects Git changes, files, test artifacts and other locally available evidence.

Agent reports must not substitute for independent evidence.

### Step 8 — Roadmap reconciliation

Tracker compares approved intent, actual implementation, reported work, and verification evidence.

Its status model must distinguish:

- Not started.
- In progress.
- Implemented, unverified.
- Verified.
- Blocked.
- Deviation review.

Do not invent weighted progress metrics or equate code volume with roadmap completion.

### Step 9 — Dashboard reporting

Present an honest portfolio and project health assessment.

Show evidence, freshness, unresolved uncertainties, missing tests, blockers, and scope deviations.

### Step 10 — Human-controlled continuation

The user discusses findings with the coding agent.

The coding agent can investigate and propose remediation. Tracker never authorizes a roadmap amendment or silently expands the task.

The user remains the authority.

---

# 7. Dynamic prompt and agent communication design

This is a critical workstream, not an afterthought.

The implementation roadmap must specify:

## 7.1 Permanent policy

A versioned engineering policy that covers:

- Root-cause investigation.
- Existing architecture preservation.
- Least privilege and security.
- Scope discipline.
- Testing and regression evidence.
- Documentation requirements.
- Honest reporting.
- Change control.
- No self-approval.
- No silent workarounds.
- No unnecessary dependencies or abstractions.

## 7.2 Prompt construction

Specify the prompt assembly process, the information sources, the stable identity and hashing strategy, and how prompts are persisted and later audited.

The prompt should be project-specific and task-specific without embedding project-specific assumptions in Tracker's core.

## 7.3 Agent protocol

Design the minimum useful protocol for:

- Agent/session registration.
- Task-context retrieval.
- Prompt retrieval.
- Implementation-plan registration.
- Progress reporting.
- Changed-file reporting.
- Test and verification reporting.
- Blocker reporting.
- Completion reporting.
- Scope-deviation proposals.

CLI is the canonical interface.

MCP exposes complementary tools over the same services.

HTTP is the shared contract.

Do not make Tracker responsible for launching or managing every possible coding-agent process in the initial POC.

Do not require a custom LLM or a proprietary agent runtime to use Tracker.

## 7.4 Failure handling

Include:

- Duplicate report submission.
- Interrupted agent sessions.
- Missing completion reports.
- Stale prompts.
- Repository changes after prompt generation.
- Branch changes.
- Conflicting agent reports.
- Invalid evidence references.
- Failed or inconclusive tests.
- Prompt-injection content in project documents or repository files.

A prompt is guidance, not an authorization boundary. Tracker's deterministic services enforce allowed task scope and data access.

---

# 8. Dashboard implementation

Use GEA and reproduce the existing Miniapp Studio design language.

Do not build an elaborate project-management UI.

The POC should provide the smallest coherent read-only dashboard that demonstrates the complete operating model.

Plan these screens:

1. Portfolio Overview — all projects and their assessed health.
2. Project Overview — each project's roadmap and repository status.
3. Roadmap Explorer — the project's actual hierarchy, regardless of its terminology.
4. Assessment — requirements, implementation status, evidence and confidence limitations.
5. Deviations — changes that require review.
6. Agent Activity — sessions, tasks, reports, blockers and generated prompts.
7. Plans and Prompts — inspect the locally stored planning records.

No chat bar.

No direct dashboard mutation controls.

No fake history, sample success presented as real evidence, or invented completion percentages.

For the first demo, real repository discovery and real assessment are more important than sophisticated visual polish.

---

# 9. Implementation roadmap to produce

Create a comprehensive but executable roadmap, organized into phases and work packages.

The roadmap should have explicit dependencies, deliverables, tests, exit criteria, and non-goals.

Use the following proposed sequencing as a starting hypothesis. Validate and revise it against the real local codebase.

## Phase 0 — Repository discovery and baseline

- Discover Tracker and both monitored repositories.
- Inspect the actual code and local documentation.
- Record the initial repository state.
- Identify reusable Miniapp Framework and Studio capabilities.
- Identify integration gaps and constraints.
- Freeze the initial Tracker MVP boundary.

Exit: a grounded baseline exists and the implementation plan reflects actual local state.

## Phase 1 — Tracker foundation and planning discipline

- Establish the Go module `github.com/PithomLabs/tracker`.
- Establish the canonical `plans/` structure.
- Create project configuration for local repositories.
- Implement safe workspace discovery.
- Implement repository metadata capture.
- Establish identifiers and provenance conventions.

Exit: Tracker can discover and describe its own workspace and the two monitored repositories.

## Phase 2 — Generic project and roadmap foundation

- Implement generic project and repository representations.
- Discover Markdown roadmaps.
- Interpret and preserve different roadmap hierarchies.
- Maintain source references and stable identities.
- Record approval status and versioned baselines.
- Support the initial Miniapp Framework, Miniapp Studio and Tracker roadmaps.

Exit: all three projects can be represented without Miniapp-specific rules in Tracker core.

## Phase 3 — Local evidence collection

- Git metadata and working-tree inspection.
- Changed-file inventory.
- Source-document references.
- Test command/result capture.
- Build and test evidence.
- Evidence provenance and timestamps.
- Read-only repository enforcement.

Exit: Tracker can show implementation evidence from actual local repositories.

## Phase 4 — Engineering policy and dynamic prompts

- Versioned permanent engineering policy.
- Task-context assembler.
- Relevant document and architecture retrieval.
- Dynamic prompt generation.
- Exact prompt persistence under `plans/`.
- Prompt identity, version, source references and hashing.
- Stale-context detection.

Exit: a coding agent receives a traceable and evidence-grounded task prompt.

## Phase 5 — Coding-agent communication protocol

- Canonical Tracker CLI.
- Task-context and prompt retrieval.
- Agent/session identity.
- Plan and progress reporting.
- File and test-result reporting.
- Completion and blocker reporting.
- MCP adapter.
- Shared service and authorization layer.

Exit: at least one real coding agent can use Tracker in both directions without introducing a vendor-specific dependency.

## Phase 6 — Deterministic roadmap reconciliation

- Map implementation to roadmap items.
- Validate evidence references.
- Distinguish agent claims from observed evidence.
- Calculate transparent status.
- Detect missing acceptance evidence.
- Detect unexplained code changes.
- Identify potential scope deviations.
- Generate assessment records.

Exit: Tracker produces a useful assessment of the two real repositories with inspectable evidence.

## Phase 7 — GEA dashboard

- Inspect and reuse Miniapp Studio design conventions.
- Establish GEA application structure and reproducible build.
- Serve the GEA UI through the chosen Go/Studio integration.
- Implement the read-only screens.
- Connect to real Tracker service data.
- Ensure UI status reflects actual evidence.

Exit: the user can inspect real portfolio, roadmap, evidence, agent and deviation information.

## Phase 8 — Dogfooding and self-monitoring

- Import the initial Framework roadmap.
- Import the initial Studio roadmap.
- Establish the Tracker roadmap.
- Run the first real three-project assessment.
- Generate a task-specific prompt for Tracker development.
- Execute a real coding-agent task using that prompt.
- Capture the returned implementation evidence.
- Reconcile the resulting implementation against Tracker's own roadmap.

Exit: Tracker demonstrates its own governing lifecycle.

## Phase 9 — Hardening and extension points

Identify, but do not automatically implement, future opportunities:

- Additional repository sources.
- Box or other document connectors.
- GitHub API metadata and CI integrations.
- Additional coding-agent adapters.
- More advanced evidence collectors.
- Automated recurring assessments.
- Durable engineering workflows.
- Richer reporting and historical comparisons.

These are future extension points. They must not expand the initial POC.

---

# 10. Architecture and integration boundaries to resolve

The plan must explicitly examine and recommend:

1. Whether Tracker runs as a standalone local Go service, an application integrated with Studio, or a standalone service using Studio's supported contracts.
2. How the Go service serves the GEA-built frontend.
3. How Tracker reuses Miniapp Framework contracts and Studio services without importing excessive internal implementation details.
4. How local repository paths and filesystem permissions are configured and restricted.
5. How planning files and assessment records are stored and updated.
6. Whether a database is necessary for the initial POC, or whether the simplest supported local persistence is sufficient.
7. Whether the existing Studio CLI or framework CLI can be reused without weakening the requirement that Tracker has its own coherent operational interface.
8. How CLI and MCP operations share identical authorization and validation.

For each material decision, give the simplest viable option, its tradeoff, and whether it needs Project Owner approval.

Do not invent new framework primitives simply to make Tracker work.

Do not build a second application platform, second execution engine, second identity system, or second design system.

Respect the boundary between GEA as the required Tracker UI framework and Miniapp as the application framework/runtime. Explain the integration boundary explicitly and check it against Miniapp Studio's governing architecture.

---

# 11. Security and safety requirements

The plan must address:

- Read-only access to monitored repositories.
- Strict filesystem path allowlisting.
- Path traversal and symlink protection.
- No arbitrary shell execution based on repository content.
- No exposure of environment variables, secrets, or credentials in prompts or reports.
- Untrusted repository documents and source files.
- Prompt-injection handling.
- Authentication and authorization for CLI, MCP and HTTP.
- Agent identity and task scoping.
- Evidence integrity and provenance.
- No self-approval.
- No autonomous roadmap modification.
- No cloud provisioning or mutation.
- No commits or pushes without separate explicit authorization.

The dashboard is read-only.

The initial POC must not access production credentials or perform live business effects.

---

# 12. Quality and acceptance strategy

Every phase must include verification appropriate to its scope.

At minimum, plan:

- Unit tests for roadmap and evidence parsing.
- Tests for different roadmap structures.
- Tests for stable identity and source traceability.
- Tests proving that Miniapp-specific concepts are not required by generic Tracker core.
- Filesystem security tests.
- Tests proving monitored repositories cannot be modified by Tracker.
- Git inspection tests covering dirty and clean repositories.
- Prompt-generation determinism and provenance tests.
- Stale-prompt detection tests.
- Duplicate and interrupted agent-report tests.
- Evidence validation tests.
- Reconciliation tests with both positive and negative cases.
- GEA build and UI integration checks.
- End-to-end dogfooding assessment against all three repositories.

Require the actual repository's existing formatting, vetting, build and test conventions to be respected.

Do not invent test outcomes. Do not mark a phase complete merely because its code was written.

---

# 13. Strict non-goals for the initial POC

Do not include the following in the initial implementation:

- General-purpose issue tracker replacement.
- Full project-management suite.
- Box connector.
- Cloud-based repository indexing service.
- Hosted multi-tenant Tracker SaaS.
- Autonomous code modification or PR merging.
- Autonomous roadmap amendment.
- Autonomous deployment.
- Generalized workflow engine.
- Built-in Miniapp/Studio-specific roadmap entities.
- Built-in Class A–D policy logic.
- Mandatory coding-agent provider or LLM.
- Sophisticated predictive estimates.
- AI-generated progress percentages without evidence.
- Elaborate UI beyond the required dashboard.
- Speculative marketplace or connector ecosystem.

Tracker must be useful before it is complete.

---

# 14. Required planning deliverables

All deliverables must be placed under the Tracker repository root `plans/`.

Create a small, coherent set of planning documents. Do not generate dozens of separate documents unnecessarily.

Required:

### A. `plans/implementation-roadmap.md`

The canonical comprehensive implementation roadmap.

It must include:

- Product definition.
- Scope and non-goals.
- Architectural overview.
- Generic domain model.
- Agent interaction and prompt governance.
- Repository and evidence workflow.
- GEA dashboard scope.
- Integration boundaries.
- Phase and work-package sequencing.
- Dependencies.
- Deliverables.
- Acceptance criteria.
- Security and quality strategy.
- Dogfooding strategy.
- Risks and unresolved decisions.
- Post-POC roadmap.

### B. `plans/architecture.md`

The proposed architecture, key boundaries, data flow, interfaces, and integration decisions.

Keep this focused. Do not reproduce the whole implementation roadmap.

### C. `plans/acceptance-matrix.md`

Map the product requirements and roadmap phases to specific verifiable tests and evidence.

Clearly distinguish planned, implemented, verified, and owner-accepted states.

### D. `plans/initial-baseline.md`

Record what was actually discovered in the three local repositories:

- Paths.
- Remotes.
- Branches.
- HEAD SHAs.
- Dirty/clean status.
- Existing roadmap and planning documents.
- Reusable capabilities.
- Important gaps.
- Source references.

Do not claim unavailable evidence.

### E. `plans/decisions.md`

Record only material decisions and unresolved questions.

For each decision include the context, options, recommendation, consequence and whether owner approval is required.

### F. `plans/prompts/prompt001.md`

Store the exact text of this received prompt before conducting the planning work.

### G. `plans/execution/prompt001_plan.md`

Record a concise plan for this planning task itself.

### H. `plans/execution/prompt001_result.md`

Record what was actually inspected and produced, including incomplete work and unresolved facts.

Do not duplicate large sections across these files. `implementation-roadmap.md` is canonical.

If a needed document already exists, inspect and preserve it rather than overwriting it. Amend existing documents only where clearly appropriate and document the reason.

---

# 15. Execution instructions

1. Start by creating or validating the required `plans/` structure.
2. Save the exact prompt as `plans/prompts/prompt001.md`.
3. Write the concise execution plan as `plans/execution/prompt001_plan.md`.
4. Discover and inspect the actual local repositories.
5. Read the relevant planning and architecture documents.
6. Inspect the existing GEA integration requirements and Miniapp Studio UI.
7. Produce the implementation roadmap and supporting documents.
8. Cross-check every proposed phase against the actual local codebase.
9. Check that all generic requirements remain generic.
10. Ensure every planned Tracker artifact is located under `plans/`.
11. Write the execution result and remaining questions.

Do not implement application code during this task.

Do not modify the Miniapp Framework or Miniapp Studio repositories.

Do not commit, push, deploy, provision infrastructure, alter databases, or perform cloud mutations.

Planning files may be created or updated only inside the Tracker repository's `plans/` directory.

If a material fact cannot be verified, mark it UNVERIFIED and state what evidence would resolve it.

Do not ask the Project Owner unnecessary questions. Make the simplest defensible proposal, identify assumptions, and reserve genuinely consequential decisions for owner review.

---

# 16. Final quality test

Before concluding, answer these questions explicitly in the result report:

1. Can Tracker support a project whose roadmap has no resemblance to Miniapp Studio's roadmap?
2. Can it preserve a complex roadmap with multiple workstreams, phases, dependencies and cross-references?
3. Can all planning artifacts be kept under `plans/`?
4. Can a coding agent receive a dynamically assembled, versioned, traceable prompt?
5. Can the agent report progress and evidence back to Tracker?
6. Can Tracker independently verify the reported work?
7. Can it identify unexplained changes and potential scope deviations without falsely labeling all unplanned code as scope creep?
8. Can the user inspect the results without a Tracker chat interface?
9. Can GEA provide the Miniapp Studio visual experience?
10. Can Tracker monitor itself without entering an infinite self-assessment loop?
11. Can the initial POC operate using only local repository and filesystem access?
12. Can the first working vertical slice be delivered without waiting for the complete Miniapp Framework or Miniapp Studio roadmap?

If any answer is no, revise the plan or explicitly record the limitation.

## Final instruction

Produce a comprehensive roadmap, but do not turn this into an architectural research project.

The roadmap should get us from the actual local starting state to a working Tracker POC as directly as possible.

Prioritize:

- Generic architecture.
- Local-first operation.
- Dynamic prompt governance.
- Bidirectional coding-agent communication.
- Independent evidence-based assessment.
- GEA dashboard.
- Self-dogfooding.

**The ultimate demonstration is simple: Tracker helps govern the development of Miniapp Framework, Miniapp Studio, and Tracker itself, while remaining a generic product capable of governing other software projects without changing its core implementation.**

Stop after producing and cross-checking the planning deliverables. Await a separate implementation authorization.