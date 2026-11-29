## prompt

I want to clarify how Tracker communicates with coding agent to evaluate the code assessment, here is the coding agent reply, is this sound?

The shape: request/response, three transports, one service

  Every exchange is a synchronous call into the same service methods — CLI subcommands (canonical), MCP tools over stdio (for MCP-capable
  agents), and HTTP POSTs share all logic and one credential. There are no persistent connections, no callbacks, and no push: whichever side
  wants something asks for it. The agent polls; Tracker never taps it on the shoulder.

  The evaluation conversation, in order

  1. Assignment (Tracker → agent). Agent calls get-context / get-prompt for a task ID and receives the requirement, criteria, dependencies,
     repo state at a pinned HEAD, scope boundaries, and the binding policy. The exact prompt bytes are persisted first, so both sides can
     later point at what was actually asked.
  2. Work claims (agent → Tracker). As it works, the agent files reports: plan, progress, claimed files, claimed test runs with exit codes and
     output, blockers, findings, scope proposals, completion. Each gets an ID receipt. These are claims, stored verbatim.
  3. Independent evaluation (Tracker alone — no agent involved). On assess, Tracker re-inspects the repos itself, diffs against the baseline
     HEAD, runs the authorized test commands in isolated copies, and reconciles per the fixed precedence rules. The agent is not consulted,
     cannot inject into this step, and its claims count only where independent evidence corroborates them.
  4. Verdict (Tracker → agent). get-assessment returns per-item statuses, evidence references, explicit gaps ("no passing tests linked",
     "completion claim not independently verified"), and the unmapped-changes list. That gaps list is effectively Tracker questioning the
     agent — it's the entire "what would change my mind" set, in machine-readable form.
  5. Follow-up (agent → Tracker, optional rounds). The agent reads the gaps and responds with more reports — the missing test run, a findings
     note explaining an unmapped file, a scope proposal for genuinely new work. Each assess after that recomputes from all inputs; history is
     preserved as snapshot + append-only reports, so the conversation has a full transcript.

  What's deliberately absent

  • Tracker never asks free-form questions and never debates; if something isn't in the gap list, it isn't being asked.
  • The agent never sees "reasoning" — there is none, just deterministic rules applied to stated inputs, which is what makes verdicts
    reproducible and auditable.
  • Nothing is push-based, so nothing can interrupt or nag; the cost is that someone must invoke assess (you, the agent, or eventually a
    scheduler).

  So in one line: Tracker assigns through prompts, listens through reports, judges alone from evidence, and publishes verdicts-with-gaps that
  the agent answers with further reports. Standing by — say the word if you want the four-piece package from my last message, a different
  slice, or more design first.

◆ Recap: Goal is documenting Tracker to agent evaluation communication, now paused after design explanation. Next action is await user
         approval to proceed.
        
## answer

**Yes. The communication model is fundamentally sound for the Tracker POC.** I would keep it. It is a practical, deliberately simple design: one service, three ways to call it, an agent that pulls work and submits reports, and Tracker that independently evaluates the repository rather than trusting the agent's claims.

The most important architectural principle is exactly right:

**The coding agent reports what it did; Tracker determines what the evidence proves.**

I would not introduce chat, free-form questioning, push notifications, or a conversational agent inside Tracker. Those would add complexity without improving the core evaluation loop.

There are, however, a few details worth correcting so the implementation doesn't accidentally overstate what it proves.

## **What I would refine**

**1. Distinguish the logical protocol from the transport lifecycle.**

The statement “no persistent connections” is slightly inaccurate for MCP over stdio. An MCP client normally launches a server subprocess that can remain alive and exchange multiple request/response messages over stdin/stdout. That does not mean Tracker maintains a conversational relationship with the agent.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



I'd describe it as:

> No server-initiated work, callbacks or application-level push. Every operation is initiated by the agent and references explicit task and session IDs. MCP may maintain a long-lived stdio process, but the application protocol remains request/response.

**2. Make the four assessment states precise.**

These are not simply four sequential statuses. They represent different kinds of evidence and authority.

| State    | Meaning                                                                           |
| -------- | --------------------------------------------------------------------------------- |
| Reported | The agent claims it completed something.                                          |
| Observed | Tracker independently sees the corresponding change or artifact.                  |
| Verified | Independent validation establishes that the relevant acceptance criterion passes. |
| Accepted | The owner explicitly accepts the result.                                          |

For example, an agent can report that tests passed, Tracker can observe the changed test files, and its own test execution can verify the result. None of those automatically means the owner accepted the work.

This distinction is central to Tracker's value.

**3. Clarify what independent assessment means.**

Tracker should not rely on agent-submitted test output as verification.

Instead, its assessment should:

- Inspect repository state independently.
- Compare changes against the task's recorded baseline.
- Inventory tracked, untracked, staged and unstaged changes.
- Run explicitly authorized validation commands itself.
- Associate each acceptance criterion with concrete evidence.
- Identify changes that cannot be mapped to approved work.

One detail: when running tests in a disposable copy, that copy must represent the actual current working tree, including uncommitted and untracked files—not just the original Git HEAD.

Given your POC decision, ordinary local execution is sufficient. A disposable copy is useful for repeatability, but it must not be described as a security sandbox.

**4. Make follow-ups traceable.**

Every agent report should reference its project, task, session and—where applicable—the assessment or gap it addresses.

Every assessment should be an immutable snapshot with its own ID and evidence references. Subsequent assessments produce new snapshots rather than rewriting history.

Also, call this an auditable governance history, not necessarily a complete conversation transcript: Tracker does not automatically capture the coding agent's entire external conversation.

## **My recommended interpretation**

## **Tracker's evaluation loop**

1. **Assign**

   Agent requests task context and the persisted, versioned prompt.
2. **Report**

   Agent submits plans, progress, files, tests, blockers and completion claims.
3. **Observe**

   Tracker independently inspects the actual repository and collects evidence.
4. **Assess**

   Tracker evaluates each criterion against evidence and produces statuses, gaps and deviations.
5. **Respond**

   Agent reads the assessment and submits additional evidence or explanations.
6. **Accept**

   The owner reviews the outcome and explicitly accepts or rejects it.

The loop repeats until the work is accepted or explicitly blocked.

## **Final verdict**

Architecture approved for POC

The coding agent's proposed model is sound. I would retain the architecture and make the four refinements above implementation details—not another planning exercise.

The most important principle to preserve is:

**Tracker is not another coding agent. It is the independent evaluator of coding-agent work.**

The coding agent does the work. Tracker maintains the requirements, records the claims, observes the actual repository, evaluates the evidence, identifies what remains unproven, and gives the agent a precise path to close those gaps. The human owner retains final acceptance authority.


## prompt

and how do we ensure that both Tracker and the coding are on the same page about taxonomy, project state and semantics? The Tracker is maintaining deterministic state and the coding agent must reference it as part of its implementation in the codebase but the coding agent must not modify the project state in any way (the Tracker must append it only, I repeat append only to preserve history), make sense


## answer

Yes. In fact, I think this should become one of Tracker's **foundational architectural invariants**:

**Tracker owns project governance state. The coding agent consumes that state and reports back to Tracker, but never directly changes it. Tracker is the only writer of its authoritative state, and every change is append-only.**

This is how I would design it.

## **1. Establish a single source of truth**

Tracker maintains the authoritative, versioned representation of each project:

| Information                          | Authority                         |
| ------------------------------------ | --------------------------------- |
| Project identity and terminology     | Tracker                           |
| Project taxonomy and hierarchy       | Tracker                           |
| Roadmap and task definitions         | Tracker                           |
| Dependencies and acceptance criteria | Tracker                           |
| Approved scope and decisions         | Tracker                           |
| Project baseline and state history   | Tracker                           |
| Agent plans and progress claims      | Tracker records agent submissions |
| Repository observations              | Tracker independently collects    |
| Assessments and verification results | Tracker independently produces    |
| Final acceptance                     | Human owner, recorded by Tracker  |

The original project documents remain preserved as source material. Tracker maintains their interpreted representation separately, with traceability back to the originals.

## **2. Give the coding agent a read-only view of project state**

When an agent starts a task, it must first obtain a versioned context snapshot from Tracker.

For example:

```
project_id: MINIAPP-STUDIO
task_id: TRK-STUDIO-0042

context:
  snapshot_id: ctx-000184
  state_revision: 184
  roadmap_version: 3
  taxonomy_version: 2
  policy_version: 1.0.0
  assessment_id: assess-000031

repository:
  path: /workspace/miniapp-studio
  baseline_commit: 19cdea3

task:
  title: Implement the specified capability
  status: approved
  dependencies:
    - TRK-STUDIO-0038
  acceptance_criteria:
    - AC-001
    - AC-002
    - AC-003
```

The actual context should also contain the complete relevant task requirements, definitions, dependencies, decisions, constraints and evidence references.

The agent must reference these IDs and versions in its execution plan and every subsequent report.

**It must not create its own interpretation of the project's taxonomy or silently redefine Tracker's terminology.**

## **3. Make the Tracker write interface append-only**

This is the critical part.

The coding agent never receives an API or CLI operation that updates or deletes authoritative project state.

Instead, it submits reports that Tracker validates and appends.

| Agent operation      | Tracker behavior                        |
| -------------------- | --------------------------------------- |
| Report plan          | Append plan claim                       |
| Report progress      | Append progress event                   |
| Report files         | Append file claim                       |
| Report tests         | Append test claim                       |
| Report blocker       | Append blocker report                   |
| Report finding       | Append finding                          |
| Propose scope change | Append proposal, pending owner decision |
| Report completion    | Append completion claim                 |

There should be no agent operation equivalent to:

```
update-roadmap
change-task-status
edit-acceptance-criteria
change-taxonomy
approve-baseline
mark-verified
mark-accepted
delete-record
overwrite-assessment
```

These operations are either prohibited or exclusively controlled by Tracker and the human owner.

Even when an agent submits incorrect information, Tracker does not silently replace it. It appends a correction, rejection or superseding event while preserving the original.

## **4. Use an append-only event ledger**

I recommend an event-sourced design.

**Authoritative project state**

Approved taxonomy · Roadmaps · Tasks · Decisions · Policy

**Versioned read-only context**

Snapshot ID · Task ID · Baseline · Criteria · Definitions

**Coding agent**

Reads context · Implements code · Submits claims

**Tracker append-only event ledger**

Agent claims · Repository observations · Test evidence · Decisions · Assessments

**Deterministic state projections**

Current project state · Task status · Assessment · Gaps · History

Every event should have:

- Globally unique event ID and monotonically increasing project sequence.
- Project ID, task ID and agent session ID where applicable.
- Actor identity and event type.
- Context snapshot and state revision references.
- Timestamp and schema version.
- Original payload and content hash.
- References to preceding or related events.

The current project state is reconstructed from the ordered event history and versioned interpretation rules. It is a projection, not an editable record.

Corrections are new events. History is never rewritten.

## **5. Keep taxonomy and semantics versioned**

This solves the other important problem: both sides understanding the same project.

Tracker should maintain a project-specific semantic registry.

For example, Miniapp Studio may use:

- Tracks
- Phases
- Gates
- Work packages
- Roadmap A and Roadmap B
- Its own maturity classifications

Another project might use:

- Objectives
- Key results
- Initiatives
- Milestones
- Deliverables

Tracker must not force a universal hierarchy onto either project.

Instead, it preserves the original terminology and establishes versioned mappings and definitions.

If an agent discovers that a task is ambiguous, a dependency is missing, or a taxonomy definition is incorrect, it submits a finding or scope proposal. Tracker records it. The human owner decides whether an amendment is warranted. The amended interpretation becomes a new version, never a replacement of the old one.

## **6. Prevent stale-context and semantic drift**

Every agent submission must reference the context snapshot under which it was produced.

Suppose the agent starts against `state_revision: 184`, but Tracker subsequently records an approved scope amendment at revision 185.

The agent's old context is now stale.

Tracker should:

1. Preserve the report if it arrives.
2. Mark which context revision it used.
3. Flag the assessment or claim as potentially stale.
4. Provide the new approved context.
5. Require the agent to reconcile its work against the changed requirements.

Never silently reinterpret an old report using new requirements.

## **The five rules I would make permanent**

01

**Tracker is the sole authority for project governance state.**

02

**The coding agent reads state but cannot mutate it.**

03

**Every state change is an immutable appended event.**

04

**Every agent action references a specific project, task and context revision.**

05

**Only Tracker independently verifies; only the human owner accepts.**

One important distinction: the coding agent is still authorized to modify the actual project source code within its assigned task scope. What it cannot modify is Tracker's authoritative governance state. Otherwise, it could not perform its engineering work.

**My architectural recommendation:** make the append-only event ledger and versioned context contract the foundation of Tracker, not an implementation detail added later.

This gives you something much more valuable than an agent task tracker: an auditable system in which the coding agent and Tracker share exactly the same project definitions and historical context, without allowing the agent to rewrite the rules by which its own work is evaluated.


## IMPLEMENT THIS

# PROMPT — Tracker: Authoritative Project State, Semantic Consistency and Append-Only Governance

## Authorization

You are authorized by the Project Owner to implement this capability directly in the Tracker repository.

Do not ask clarification questions or initiate another architecture-planning cycle. Inspect the existing implementation, integrate this design into the current architecture, implement it, test it and document the result.

Keep all planning records, decisions, implementation prompts and execution reports under `plans/`.

This is an extension of the approved Tracker POC, not a reason to rewrite its architecture.

---

## 1. Background: Why Tracker exists

Tracker (`github.com/PithomLabs/tracker`) is a generic, local-first engineering governance and observability system.

Its purpose is to coordinate and independently evaluate work performed by external coding agents such as Codex, Claude Code, OpenCode and other compatible agents.

The Project Owner interacts with the chosen coding agent. Tracker is not another conversational agent. It does not need a chat interface, conversational reasoning or push notifications.

The intended communication model is:

- Tracker assigns work through persisted, versioned task prompts.
- The coding agent obtains context and executes the engineering work.
- The agent submits structured reports to Tracker.
- Tracker independently observes the actual repository and collects evidence.
- Tracker evaluates the work against the approved requirements.
- Tracker returns assessments, evidence references, discrepancies and gaps.
- The agent can submit additional reports and evidence.
- The human owner makes final acceptance decisions.

CLI is the canonical agent interface. MCP and HTTP are complementary transports. All three invoke the same Tracker service methods and share the same underlying governance rules.

The first dogfooding projects are:

1. Miniapp Framework (`miniapp`).
2. Miniapp Studio (`miniapp-studio`).
3. Tracker itself.

These projects have different roadmaps, taxonomies, structures and terminology. Tracker must accommodate all of them without hardcoding any project's particular hierarchy.

## 2. The foundational architectural decision

**Tracker is the sole authority for project governance state. The coding agent consumes that state and submits claims, but cannot directly modify authoritative project state.**

All authoritative state changes must be recorded by Tracker as new, immutable, append-only events.

I repeat: APPEND ONLY.

No agent, transport adapter or ordinary application operation may silently overwrite, edit or delete historical governance records.

Corrections, amendments, approvals, rejections and superseding decisions must be represented by new events referencing the records they affect.

The event history is the source of truth. Current project state is a deterministic projection derived from that history.

This rule is not optional.

## 3. Define ownership and authority boundaries

Implement an explicit distinction between these responsibilities.

### Tracker owns

- Project identity and repository configuration.
- Project-specific taxonomy and semantic definitions.
- Roadmap versions and hierarchy.
- Tasks, requirements and acceptance criteria.
- Dependencies and scope boundaries.
- Approved baselines and decisions.
- Versioned permanent engineering policies.
- Agent sessions and submitted reports.
- Repository observations and collected evidence.
- Assessments, deviations and gaps.
- Historical state and approval records.

### The coding agent may

- Read project and task context.
- Read taxonomy definitions, roadmaps and approved policies.
- Produce implementation plans.
- Modify actual project source code within its assigned scope.
- Submit progress, file, test, blocker, finding and completion claims.
- Propose scope changes or corrections to project definitions.
- Respond to Tracker assessments with additional evidence.

### The coding agent may NOT

- Edit or delete authoritative Tracker records.
- Change roadmap items or acceptance criteria directly.
- Redefine project taxonomy or terminology.
- Change approved project baselines.
- Approve its own scope proposals.
- Mark its work independently verified.
- Mark work accepted.
- Replace or overwrite previous reports or assessments.
- Bypass Tracker's service to mutate its governance store through the supported integration protocol.

Agent proposals are submissions, not authoritative decisions.

Human-approved changes and Tracker-generated observations are also appended as events, never written by replacing historical records.

Important distinction: the agent remains authorized to edit source code in its assigned repository scope. This restriction applies to Tracker's authoritative governance state, not to ordinary engineering work.

## 4. Implement an append-only event ledger

Use a simple, durable local filesystem implementation appropriate for the POC. Do not introduce unnecessary databases or distributed infrastructure.

Each event should have a versioned, structured envelope containing at least:

- `event_id`: globally unique identifier.
- `project_id`: owning project.
- `sequence`: monotonically increasing project event sequence.
- `event_type`: explicit event classification.
- `schema_version`: event payload version.
- `actor`: Tracker, human owner or coding agent.
- `agent_session_id`: when applicable.
- `task_id`: when applicable.
- `context_snapshot_id`: when applicable.
- `recorded_at`: timestamp.
- `payload`: immutable event data.
- `previous_event_hash`: reference to the preceding event.
- `event_hash`: content hash of this event.

Use an append-only write path. Reject duplicate event IDs and idempotency keys. Concurrent appends must not silently overwrite or lose events.

The implementation should provide:

1. Durable event appending.
2. Ordered event retrieval.
3. Project history retrieval.
4. Event validation and provenance checks.
5. Hash-chain integrity verification.
6. Deterministic state reconstruction.
7. Rebuildable current-state projections.

Derived projections and caches may be regenerated. They are not authoritative records and must never replace the event history.

Use the existing filesystem and `plans/` organization. Keep Tracker governance and planning records within Tracker's repository-root `plans/` structure.

Do not expose raw storage editing as an agent operation. Agents interact through Tracker's service and protocol.

Do not claim protection against a malicious same-user process directly modifying local files; production-grade OS security is outside this POC. The supported application interface must nevertheless enforce the ownership boundary.

## 5. Define the event vocabulary

Design a generic event model capable of representing at least:

**Project and semantic events**
- ProjectRegistered
- RepositoryRegistered
- SourceDocumentRecorded
- TaxonomyDefined
- TaxonomyAmended
- SemanticMappingAdded
- RoadmapImported
- RoadmapAmended
- BaselineProposed
- BaselineApproved
- BaselineRejected
- TaskDefined
- TaskAmended
- DependencyChanged
- AcceptanceCriteriaAmended
- PolicyPublished

**Agent interaction events**
- ContextIssued
- AgentSessionStarted
- AgentPlanSubmitted
- AgentProgressSubmitted
- AgentFilesClaimed
- AgentTestsClaimed
- AgentBlockerReported
- AgentFindingReported
- ScopeChangeProposed
- CompletionClaimSubmitted

**Tracker evaluation events**
- RepositoryObservationRecorded
- TestExecutionRecorded
- EvidenceValidated
- AssessmentCreated
- DeviationIdentified
- ReportRejected
- ReportSuperseded

**Human authority events**
- ScopeChangeApproved
- ScopeChangeRejected
- BaselineAccepted
- WorkAccepted
- WorkRejected

Use appropriate names and payloads consistent with the existing code. Do not create an unnecessarily large event taxonomy when related records can share a well-defined event type.

Never erase a previous event when a new event supersedes it.

## 6. Establish a versioned Project Semantic Contract

This is essential to ensuring Tracker and the coding agent understand the same project.

Tracker must maintain a versioned semantic contract for each project.

It should describe:

- Project identity and terminology.
- Taxonomy definitions.
- Hierarchical relationships.
- Roadmap tracks, phases, milestones and tasks.
- Dependencies.
- Acceptance criteria.
- Status meanings.
- Scope and approval rules.
- Source-document references.
- Mappings between original project terminology and Tracker's generic representation.

### Genericity requirement

Do not hardcode Miniapp Framework or Miniapp Studio concepts into Tracker's core.

For example, one project may use Tracks, Phases, Gates and Work Packages. Another may use Objectives, Key Results and Milestones.

Tracker preserves each project's native vocabulary, defines its meaning and establishes explicit mappings to its generic internal model.

Unknown or ambiguous terminology must be preserved and flagged for interpretation. Never silently discard or invent semantics.

Every semantic change creates a new version with provenance and an appropriate approval status.

An agent may propose a semantic correction, but only the authorized owner can approve it.

## 7. Implement immutable context snapshots

Before working on a task, the coding agent must retrieve its authoritative context from Tracker.

Implement a context response containing at least:

```yaml
project_id: MINIAPP-STUDIO
task_id: TRK-STUDIO-0042

context:
  snapshot_id: ctx-000184
  state_revision: 184
  taxonomy_version: 2
  roadmap_version: 3
  policy_version: 1.0.0
  assessment_id: assess-000031

repository:
  path: /workspace/miniapp-studio
  baseline_commit: 19cdea3

task:
  title: Example task
  status: approved
  dependencies: []
  acceptance_criteria:
    - AC-001
    - AC-002
```

This is an illustrative shape, not a hardcoded project schema.

The actual context must provide all relevant definitions, requirements, decisions, constraints, dependencies, source references and repository baseline information required for the assigned task.

The snapshot must be immutable and traceable to the exact event-log revision and semantic versions from which it was assembled.

Persist the exact task prompt bytes before serving them to the coding agent.

The agent must reference the issued snapshot and version identifiers in its reports.

## 8. Enforce context consistency and stale-context detection

Every agent submission must reference:

- Project ID.
- Task ID.
- Agent session ID.
- Context snapshot ID.
- State revision.
- Taxonomy version.
- Roadmap version.
- Policy version.

When an approved amendment changes relevant project state after a context was issued:

1. Preserve the old context and all reports created under it.
2. Identify submissions that reference stale context.
3. Mark their relevance to current requirements as requiring reconciliation.
4. Issue a new context snapshot.
5. Require the agent to reconcile its work against the new approved requirements.

Never silently reinterpret a previous report using a newer taxonomy or roadmap.

An old report remains historical evidence of what the agent claimed under the original context.

## 9. Make agent reporting strictly append-only

Preserve the existing nine-operation agent protocol, adapting it to the new event model:

- register-session
- get-context
- get-prompt
- put-plan
- put-progress
- put-files
- put-tests
- put-blockers
- put-findings
- put-completion
- propose-scope
- get-assessment

The operations that submit information must append new events.

Each response should return a durable receipt containing the event ID, sequence, recorded status and relevant references.

Provide idempotency keys so agent retries cannot create duplicate logical submissions.

Reject unsupported attempts to mutate governance state.

A scope proposal must remain a proposal until the owner decides. A completion report must remain a claim until independent assessment supports it.

Do not let the agent update a task directly to verified, accepted or approved.

## 10. Separate reported, observed, verified and accepted

Implement these as distinct evidence and authority states.

| State | Meaning | Authority |
|---|---|---|
| Reported | Agent claims something happened | Coding agent |
| Observed | Tracker independently sees the corresponding repository condition | Tracker |
| Verified | Independent validation supports the acceptance criterion | Tracker |
| Accepted | Owner explicitly accepts the result | Human owner |

These states are not interchangeable or automatically sequential.

For example, an agent may report passing tests. Tracker may observe changed test files. Tracker may independently run the authorized test command and verify the result. The owner still has to accept the completed work.

The assessment engine must not use agent assertions as independent proof.

## 11. Preserve the independent evaluation loop

The intended interaction remains:

1. Agent obtains authoritative context and prompt.
2. Agent performs implementation work.
3. Agent appends structured reports.
4. Tracker independently inspects the repository.
5. Tracker collects evidence and runs authorized validation.
6. Tracker creates an immutable assessment snapshot.
7. Agent retrieves the assessment and its evidence-backed gaps.
8. Agent submits further reports or evidence.
9. Tracker creates a new assessment.
10. Owner accepts or rejects the outcome.

Assessments must reference the exact event sequence, context versions and evidence used.

New assessments append history. They must never overwrite prior assessments.

The coding agent does not participate in Tracker's independent evaluation step.

## 12. Preserve the transport architecture

CLI remains canonical. MCP and HTTP must use the same underlying service methods.

No separate business rules or alternative state-writing paths are allowed in individual adapters.

The agent pulls context and assessments and submits structured reports. Tracker does not need to initiate conversations, use push notifications or maintain a conversational UI.

MCP may maintain a long-lived stdio process, but the application protocol remains request/response.

## 13. Required tests and acceptance criteria

Implement tests proving these invariants:

1. An agent can retrieve an authoritative, versioned project context.
2. Context includes the project's actual taxonomy and definitions.
3. Different project taxonomies can coexist without core code changes.
4. All agent submissions append immutable records.
5. No supported agent operation can overwrite or delete an authoritative record.
6. Corrections and amendments preserve previous events.
7. Duplicate submissions with the same idempotency key do not duplicate logical events.
8. Concurrent appends preserve ordering and event integrity.
9. Hash-chain verification detects altered event data.
10. State can be deterministically reconstructed from the event ledger.
11. Projections can be rebuilt without losing history.
12. Reports reference the correct context and semantic versions.
13. Stale context is detected and never silently rewritten.
14. Agent claims never independently establish verification.
15. Only owner-authorized events establish approval or acceptance.
16. Assessments remain immutable and historically traceable.
17. CLI, MCP and HTTP exhibit equivalent service behavior.
18. Source code modifications remain possible within the assigned task scope without changing Tracker's governance state.

Include realistic integration tests using the Miniapp and Miniapp Studio project structures, plus synthetic OKR data demonstrating genericity.

## 14. Implementation discipline

Investigate the current Tracker implementation and integrate this design into the existing architecture.

Do not blindly rewrite existing working components.

Do not introduce a heavyweight database, event-streaming platform or distributed architecture for this local-first POC.

Prefer small, understandable Go abstractions, durable file-backed event records, deterministic reducers and explicit versioned schemas.

Solve underlying consistency problems rather than introducing superficial status fields or prompt instructions that cannot be validated.

Update the relevant architecture and implementation documentation under `plans/`.

Record the append-only invariant as a permanent engineering policy.

## 15. Final deliverable

Complete the implementation and test it end to end.

Create:

`plans/execution/append-only-governance-result.md`

Include:

- Implemented event model and storage design.
- Project Semantic Contract.
- Context snapshot format and versioning.
- Agent protocol changes.
- Append-only enforcement behavior.
- Deterministic projection and reconstruction behavior.
- Test commands and exact results.
- Evidence of a complete agent report → independent assessment → follow-up report cycle.
- Known limitations.

Do not merely produce a proposal or partial scaffolding.

**The final result must establish this invariant in working code: Tracker owns the project's authoritative governance state; coding agents consume versioned context and submit immutable claims; Tracker independently observes and evaluates; every authoritative change is appended, and historical truth is never overwritten or deleted.**