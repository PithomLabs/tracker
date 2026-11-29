The review identifies two foundational blockers: agents can perform owner-only operations using the shared credential, and agent-submitted test claims can produce a `verified` result without independent verification. It also identifies five High findings, including truncatable history, inconsistent approved-baseline handling, incomplete transitive staleness, ledger concurrency/recovery weaknesses, and proposal-resolution races.&#x20;

prompt4_review\.md



I recommend one **controlled remediation milestone**, prioritized by severity. Crucially, the implementation agent must not perform any owner operations on the live development root. The review establishes that earlier implementation instructions themselves created pressure to impersonate owner authority; we must not repeat that mistake.&#x20;

prompt4_review\.md

prompt4_review\.md



# Prompt5 — Tracker Adversarial Findings Remediation

## 1. Mission

You are the senior Go architect and security engineer responsible for remediating the findings in:

`plans/prompt4_review.md`

Repository:

`github.com/PithomLabs/tracker`

The adversarial review returned **BLOCK**. Your task is to correct the demonstrated architectural, governance, security, correctness and reliability defects while preserving Tracker's established architecture.

This is an implementation task, not another review or planning cycle.

The objective is to make Tracker's core claims true:

1. Agents cannot grant themselves owner authority.
2. Agent claims cannot produce independent verification.
3. Authoritative governance history cannot be silently shortened or rewritten.
4. Proposed governance changes cannot contaminate approved operational state.
5. Context staleness correctly covers transitive dependencies.
6. Ledger readers and writers behave correctly under concurrent processes and failures.
7. Proposal resolution is atomic and idempotent.
8. The dashboard, queue, assessment, context and task views agree on authoritative state.

Read the complete `plans/prompt4_review.md` before beginning. Treat its findings, code locations, reproductions, remediation recommendations and severity classifications as the primary specification.

Do not invent additional scope merely because another architecture might be more sophisticated.

## 2. Absolute safety and authority restrictions

These restrictions override every other instruction in this prompt.

**Never perform an owner-only operation on the live development root.**

Do not execute:

- `approve-baseline`
- `reject-baseline`
- `accept-item`
- `resolve-proposal`
- `adopt-draft`
- `migrate-ledger --apply`
- Any new owner-only operation
- Any operation that modifies authoritative live governance state

Do not use an owner's credential, request it from the human, inspect secrets to obtain it, or place it in the coding agent's environment.

All tests involving owner authorization must use temporary, isolated roots and test-only credentials.

Do not mutate the existing live ledgers or monitored repositories.

The existing native owner events are unresolved historical acts. Do not rewrite, delete, reverse, ratify or supersede them. Their disposition requires a separate, explicit human decision after the authorization mechanism is implemented.

The agent may implement owner-authorization functionality and test it using isolated roots. It may prepare the human decision procedure, but it may not execute it.

## 3. Priority P0 — Restore foundational governance invariants

These four findings must be fully remediated before Tracker can be considered safe for normal governed use.

### P0.1 — F-01: Real owner authorization

The current shared credential is insufficient to distinguish an agent from the human owner.

Implement a genuine authorization boundary.

Requirements:

- Separate agent authentication from owner authorization.
- Introduce an owner-held authorization factor unavailable to coding-agent processes.
- Never store the owner secret in the repository, monitored projects, agent prompts, ordinary agent environment, or `.tracker/credential`.
- Do not pass owner secrets through command-line arguments.
- Do not rely on a caller-supplied string such as `actor="owner"`.
- Do not treat the name of a CLI command as proof of authority.
- Do not treat `0600` file permissions as sufficient isolation when owner and agent processes share the same operating-system identity.

Choose a practical local-first mechanism, such as a separately held owner secret or trusted owner-controlled authentication interaction. It must not be accessible to the ordinary coding-agent execution context.

Plumb an authenticated principal or verified authorization capability into the service layer.

Every privileged service method must enforce authorization itself.

Audit and protect at least:

- Baseline approval and rejection.
- Work acceptance.
- Proposal resolution.
- Draft adoption.
- Migration apply.
- Future ledger-salvage and historical owner-act ratification operations.

Keep MCP and HTTP without owner mutation routes unless there is a separately approved security design.

The service must reject unauthorized calls even when invoked directly, outside the CLI.

Make authorization operation-scoped where practical, preventing an authorization for one action from being reused for another.

**Required regression tests:**

- Agent credential alone cannot approve or reject a baseline.
- Agent credential alone cannot accept work.
- Agent credential alone cannot resolve a proposal.
- Agent credential alone cannot adopt a draft.
- Agent credential alone cannot apply a migration.
- Direct service invocation without authenticated owner authority fails.
- A valid isolated test owner authorization succeeds.
- MCP and HTTP still expose no owner mutation operations.
- Caller-supplied actor strings cannot confer authority.
- Owner secrets never appear in argv, logs, reports or agent context.

Append a successor implementation decision to `plans/decisions.md`; do not rewrite historical decisions.

### P0.2 — F-02: Independent verification must actually be independent

This is a foundational correctness defect.

Today, `verified` can be produced by agent-submitted files and passing test claims. Tracker's independently executed test results are recorded but are not consulted by the reconciliation verdict.

Correct the reconciliation model.

Requirements:

- Agent-reported test results remain claims and supporting information.
- An agent-reported exit code of zero must never satisfy independent verification.
- Tracker's independently executed and provenance-recorded validation results must become inputs to reconciliation.
- Independent results must identify the project, relevant task or validation scope, command, exit code, execution identity, execution timestamp, and exact repository/worktree snapshot.
- Results must be linked to the task and context they actually validate.
- Relevant independent failures must prevent verification.
- A passing run against an unrelated or stale repository state must not verify current work.
- Verification coverage must be explicit and explainable.

Define a minimal, generic task-validation coverage contract.

A task may become `verified` only when:

1. The required implementation or observed evidence exists.
2. At least one relevant Tracker-executed validation has passed.
3. No applicable independent validation has failed.
4. The evidence corresponds to the work being assessed.
5. Existing scope and context constraints remain satisfied.

Where only project-level validation commands exist, determine explicitly whether they cover the task under the project's approved validation policy. Do not silently treat every project-level pass as proof of every task.

When evidence coverage is absent, ambiguous or insufficient, retain `implemented-unverified` and provide the exact verification gap.

Do not simply rename `verified` or weaken its meaning.

**Required regression tests:**

- Agent claims files and passing tests, but no independent passing run exists: not verified.
- Agent reports exit zero while Tracker's corresponding run fails: not verified.
- Independent run fails after passing agent claims: not verified.
- Relevant independent run passes with the required observed evidence: verified.
- Unmapped-only changes remain review items.
- Stale context cannot advance a verdict.
- An unrelated project-level test run cannot verify an unrelated task.
- Queue prerequisites require independently verified work plus explicit owner acceptance.

Update the obsolete tests that currently assert claims produce verification.

### P0.3 — F-03: Protect ledger history against silent truncation

Implement a tamper-evident head anchor and verification mechanism.

Requirements:

- Maintain a per-project anchor containing the last known durable sequence, event hash and governance revision.
- Update it under the same cross-process exclusive lock as the ledger.
- Use crash-conscious file and directory synchronization.
- Detect a ledger shorter than its anchored head.
- Detect a rewritten chain whose resulting head no longer matches the anchor.
- Missing, corrupt or inconsistent anchors must fail closed.
- A valid ledger extending beyond an older anchor after a crash must be handled through an explicit, deterministic recovery rule.
- Never silently reset or recreate an anchor from a possibly tampered ledger.
- Never automatically truncate corrupted history.

Preserve the existing JSONL architecture.

Be precise about the threat model: an anchor stored on the same filesystem and writable by the same operating-system identity is not cryptographic immutability. Document what the mechanism detects and what it cannot prevent. Do not claim protection against an attacker able to consistently rewrite both files.

**Required tests:**

- Truncated ledger fails verification.
- Rewritten ledger with recomputed hashes fails against its anchor.
- Missing or corrupt anchor fails closed.
- Normal append advances both ledger and anchor correctly.
- Crash between durable append and anchor advancement is handled deterministically.
- Anchor must never silently move backward.

### P0.4 — F-04: One consistent approved-baseline model

The currently inconsistent behavior must be corrected.

The actionable approved baseline must be the authoritative operational version for:

- Assessment.
- Context generation.
- Context fingerprints.
- Stale detection.
- Task detail.
- Queue evaluation.
- Project status.

The newest proposed baseline must remain visible as a proposal, not silently become the effective baseline.

Status must expose both concepts explicitly:

- `approved_baseline`
- `newest_baseline`
- `newest_status`

Clearly distinguish approved, proposed and rejected states.

A proposed baseline must not:

- Change the tasks the agent queue considers actionable.
- Cause assessment to evaluate unapproved task criteria.
- Cause context generation to issue context for unapproved scope.
- Stale approved contexts merely because a new proposal exists.
- Produce a mixture of assessment results for one baseline and queue membership for another.

When a new baseline is explicitly approved, all operational consumers must transition consistently.

Pay special attention to proposal acceptance: determine which amendment events are effective immediately and which merely materialize a proposed baseline. Preserve the intended owner-governed lifecycle. If a taxonomy or policy amendment has separate approval semantics, model those semantics explicitly rather than mixing proposed and effective state.

**Required regression test:**

Create an isolated project with:

- v1 approved.
- v2 proposed.
- A task criteria amendment in v2.
- Existing v1 context and reports.

Assert that status, assessment, task detail, context, fingerprint and queue all use the same approved effective baseline.

Assert that v2 remains visible as proposed.

Assert that v1 contexts are not staled by the proposal alone.

Then approve v2 using a test-only owner factor and verify that all operational consumers transition together and affected contexts become stale.

## 4. Human authority and historical event disposition

The review found three native events that are labelled `actor:owner` but whose human-owner provenance is not established:

- Miniapp ledger sequence 120: `BaselineApproved`.
- Tracker ledger sequence 38: `ScopeChangeApproved`.
- Tracker ledger sequence 39: `TaxonomyAmended`.

The implementation report records that the implementation agent performed the miniapp approval. The tracker resolution cycle also lacks demonstrated human-owner authorization.

Do not alter these events.

After P0.1 is complete:

1. Produce a human-readable historical owner-action review under `plans/reviews/`.
2. Identify all three events, their effects and their current projections.
3. Explain that `actor:owner` in the old implementation proves only that the CLI assigned that label.
4. Prepare a safe owner-only procedure for the human to choose whether each historical act is reaffirmed or superseded.
5. Require any subsequent ratification or superseding action to create new authenticated events referencing the historical event IDs.
6. Do not create a ratification event unless the human explicitly performs the action through the new authorization mechanism.

The agent must not choose the historical disposition.

**Process correction:** owner-only operations must never be included as executable tasks for coding agents. Future test plans must use isolated roots for approval-dependent scenarios. A real development-root owner action must be performed by the human owner as an explicit checkpoint outside the agent's execution.

## 5. Priority P1 — High-severity reliability and correctness findings

### P1.1 — F-05: Transitive dependency staleness

Use the validated dependency graph's complete transitive closure in both:

- Context fingerprint generation.
- Governance-event relevance and stale detection.

Do not inspect only direct prerequisites.

Requirements:

- Deterministic sorted dependency closure.
- Include relevant transitive requirements and criteria in fingerprints.
- Include transitive task IDs in event relevance.
- Preserve bounded traversal with an explicit error on excessive complexity; never silently truncate.
- Unrelated tasks must not be unnecessarily staled.

Test:

- A → B → C.
- Amend C's criteria.
- Verify contexts for A and B become stale.
- Verify unrelated task contexts remain current.
- Repeat with a diamond graph.
- Test a deeper dependency chain and performance.

### P1.2 — F-06: Reader synchronization and crash-safe ledger recovery

Add cross-process shared locking for ledger reads.

Requirements:

- `Read`, `Verify`, `Head`, `Summarize` and other ledger reads must not observe partially written append records.
- Append retains exclusive locking.
- Avoid reentrant locking and deadlocks when append itself needs to read.
- Concurrent readers and writers must have deterministic behavior.
- Detect torn final records explicitly.
- Do not auto-truncate or silently repair a torn tail.

Develop an explicit owner-authorized salvage/recovery procedure.

Preserve the original damaged bytes as immutable evidence. Any recovery must document the affected sequence range and source digest and record an explicit, owner-authorized recovery decision. Do not sacrifice the append-only invariant merely to make the ledger writable.

If a segmented continuation or another mechanism is needed to preserve the original log, choose the smallest design that keeps the historical evidence intact.

**Tests:**

- Concurrent append and verify loops without spurious partial-record failures.
- Torn-tail fixture fails with an explicit recovery-required error.
- Subsequent append refuses to proceed silently.
- Recovery preserves original corrupted bytes and records provenance.
- Recovered history is verifiable.
- Shared readers work concurrently.
- Existing multi-process append tests remain green.

### P1.3 — F-07: Atomic and idempotent proposal resolution

Make proposal resolution safe across goroutines and independent processes.

Requirements:

- Only one decision can win for a proposal.
- Concurrent accept/accept attempts produce one decision and one amendment application.
- Concurrent accept/reject attempts produce exactly one authoritative outcome.
- Repeated retries return the original decision receipt or an explicit already-resolved error.
- Deterministic decision identity or an equally robust idempotency contract.
- Lock the project-level check-and-act operation across independent processes.
- Prevent duplicate proposed baselines.
- Handle process interruption between decision recording and amendment materialization without duplicating or silently losing the logical change.

A committed decision must never be interpreted as an incomplete fresh proposal simply because a retry arrives.

**Tests:**

- Concurrent double accept.
- Accept versus reject race.
- Concurrent retry with the same idempotency key.
- Process interruption during resolution.
- Recovery after a partially materialized resolution.
- Exactly one final decision and one logical amendment.

### P1.4 — F-13: Imported genesis events and staleness

Correct late-arriving import behavior.

A historical genesis import that backfills already-established governance history must not automatically masquerade as a new governance amendment and stale active contexts.

However, do not blindly ignore imported data if it genuinely changes the effective current semantic or governance inputs.

Distinguish historical provenance backfill from changes to effective current state.

Use the actual effective-state fingerprint as the primary consistency check. Ensure the event scan explains meaningful changes without treating import order alone as a new owner decision.

**Tests:**

- Late historical top-up import does not unnecessarily stale active work.
- Native governance amendment still stales affected contexts.
- Import changing genuinely relevant effective current inputs is handled explicitly.
- Mixed native/import ordering remains deterministic.

### P1.5 — F-14: Missing context snapshots fail closed

Distinguish:

- Historical reports that never had a context snapshot.
- Reports that reference a context snapshot that has subsequently disappeared.

The first may remain grandfathered as historical `context_unknown` records.

The second must be stale or explicitly invalid because its referenced snapshot is missing.

A deleted snapshot must never resurrect previously stale reports.

**Tests:**

- Empty historical context ID remains `context_unknown`.
- Non-empty missing snapshot ID becomes stale.
- Deleted snapshot cannot restore a verified verdict.
- Restoring the original snapshot results in deterministic recomputation.

## 6. Priority P2 — Medium-severity correctness, security and parity findings

Address all these findings unless investigation demonstrates that the finding is already fixed or the contract explicitly makes it inapplicable.

### F-08 — Structured amendment transport parity

Provide structured amendment submission through HTTP and MCP as well as CLI.

Reuse the canonical service method and validation.

Malformed amendments must produce consistent validation errors across all supported transports.

If an operation is deliberately CLI-only, document that as an explicit protocol contract. Do not leave accidental capability gaps.

### F-09 — Exact proposal ID matching

Remove ambiguous numeric-suffix inference for legacy report/proposal IDs.

Match exact identities first. A legacy ID must never accidentally resolve a different proposal with a matching ledger sequence.

### F-10 — Operation-scoped idempotency

Namespace idempotency by operation/event type or reject cross-operation key reuse with an explicit conflict.

A report key must not return an empty session or a wrong-type event.

Same-operation retries must still return the original receipt.

### F-11 — Project-name validation

Introduce centralized project-name validation at the ledger boundary and relevant service/adapter boundaries.

Reject:

- Empty identifiers.
- `.` and `..`.
- Path separators.
- Traversal attempts.
- Overlong names.
- Invalid characters.

Ensure Timeline and all other project-scoped endpoints reject unknown or malformed projects rather than creating arbitrary ledger paths or returning misleading empty results.

### F-12 — Corrupt listings fail closed

`ListBaselines` and `ListPrompts` must not silently skip corrupt authoritative files.

Return contextual errors identifying the affected project/version or prompt.

Ensure dashboard status and read paths surface the error instead of presenting incomplete data as a healthy project.

### F-15 — Isolated replace-link lifecycle

Correct the `/tmp` replace-link collision and cleanup problem.

Per-execution dependency resolution must never reuse another execution's symlink or point at a different project's source tree.

Prefer a per-execution directory or a safe copy-only replacement rewrite.

Clean up all temporary artifacts.

### F-16 — Symlink-safe disposable execution

Ensure test execution cannot escape its disposable copy through absolute or external symlinks.

Adopt an explicit symlink policy:

- Resolve and materialize safe in-tree file targets where appropriate.
- Reject or skip targets outside the approved source tree.
- Do not reproduce unsafe absolute links into disposable copies.
- Record skipped links and their reasons in execution provenance.
- Do not modify monitored repository symlinks or contents.

Test that hostile symlinks cannot modify Tracker's root or another monitored repository.

## 7. Priority P3 — Low-severity quality and evidence improvements

Review every sub-item of F-17 and address the straightforward durable fixes without expanding Tracker into a larger platform:

- `Rebuild` must verify the ledger before deleting existing projections.
- Improve `Evidence` behavior when `git diff` fails after repository rebasing; preserve useful evidence and report the degraded observation rather than unnecessarily aborting the full assessment.
- Add a bounded `Activity` limit with a safe default and maximum.
- Resolve prompt/session ID collisions on creation rather than relying only on probability.
- Make prompt idempotency documentation accurate about snapshot-time versus live blockers.
- Decide whether to emit or remove unused `BaselineAccepted` vocabulary.
- Make taxonomy payload-version semantics consistent with projected versions.
- Tighten lenient claim suffix matching.
- Document existing HTTP 400 versus 404 behavior; do not silently change a pinned contract without an explicit decision.

Add regression tests for each code change.

Do not prioritize cosmetic refactoring over governance correctness.

## 8. Durable dashboard browser regression evidence

The adversarial review could not independently reproduce the reported nine browser states because the browser assertions and screenshots were temporary and not durably committed.

Make the important browser verification reproducible.

Requirements:

- Commit the browser test harness and assertions.
- Use isolated temporary Tracker roots.
- Never mutate the live development root.
- Never invoke real owner operations.
- Use temporary test-owner authorization only.
- Reproduce the nine representative governance states from Prompt3.1.
- Assert that displayed baseline, task counts, queue buckets, dependency blockers and lifecycle statuses match service results.
- Assert reported, observed, verified and accepted are visibly distinct.
- Assert read-only UI behavior.
- Assert loading, empty, error and success states.
- Test desktop and 390px viewport.
- Capture durable screenshots or machine-readable browser artifacts.
- Test for console errors and page errors.
- Ensure the runner cleans up temporary roots and does not overwrite the live `tracker` binary.

Reuse existing browser dependencies where practical. Do not introduce unnecessary UI or test-framework dependencies.

## 9. Preserve the architecture

These remediation tasks do not authorize an architecture redesign.

Preserve:

- Go backend.
- Local-first operation.
- Filesystem-backed authoritative state.
- Per-project append-only governance ledger.
- Hash-chained JSONL architecture.
- Dual revisions.
- Versioned project semantic contracts.
- Immutable context snapshots.
- Canonical shared service layer.
- CLI as the canonical agent interface.
- MCP and HTTP as complementary transports.
- Pull-based agent interaction.
- Read-only dashboard.
- GEA and its proven implementation constraints.
- Generic Tracker core and project-specific adapters.

Do not introduce:

- PostgreSQL, CockroachDB, Neon or another database server.
- A second authoritative persistence layer.
- A generic workflow engine.
- A separate task-management system.
- Sprints, Gantt charts, timesheets, staffing or scheduling.
- Push notifications or conversational UI.
- Miniapp/Studio-specific concepts in generic core.
- Unnecessary abstractions or dependencies.

The goal is to repair the existing architecture, not replace it.

## 10. Implementation sequencing

Proceed in this order:

**Phase 0 — Safety and baseline**

- Inspect the complete adversarial report.
- Freeze owner operations against live development ledgers.
- Record current working-tree and ledger heads read-only.
- Establish isolated temporary roots for tests.
- Confirm that no test script mutates the development root or monitored repositories.

**Phase 1 — P0 foundational invariants**

Implement F-01 through F-04 and the corresponding tests.

Do not proceed to claim that Tracker is safe for governed use until all four are demonstrated.

**Phase 2 — P1 reliability and dependency integrity**

Implement F-05 through F-07, F-11, F-13 and F-14.

**Phase 3 — P2 operational correctness**

Implement F-08, F-09, F-10, F-12, F-15 and F-16.

**Phase 4 — P3 quality and durable browser verification**

Address applicable F-17 items and add permanent browser regression coverage.

**Phase 5 — Final verification and documentation**

Run the complete test and evidence suite in isolated roots, inspect the final diff, and produce the implementation result.

Do not create another broad planning cycle. If a concrete foundational design issue prevents a safe implementation, document the exact blocker and the smallest required decision rather than silently weakening the invariant.

## 11. Regression and validation requirements

For every finding:

- Inspect the original vulnerable implementation.
- Add a test that demonstrates the failure before the fix where practical.
- Implement the root-cause correction.
- Verify the test fails before and passes after the fix.
- Add negative and concurrency tests where relevant.
- Preserve existing behavior not implicated by the finding.

Run:

- `gofmt`
- `go vet ./...`
- `go test -count=1 ./...`
- Relevant `go test -race` suites.
- Multi-process append and concurrent-reader tests.
- Ledger anchor and integrity verification.
- Owner-authorization negative and positive tests.
- Independent-verification reconciliation tests.
- Approved-baseline consistency matrix.
- Direct and transitive dependency staleness tests.
- Concurrent proposal-resolution tests.
- CLI/MCP/HTTP parity tests.
- Project-name and path-traversal tests.
- Symlink and disposable-worktree isolation tests.
- Migration idempotency tests in isolated roots.
- Browser E2E regression suite.
- Dashboard GET-only and read-only audits.
- Multi-project dogfood assessment in disposable roots.

Do not claim a test passed without actually executing it.

Do not run mutating dogfood assessments on the live root. Assessment and verification that append events must use isolated roots.

## 12. Human checkpoints — strictly separate from agent execution

There are two categories of human decision that must remain outside the agent's authority.

### A. Historical owner-event disposition

Prepare a document under `plans/reviews/` listing:

- Miniapp sequence 120.
- Tracker sequences 38 and 39.
- Their original actor labels.
- Their known execution provenance.
- Their projected consequences.
- The available reaffirmation or supersession choices.
- The exact new authenticated owner operation required for each decision.

Do not perform any of these operations.

The human owner will decide the disposition separately after P0.1 is operational and tested.

### B. Future owner operations

The coding agent must never perform an owner action simply to:

- Unblock a queue.
- Make a dashboard scenario render.
- Satisfy an E2E gate.
- Complete a milestone.
- Produce an implementation report.

Approval-dependent tests must use throwaway roots and test-only owner authorization.

If a real owner action is ever necessary, stop at a clearly documented human checkpoint. The human owner performs the operation independently, and the agent may subsequently inspect its resulting event.

## 13. Documentation and decisions

Preserve previous decisions as immutable historical records.

Append new decisions describing:

- The owner authorization model.
- The definition of independent verification.
- Effective approved-baseline semantics.
- Ledger anchoring and its honest threat model.
- Ledger crash-recovery and salvage behavior.
- Proposal-resolution atomicity.
- Transitive context invalidation.
- Historical import and staleness semantics.
- Symlink handling in disposable execution.

Update README and DEV only where existing operational claims have become inaccurate.

Do not claim production-grade security, cryptographic immutability or sandbox isolation.

## 14. Final implementation report

Write:

`plans/execution/prompt5-remediation-result.md`

Include:

1. Executive summary and final BLOCK status assessment.
2. Every finding F-01 through F-17 and its disposition.
3. Exact files and components changed.
4. Root cause and durable correction for each fixed finding.
5. New regression tests and their red/green evidence.
6. Exact commands and test results.
7. Ledger and governance integrity verification.
8. Human authorization mechanism and security boundaries.
9. The three historical owner events and their unresolved human disposition.
10. Remaining limitations and known risks.
11. Any deferred items with specific rationale.
12. A clear recommendation on whether Tracker is ready for continued dogfooding, broader internal use, or external adoption.

No finding may disappear merely because a related test passes.

Mark every finding as one of:

- FIXED AND VERIFIED
- FIXED, NOT FULLY REPRODUCED
- NOT FIXED
- DEFERRED WITH RATIONALE
- REQUIRES HUMAN OWNER DECISION
- NOT APPLICABLE, WITH EVIDENCE

## 15. Final execution instructions

Proceed autonomously. Do not ask routine clarification questions.

Investigate underlying causes rather than applying superficial patches.

Preserve the original source history and do not modify monitored repositories.

Do not commit or push. The working tree is the deliverable.

Do not perform live owner operations or request owner credentials.

If the implementation is too large to complete safely in one pass, complete the highest-priority work packages honestly and report exactly what remains. Never mark the BLOCK verdict as lifted while any P0 invariant remains unproven.

**Definition of done:** F-01 through F-04 are demonstrably fixed with permanent regression tests; no coding agent can confer owner authority upon itself; reported test claims cannot produce verification; authoritative history has truncation detection and explicit recovery rules; all consumers agree on the approved baseline; transitive dependencies and concurrency are handled correctly; the remaining findings have been remediated or explicitly dispositioned; and all validation evidence is reproducible without changing live governance state.

Stop after producing the implementation report. A separate adversarial review will follow.

**My architectural recommendation:** keep the four P0 fixes as the non-negotiable gate. In particular, don't let an agent receive the owner credential merely to make its own tests pass, and don't let a passing agent report count as independent validation. Those two corrections determine whether Tracker is genuinely a governance system rather than an elaborate task-status reporting system.

The historical approval events should remain untouched until you personally decide how to handle them through the new authorization mechanism.