The completion report confirms that dependency closure is already included in context fingerprinting, but it does not demonstrate a dependency-aware task queue. It also records that the 16-process concurrency test was run live but not committed as a permanent regression test.&#x20;

append-only-governance-result.md



This prompt closes those gaps while requiring the coding agent to inspect what already exists before adding anything. It also checks the minimal project overview and task lifecycle we discussed, without reopening the architecture.

# Implementation Prompt — Tracker Final Task Management Requirements

You are the senior Go engineer implementing the final, narrowly scoped requirements for Tracker at `github.com/PithomLabs/tracker`.

## Objective

Complete Tracker's lightweight, agent-native project task management by ensuring that:

1. Task dependencies are explicitly represented, governed, and enforced.
2. Agents can retrieve a dependency-aware queue of eligible tasks.
3. Humans can see a concise overview of project execution and task lifecycle.
4. Multi-process ledger concurrency has a permanent automated regression test.

This is a targeted completion task, **not an architecture redesign**. The append-only governance implementation (WP0–WP8) is complete and is the established baseline.

## First: inspect before changing anything

Inspect the actual implementation, especially:

- `plans/execution/append-only-governance-result.md`
- `plans/decisions.md`
- `README.md` and `DEV.md`
- Task domain models, projections, reconciliation and readiness logic
- Existing dependency events and proposal amendment kinds
- CLI, MCP and HTTP operation contracts
- Existing dashboard views and project/task lifecycle presentation
- Existing ledger concurrency tests

Determine exactly what is already implemented and what is missing.

Do not duplicate existing functionality, introduce competing concepts, or assume that a feature is absent merely because it is not mentioned in the completion report.

## 1. Task dependency management

Implement or complete first-class task prerequisite tracking.

Requirements:

- A task can declare one or more prerequisite tasks.
- Dependencies must reference valid tasks within the same project.
- Reject self-dependencies, duplicate dependencies, invalid references and circular dependency graphs.
- Validate the complete transitive dependency graph, not just direct relationships.
- Preserve dependency definitions through the existing append-only ledger and projection architecture.
- Reuse the existing `DependencyChanged` event and structured proposal/amendment mechanism where available. Do not introduce a parallel mutation mechanism.
- Agents may propose dependency changes but cannot directly modify authoritative dependencies.
- Only an owner-approved proposal may change the authoritative dependency graph.
- Rejected or deferred proposals must not alter dependency state.
- Dependency changes must affect the relevant context fingerprints and staleness determination, including affected downstream tasks.

**Completion semantics:** A prerequisite is satisfied only when its work has been independently verified and explicitly accepted by the human owner. An agent's completion claim, passing test report, or unaccepted verification must not silently unblock dependent work.

Dependency readiness must be derived from ledger state. Do not add manually maintained readiness flags.

## 2. Dependency-aware task queue

Implement the canonical read-only CLI operation:

`tracker queue --project <project-id>`

The queue must be computed from authoritative ledger state and its rebuildable projections. It must not maintain a separate task-status database or mutable queue.

The queue must distinguish:

- **Ready:** approved tasks whose prerequisites have all been accepted and which have no unresolved blockers.
- **In progress:** tasks already being worked on, with their current state visible.
- **Waiting / blocked:** tasks that cannot proceed, with the exact prerequisite tasks or unresolved blockers identified.
- **Completed / accepted:** tasks whose work has passed verification and received owner acceptance.

The queue must:

- Exclude unapproved scope from actionable work.
- Never make a task eligible while any prerequisite remains unaccepted.
- Explain why a task is blocked and identify the blocking task IDs.
- Reflect approved dependency changes immediately after projection/reconciliation.
- Preserve existing task ordering or roadmap ordering where available. Do not invent a priority system.
- Remain read-only.
- Return deterministic results for identical ledger state.

Expose the underlying operation through the existing shared service layer and appropriate CLI, MCP and HTTP adapters, preserving transport parity. Do not implement separate business logic in each adapter.

Do not add assignment management, scheduling, sprint planning or other project-management machinery.

## 3. Minimal project overview and task lifecycle

Audit the existing dashboard and lifecycle reconciliation before changing them.

If equivalent functionality already exists, preserve it. Otherwise, add only a compact project overview to the existing read-only dashboard.

The overview should communicate:

- Project identity and current approved roadmap/baseline revision.
- Total tasks and counts by meaningful derived state.
- Ready tasks and currently blocked tasks.
- Tasks awaiting verification or owner acceptance.
- Latest assessment and material open deviations.
- Recent owner decisions or approved scope changes.

Task lifecycle must remain derived from append-only events and evidence, not manually editable dashboard fields.

Preserve the existing lifecycle semantics and reconciliation rules. The intended conceptual progression is:

`proposed → approved/ready → in progress → reported complete → verified → accepted`

Blocked, rejected and deferred outcomes must remain distinguishable. Do not collapse agent-reported completion, independent verification and owner acceptance into one status.

The dashboard remains read-only. Humans make governance decisions through existing owner-authorized operations.

## 4. Permanent multi-process concurrency regression test

The implementation report documents a successful live test with 16 concurrent CLI processes, but that test is not yet committed as a permanent automated regression test.

Convert that validation into a repeatable test in the repository.

Requirements:

- Launch multiple independent processes appending to the same project's ledger.
- Exercise the actual cross-process file-locking path, not merely goroutines sharing one process.
- Verify that every successful append is present exactly once.
- Verify sequence continuity, hash-chain integrity and final ledger head.
- Verify that no records are truncated, corrupted or silently lost.
- Make the test deterministic and suitable for normal CI execution.
- Respect the existing Linux/flock platform requirement and clearly handle unsupported platforms without pretending the test ran.

Reuse existing test infrastructure where practical. Do not add a test framework dependency without a compelling reason.

## 5. Testing and acceptance criteria

Add permanent tests covering at least:

**Dependencies**

- Valid direct and transitive dependencies.
- Invalid and cross-project references.
- Self-dependency and cycle rejection.
- Owner approval versus agent proposal authority.
- Rejection/defer leaves authoritative state unchanged.
- An unaccepted prerequisite blocks dependents.
- Explicit owner acceptance makes the dependent eligible.
- Dependency amendments stale affected contexts while preserving report history.

**Queue**

- Ready, in-progress, waiting, blocked and accepted task classification.
- Unapproved tasks are excluded from actionable work.
- Exact blocking prerequisite IDs are returned.
- Approved dependency changes update queue results.
- Identical ledger state produces deterministic queue output.
- CLI, MCP and HTTP produce equivalent results.

**Lifecycle and overview**

- Displayed states derive from authoritative events and evidence.
- Reported completion is not mistaken for verification.
- Verification is not mistaken for owner acceptance.
- Dashboard remains read-only.

**Ledger concurrency**

- Permanent multi-process append test as described above.

Run the full validation suite, including:

- `gofmt`
- `go vet ./...`
- `go test -count=1 ./...`
- Relevant race tests
- Ledger verification
- CLI/MCP/HTTP parity tests
- Live dogfood assessment against the available local projects

Report exact commands and results. Do not claim a check passed unless it was actually executed.

## 6. Strict scope boundaries

Do not introduce:

- A database or database server.
- A separate task-management persistence layer.
- A second source of truth for task status.
- Gantt charts, sprint planning or Kanban workflow machinery.
- Time estimates, timesheets, scheduling or resource allocation.
- Budgets, staffing or assignment management.
- Automatic rescheduling or autonomous project decisions.
- Conversational interfaces, chat features, push notifications or agent nagging.
- Miniapp/Studio-specific taxonomy or assumptions in Tracker's generic core.

Tracker remains:

- Local-first.
- Filesystem-backed.
- Append-only for authoritative governance state.
- Generic and project-taxonomy-neutral.
- Agent-native, with pull-based agent interaction.
- Human-governed for approval and acceptance.
- Read-only at the dashboard boundary.

**Do not modify monitored repositories.** Their contents remain read-only to Tracker.

Do not commit or push changes. The working tree is the deliverable.

## 7. Documentation and final report

Update the relevant documentation and add a focused implementation record under `plans/execution/`.

The report must state:

1. What was already implemented before this task.
2. What was missing.
3. What was implemented or changed.
4. The dependency and readiness semantics.
5. How an agent retrieves and acts on its task queue.
6. How a human sees project progress and makes decisions.
7. Permanent tests added and exact validation results.
8. Remaining limitations or deviations.

Keep changes small and traceable. Do not reopen or rewrite the completed WP0–WP8 implementation plan.

## Execution instruction

Proceed autonomously. Do not ask routine clarification questions or stop for ordinary implementation decisions. Investigate root causes, implement durable solutions, and add regression tests that establish the required invariants.

Do not begin an adversarial code review as part of this task. Complete the implementation, document the evidence and leave the working tree ready for a separate adversarial review.

**Definition of done:** Tracker has authoritative, owner-governed task dependencies; a deterministic dependency-aware agent queue; a minimal human-readable project overview and derived task lifecycle; and a committed automated test proving cross-process append safety. All existing governance invariants and tests remain green.

After this implementation, the separate adversarial review should challenge the dependency graph, readiness semantics, queue eligibility, governance boundaries, and concurrency guarantees—not reopen the already completed architecture.