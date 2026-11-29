No clarification is needed. I recommend making the **Project Overview the central landing screen**, with the existing views serving as focused drill-downs. The goal is to understand project health, work readiness, dependencies, evidence, and decisions without turning Tracker into another project-management dashboard.

# Addendum Prompt — Tracker Project Overview and Dashboard UX

You are the senior product designer and frontend engineer for Tracker, working in the existing repository at `github.com/PithomLabs/tracker`.

## Objective

Revise Tracker's dashboard into a well-rounded, high-signal view of the entire engineering project's state.

A human should be able to open Tracker and quickly understand:

1. What is the project, and what approved plan or baseline governs it?
2. How much work is approved, underway, blocked, awaiting verification, or accepted?
3. What can agents work on next?
4. What dependencies are preventing progress?
5. What has actually been observed and independently verified?
6. What needs human attention or a governance decision?
7. Is the project progressing consistently with its approved intent?

Tracker is an AI-native engineering governance and observability system. Its interface must serve both humans overseeing the project and external coding agents consuming its authoritative state.

**This is a focused dashboard and information-architecture improvement, not a redesign of Tracker's backend or an expansion into a general-purpose project-management product.**

## 1. Inspect the existing interface first

Before changing anything, inspect:

- All existing dashboard screens and their navigation.
- The existing seven-view information architecture.
- The Studio Focus Console visual language and established design tokens.
- Existing GEA components, stores, service APIs and dashboard endpoints.
- Loading, empty, error and success states already implemented.
- The new or forthcoming dependency-aware task queue and task lifecycle service contracts.

Preserve the existing visual language, typography, spacing, component conventions and established design tokens.

Do not replace the UI framework, introduce another component library, or duplicate existing functionality. Improve the existing information architecture and consolidate redundant presentations where appropriate.

## 2. Make Project Overview the primary landing screen

Create a clear project overview that provides a complete snapshot without requiring the user to navigate several screens.

### A. Project identity and governance

Show:

- Project name and identity.
- Monitored repositories.
- Current approved roadmap or baseline.
- Baseline and taxonomy versions.
- Current ledger sequence and governance revision.
- Latest assessment and its timestamp.
- Project setup/adoption state where supported by existing events.

Clearly distinguish proposed or imported material from approved authoritative project state.

### B. Execution health

Provide a compact summary of tasks using the actual derived lifecycle states:

- Not started.
- Ready.
- In progress.
- Blocked or waiting on dependencies.
- Reported complete but not independently verified.
- Verified but awaiting owner acceptance.
- Accepted.

Use the existing reconciliation semantics. Do not invent new statuses or manually maintain counts.

Counts must be calculated from authoritative ledger projections and service results.

Do not present a simplistic completion percentage as the sole measure of project health. A project with many agent-reported completions and few accepted tasks must not appear fully complete.

### C. Next available work

Give the agent-ready task queue prominent visibility.

Display:

- Ready tasks in existing roadmap order.
- Task ID and title.
- Relevant phase, work package or project-specific classification.
- Short description of the expected outcome.
- Prerequisite status.
- Any unresolved blocker.
- Current execution state.

The UI must consume the same canonical queue operation as `tracker queue --project <id>`.

Do not recreate queue eligibility, dependency evaluation or task readiness logic in frontend code.

The queue is informational and read-only. Agents continue to retrieve work and context through Tracker's CLI, MCP or HTTP interfaces.

### D. Dependencies and blockers

Make task dependencies understandable at both project and individual-task levels.

Provide:

- A compact overview of blocked tasks.
- The exact prerequisite tasks preventing each task from becoming ready.
- Visibility into direct and transitive dependency relationships.
- Clear distinction between a prerequisite that is in progress, reported complete, verified, and accepted.
- Navigation from a blocked task to its prerequisites and vice versa.

For dependency visualization, prefer a compact dependency map or focused dependency tree.

Do not render an enormous graph indiscriminately. Provide a task-focused view showing the relevant dependency chain and blockers. For larger graphs, use a readable hierarchical list or table.

A dependency is satisfied only when the prerequisite has been independently verified and explicitly accepted by the owner.

Never imply that an agent's completion claim alone unblocks dependent work.

### E. Evidence and verification

Make the distinction between the following concepts immediately understandable:

- **Reported:** what the coding agent claims.
- **Observed:** what Tracker independently sees in the repository or artifacts.
- **Verified:** what Tracker's own validation establishes.
- **Accepted:** what the human owner explicitly approves.

Show these states in task details and relevant project summaries.

Provide quick visibility into:

- Latest task-linked test results.
- Relevant repository observations.
- Files changed or unmapped observations, where available.
- Stale contexts and reports.
- Verification gaps.
- Material deviations between approved intent and observed work.

Do not equate an agent-reported test result with Tracker's independent verification.

### F. Needs human attention

Provide a focused section for items requiring owner attention:

- Scope and dependency proposals awaiting resolution.
- Work awaiting explicit acceptance.
- Important unresolved blockers.
- Verification failures.
- Material deviations from approved scope.
- Stale contexts requiring reconciliation.
- Baseline decisions awaiting approval, where applicable.

Each item should explain why attention is needed and link to the relevant task, evidence or assessment.

The dashboard remains read-only. Do not add approval, acceptance, rejection, scope-editing or dependency-editing controls. These decisions remain in existing owner-authorized operations.

### G. Project history and decisions

Expose a concise recent activity timeline derived from ledger events.

Prioritize meaningful governance and engineering events:

- Baseline and roadmap approvals.
- Approved scope or dependency changes.
- Agent sessions and task reports.
- Repository observations.
- Independent test and verification results.
- Assessments and deviations.
- Owner acceptance decisions.

This is a governance history, not a transcript of external coding-agent conversations. Do not overload the overview with every low-level event. Provide access to the detailed ledger history separately.

### H. Repository health

Show the state of monitored repositories:

- Repository identity and location.
- Observed branch and HEAD.
- Last observation time.
- Working-tree changes or source drift.
- Relevant observation freshness.

Clearly distinguish repository state from approved governance state. Code changes must not silently alter the approved roadmap or task definitions.

## 3. Task detail view

Ensure every task has a coherent detail view that brings together:

- Task description and approved requirements.
- Acceptance criteria.
- Phase/work-package classification using the project's own taxonomy.
- Direct and transitive dependencies.
- Current derived lifecycle state.
- Agent sessions and submitted reports.
- Observed files and repository evidence.
- Independent test and verification results.
- Open blockers, proposals and deviations.
- Context snapshot and staleness information.
- Human acceptance history.

A human should be able to understand why a task has its current status without reconstructing the history manually.

Do not add a conversational chat interface.

## 4. Navigation and information hierarchy

Use the Project Overview as the entry point.

Retain and improve existing focused views rather than creating a large number of new sections.

The experience should support this natural progression:

**Project Overview → Work Queue → Task Detail → Dependencies and Evidence → Assessment and Governance History**

Avoid duplicated information across screens. Use consistent status labels and cross-links.

The project overview should make important information visible immediately, while task-specific details remain available through focused drill-downs.

## 5. Design principles

The interface must be:

- **High signal:** emphasize actionable project information over decorative analytics.
- **Agent-native:** make eligible work, task context and blockers easy to understand.
- **Human-friendly:** provide enough context for an owner to understand project health and make decisions.
- **Evidence-oriented:** visibly separate claims, observations, verification and acceptance.
- **Taxonomy-neutral:** display each project's own terminology without hardcoding Miniapp or Studio-specific classifications.
- **Read-only:** do not create a second governance control plane.
- **Compact:** avoid visual clutter, oversized cards, excessive charts and redundant status indicators.
- **Consistent:** use the established Studio Focus Console design language and existing GEA design tokens.

Do not add Gantt charts, sprint boards, Kanban workflows, timesheets, resource allocation, budgets, scheduling or elaborate project-management widgets.

## 6. Data and architecture constraints

- Consume authoritative data from Tracker's existing service layer and read-only dashboard APIs.
- Add only the minimal read-only service/API support genuinely required by the revised interface.
- Never duplicate task lifecycle, queue eligibility, dependency resolution or reconciliation rules in the frontend.
- Never write authoritative project state from the dashboard.
- Never introduce a new database, persistence layer or frontend-owned status store.
- Preserve append-only governance semantics.
- Preserve the generic core and project-specific semantic contracts.
- Preserve the existing security and authorization boundaries.
- Do not modify monitored repositories.

## 7. Validation

Test the dashboard against representative project states:

1. Newly registered project with an imported but not yet approved baseline.
2. Approved project with several ready tasks.
3. Project with dependent tasks blocked by unfinished prerequisites.
4. Project with agent-reported completion awaiting independent verification.
5. Project with verified work awaiting owner acceptance.
6. Project with accepted tasks and newly eligible dependent tasks.
7. Project with rejected or deferred proposals.
8. Project with stale contexts, failed tests or material deviations.
9. Project with multiple repositories and different observed states.

Verify:

- All counts and statuses agree with Tracker's authoritative service results.
- Queue contents agree with the canonical queue operation.
- Dependency relationships and blocking reasons are correct.
- Reported, observed, verified and accepted states remain distinct.
- Dashboard interactions cannot mutate authoritative governance state.
- Existing dashboard functionality remains intact.
- All screens have appropriate loading, empty, error and success states.
- The layout works on desktop and smaller screens.

Run relevant frontend builds, backend tests, API tests and dashboard smoke tests. Report the exact commands and results.

## 8. Deliverables

Update the existing dashboard implementation and relevant documentation.

Add an implementation report under `plans/execution/` describing:

- Existing interface inspected.
- Information-architecture changes.
- Screens and components revised.
- Data sources and service contracts consumed.
- Any minimal read-only backend/API changes.
- Tests and validation evidence.
- Remaining limitations.

Do not commit or push changes. The working tree is the deliverable.

## Execution instructions

Proceed autonomously without routine clarification questions. Make sensible design decisions consistent with the existing product and implementation.

Do not reopen the completed append-only governance architecture or redesign the backend.

The objective is a polished, coherent project cockpit—not a collection of unrelated dashboard widgets.

**Definition of done:** A human can open Tracker and understand the project's approved intent, execution health, available work, dependencies, blockers, evidence, verification gaps, repository state and decisions requiring attention. An agent can identify eligible work through the same authoritative queue. The UI remains compact, generic, read-only and faithful to Tracker's governance model.

**My design recommendation:** prioritize the overview, queue and task detail experience. Those three surfaces should answer most day-to-day questions; the remaining views provide audit depth rather than competing dashboards.