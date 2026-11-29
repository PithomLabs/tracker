## Review

**My verdict: Not yet. The roadmap is good enough for owner review, but I would not import it as the operational v2 baseline yet.**

The reconstruction is a substantial improvement over v1. The 72-item scratch import, 55 criteria-bearing leaves, 25 dependency edges, and zero unresolved references are encouraging.&#x20;

miniapp-studio-harvest-proof.md



However, I see three things to address.

## **1. Structural blocker: Tracker cannot distinguish sections from tasks**

This is more serious than a cosmetic classification problem.

All 72 imported items still have `kind: section`. The 17 structural headings have no acceptance criteria, but the report does not prove that Tracker excludes them from assessment and queue generation.

In fact, the old v1 assessment included all 48 imported items. We should not assume that empty criteria automatically prevent structural headings from appearing as work.&#x20;

miniapp-studio-baseline-rebuild.md



**Remedy:** Implement the smallest proper distinction in Tracker:

- `section`: organizational heading, never an actionable queue entry.
- `task`: independently assessable work package.
- Preserve parent-child relationships and dependencies.
- Ensure assessment and queue logic operate on tasks, not structural sections.

Add regression tests proving that the 17 structural nodes do not appear as actionable work and all 55 work packages do.

## **2. Structural blocker: no supported live source update**

The report confirms there is no supported operation to register the corrected roadmap as the existing project's source.&#x20;

miniapp-studio-baseline-rebuild.md



**Remedy:** Add an owner-gated manifest-source update operation. It must preserve the existing history, validate the source against the project's allowlisted repositories, and record the source change. Do not reset the project or manually rewrite the manifest.

Then import the corrected source normally as proposed v2.

## **3. One content correction**

`G0-D3` is explicitly described as a closed decision with no remaining work, but it is included among the 55 actionable leaves.&#x20;

miniapp-studio-roadmap-v2.md



Move it into the governance section as a historical closed-decision note rather than an actionable task. It should not appear in the ready queue.

## **What about prioritization?**

This is a separate capability gap.

The candidate gives Tracker 25 dependency edges, which provide a useful basis for identifying blockers. But it does not define priority metadata or a ranking mechanism. The current queue is roadmap-ordered, not priority-ranked.&#x20;

AGENTS(20261129-092317).md



Do not confuse `P0`–`P9` in this roadmap with priority levels; they identify phases.

I recommend a subsequent focused enhancement:

- Owner-assigned P0–P3 priority.
- Automatically derived downstream blocking impact.
- Ready-task ordering based on priority, blocking impact, then roadmap order.
- Clear visibility into important tasks that are currently blocked.

Agents may recommend priorities, but the owner controls authoritative priority.

## **My decision**



Roadmap approved as a review candidate

Live v2 import deferred



The execution sequence should be:

1. Correct G0-D3 in the roadmap.
2. Fix Tracker's section/task distinction and queue behavior.
3. Implement the owner-gated source-update operation.
4. Import v2 as proposed, inspect the actual generated baseline, and have the human owner approve it.
5. Reassess against the newly approved baseline using fresh evidence.
6. Add priority ranking as a focused Tracker enhancement.

**Do not spend time rebuilding the roadmap again.** Preserve the existing review package and scratch proof. The remaining work is primarily in Tracker's importer and governance interfaces, not another round of roadmap authoring.



## IMPLEMENT BELOW

The prompt below keeps the work focused on the two actual Tracker blockers: distinguishing structural roadmap sections from actionable work, and safely updating a project's registered roadmap source. It also corrects the closed D-3 item without expanding this change into a priority-ranking redesign.

# Tracker: Fix Roadmap Import Semantics and Governed Source Updates

## Role

You are the senior Go engineer responsible for implementing a narrowly scoped correction to `github.com/PithomLabs/tracker`.

Work from the current repository state. Inspect the actual implementation before deciding how to change it. The existing source code, data formats, ledger invariants, and established authorization mechanisms are authoritative.

This is an implementation task, not another planning-only exercise. Write a concise execution plan, then implement, test, and document the changes in the same work cycle. Do not stop for another round of plan approval unless you discover a genuine blocker that makes safe implementation impossible.

## Objective

Make Tracker capable of importing a roadmap without treating every heading as an actionable task, and provide a human-authorized, auditable way to change a project's registered roadmap source.

The implementation must solve these underlying problems:

1. Structural roadmap headings and actionable work items are currently indistinguishable after Markdown import. This can cause organizational headings to become fake work in assessments and queues.
2. Tracker has no supported operation to update a project's registered roadmap source safely. A corrected roadmap therefore cannot be registered through a governed operation without resorting to destructive workarounds.
3. The candidate roadmap contains `G0-D3`, a closed historical record that must not be represented as actionable work.

Keep this work within Tracker. Do not redesign Miniapp Studio or change its monitored repository.

---

## 1. Establish the current implementation facts

Before editing, inspect and document the relevant current code paths:

- Markdown interpretation and baseline import.
- Baseline item schema and serialization/deserialization.
- Item hierarchy, parent/child relationships, aliases, and dependency parsing.
- Assessment item iteration and status calculation.
- Queue derivation and actionable item selection.
- CLI, HTTP, and MCP entry points for baseline/source operations.
- Project manifest ownership and source allowlist validation.
- Human owner checkpoint / operation-fingerprint authorization.
- Append-only ledger event model, hash-chain handling, and persistence guarantees.
- Existing tests and compatibility fixtures for historical baselines.

Do not assume that the current `kind` field means structural-versus-actionable. Determine what it actually represents and preserve its existing meaning.

Record the relevant files and functions in the implementation notes. Do not spend time producing a broad architecture review.

## 2. Implement an explicit structural-versus-actionable distinction

### Required behavior

Tracker must distinguish:

- **Structural node:** organizes the roadmap, establishes hierarchy, or provides context. It is not an executable work item.
- **Actionable item:** represents a piece of work that can be assessed, blocked, made ready, verified, and accepted under Tracker's existing governance model.

Do not overload or silently reinterpret an existing field if it already has another purpose. Introduce the smallest compatible schema distinction needed. A field such as `node_role`, `assessment_role`, or an equivalent is acceptable if it fits the existing design.

The resulting behavior must be explicit and deterministic:

| Behavior                            | Structural node                               | Actionable item                    |
| ----------------------------------- | --------------------------------------------- | ---------------------------------- |
| Preserve in imported hierarchy      | Yes                                           | Yes                                |
| Can have child nodes                | Yes                                           | As supported by the existing model |
| Independently assessed as work      | No                                            | Yes                                |
| Appears as a work item in the queue | No                                            | Yes                                |
| Can receive a work-item status      | No                                            | Yes                                |
| Can be a dependency target          | No, unless existing semantics prove otherwise | Yes                                |

### Backward compatibility

This is critical.

Existing baselines may contain records created before the new distinction existed. Do not reinterpret historical records in a way that silently changes their assessment or queue behavior.

- Missing new metadata must retain the historical behavior for old records.
- New imports must explicitly classify structural nodes and actionable work items.
- Old baseline files must continue to load and serialize safely.
- Do not rewrite historical baseline files or migrate existing ledger events.
- Do not change the meaning of the existing roadmap `kind` or classification taxonomy.

Document the compatibility rule and test it.

### Markdown/import behavior

Inspect the actual Markdown grammar before choosing the authoring syntax. Implement a documented, deterministic way to mark or infer structural nodes and actionable items.

Prefer explicit classification over fragile guesses based solely on heading depth, wording, or the presence of acceptance criteria.

The parser must:

- Preserve the roadmap hierarchy.
- Import structural headings as structural nodes.
- Import actual work as actionable items.
- Preserve stable IDs and aliases.
- Preserve the supported dependency syntax and existing dependency behavior unless a change is strictly required.
- Reject malformed or ambiguous classifications with useful diagnostics rather than silently guessing.
- Avoid silently generating dependencies from unsupported syntax.
- Reject dependency edges that target structural-only nodes, with a clear error identifying the offending source and target.

Do not introduce a large new Markdown language or unrelated parser redesign.

### Assessment and queue invariants

Update all relevant shared service logic so that:

1. Structural nodes are never independently assessed as work.
2. Structural nodes never appear as actionable queue entries.
3. Structural nodes do not acquire misleading statuses such as `ready`, `waiting`, or `in-progress`.
4. Actionable descendants remain assessable and appear in the queue according to existing rules.
5. A structural parent does not suppress, duplicate, or otherwise distort the status of its actionable children.
6. Dependencies continue to be evaluated against actionable items.
7. Existing rules for independent verification, human acceptance, approved baselines, and readiness remain unchanged.

Do not solve this only in the dashboard or CLI presentation layer. Correct the shared domain/service behavior so that CLI, HTTP, MCP, and dashboard consumers cannot disagree.

---

## 3. Implement a governed roadmap-source update operation

Add the smallest supported operation that allows the project owner to update the registered roadmap source for an existing Tracker project.

Inspect the current manifest and authorization architecture first. Follow existing naming, command, service, and error-handling conventions. Do not invent a parallel authorization system.

### Authorization

The operation must:

- Require the existing interactive human-owner authorization/checkpoint mechanism.
- Bind authorization to the exact operation and its parameters using the existing operation-fingerprint approach.
- Require a fresh authorization for the proposed source change.
- Reject agent claims, reports, or ordinary agent sessions as authorization.
- Fail closed if owner authorization is unavailable or invalid.

Do not add passwords, FIDO2, multi-user identity infrastructure, or a new identity provider.

### Source validation

Before accepting an update:

- Confirm that the target project exists.
- Validate the proposed source against that project's existing source allowlist.
- Resolve and validate paths safely; reject path traversal and symlink-based escapes.
- Reject missing, unreadable, unsupported, or malformed roadmap sources.
- Calculate and record a content digest for the registered source.
- Preserve the previous source and its digest in the audit record.
- Ensure that the new source belongs to the correct project and cannot change another project's configuration.

Do not broaden the allowlist or weaken existing repository isolation merely to make the operation succeed.

### Audit and persistence

A successful source update must be represented by an append-only governance event using the existing ledger and event conventions.

The event must provide enough information to reconstruct what changed, including:

- Project identity.
- Previous source reference and digest.
- New source reference and digest.
- Operation identity or fingerprint.
- Human-owner actor/provenance as established by the existing checkpoint.
- Timestamp and any other required standard event fields.

Preserve hash-chain integrity. Never rewrite or delete earlier events.

The manifest and ledger must not be left silently inconsistent if persistence fails partway through the operation. Inspect existing persistence primitives and implement a recoverable, tested update sequence consistent with Tracker's architecture. Document the authoritative record and recovery behavior.

This operation changes the registered source only. It must not:

- Replace an approved baseline.
- Import a new baseline automatically.
- Approve or adopt a proposed baseline.
- Reset a project.
- Modify assessment history.
- Rewrite historical events or owner actions.

A subsequent import/adoption remains a separate governed operation under existing rules.

### Interfaces

Expose the operation through the canonical CLI and shared service layer. Add HTTP or MCP exposure only where the existing architecture requires parity for comparable governed operations.

Do not implement separate business logic for each interface.

All interfaces must enforce the same authorization, validation, and audit invariants.

---

## 4. Correct the closed G0-D3 roadmap record

The roadmap candidate previously included `G0-D3` as a criteria-bearing leaf even though it is explicitly a closed record concerning B0–B5 numbering, with no remaining work.

It must not become an actionable queue item.

If the exact candidate roadmap is available in the workspace:

- Read the original source.
- Prepare a corrected copy or patch in Tracker's `plans/` review area.
- Preserve the historical decision and its explanation as a structural or historical record.
- Remove it from the actionable-work count.
- Do not edit the monitored Miniapp Studio repository.

If the candidate source is not available, do not reconstruct or invent its contents. Record the required correction in the implementation report and create a focused import fixture representing a closed historical record that is explicitly non-actionable.

The corrected candidate must preserve the distinction between:

- Closed historical decisions.
- Current governance gates.
- Actual engineering work.

Do not turn `P0`–`P9`, `B0`–`B5`, `R0`–`R8`, or other roadmap numbering into priority values.

---

## 5. Regression and integration tests

Tests must demonstrate the invariants, not merely the presence of new fields or successful parsing.

### Schema and compatibility tests

- New structural and actionable classifications round-trip through serialization.
- Old baselines without the new classification metadata retain their previous behavior.
- Existing fixtures continue to load.
- Unknown or invalid classification values fail clearly.
- Existing roadmap `kind` semantics remain unchanged.

### Import tests

Create a representative Markdown fixture with:

- A root roadmap.
- Multiple structural phase/group headings.
- Multiple actionable work items.
- A structural node with several actionable descendants.
- A closed historical decision that must remain non-actionable.
- Valid dependencies between actionable items.
- An invalid dependency targeting a structural node.
- Stable IDs and aliases.

Assert the imported hierarchy, classifications, acceptance criteria, and dependency graph exactly.

Also test malformed classification markers and alias collisions using the repository's established rules.

### Assessment and queue tests

Prove that:

- Structural nodes are absent from assessment work-item iteration.
- Structural nodes are absent from the actionable queue.
- Actionable descendants are still assessed and queued.
- Dependencies block and unblock actionable items correctly.
- Existing verification-before-acceptance rules remain intact.
- Approved-baseline authority and proposal handling remain unchanged.
- The closed historical decision is not exposed as ready work.

Do not rely on a UI-only assertion. Test the underlying service or domain result.

### Source-update authorization and persistence tests

Test:

- Missing owner authorization is rejected.
- Invalid or stale operation fingerprints are rejected.
- Changing any material operation parameter invalidates the authorization.
- An allowed source can be registered by an authorized owner.
- A source outside the allowlist is rejected.
- Path traversal and symlink escape attempts are rejected.
- Missing or malformed sources are rejected.
- A successful update appends exactly the expected audit event.
- The event contains the previous and new source references and digests.
- Ledger hash-chain integrity remains valid.
- Persistence failure does not silently leave manifest and ledger inconsistent.
- Retrying or recovering from an interrupted update behaves deterministically.
- No baseline is approved, adopted, or replaced by this operation.

Use temporary projects, isolated directories, fake/test authorization implementations, and disposable data. Never perform this operation against a live user project during testing.

### Interface parity

Where an operation is exposed through more than one interface, prove the same underlying behavior and authorization rules apply. Avoid duplicating test logic unnecessarily.

---

## 6. Priority is explicitly out of scope

Tracker currently derives dependency blockers and roadmap-ordered readiness, but it does not have an authoritative priority-ranking model.

Do not conflate roadmap phase numbers with priorities. Do not introduce `P0`–`P3`, weighted scoring, critical-path ranking, downstream-impact scores, or automated priority assignment in this change.

Record a short follow-up recommendation in the implementation notes:

- Owner-controlled priority metadata could be a future enhancement.
- Agents may recommend priority, but must not assign authoritative priority.
- Dependency readiness and priority are separate concepts.
- A future priority model should be introduced as a separately scoped change.

Do not let this follow-up expand the implementation scope.

---

## 7. Scope and safety boundaries

### Permitted

- Modify Tracker application code, schemas, parser, shared services, CLI/API surfaces, and tests as required.
- Add focused documentation and fixtures.
- Add implementation notes under Tracker's `plans/` directory.
- Use temporary/scratch projects for integration testing.
- Read the Miniapp Studio roadmap and related evidence if available, without modifying that repository.

### Prohibited

- No commits or pushes.
- No deployments.
- No live roadmap-source updates.
- No live baseline imports, approvals, adoptions, resets, or migrations.
- No writes to monitored Miniapp Studio repositories.
- No edits or deletions of historical ledger events, assessments, reports, or baselines.
- No automatic reaffirmation or supersession of historical owner actions.
- No modification of historical backup archives.
- No broad Tracker architecture rewrite.
- No new UI framework or project-management features.
- No unrelated security-hardening project.

Keep the existing append-only governance history intact.

---

## 8. Verification and completion criteria

Run the repository's relevant formatting, static analysis, build, and test commands. Use the project's documented test environment and report any tests that were skipped, gated, or unable to run.

Do not report a database or integration suite as passing if it did not actually execute.

At minimum, provide evidence for:

1. Old baseline compatibility.
2. New structural/actionable import behavior.
3. Structural nodes excluded from assessment and queue work.
4. Actionable children and dependencies behaving correctly.
5. Closed G0-D3 fixture excluded from actionable work.
6. Owner authorization enforced for source updates.
7. Source allowlist and path-containment checks enforced.
8. Source changes represented by append-only ledger events.
9. Persistence failure and recovery behavior tested.
10. Existing ledger integrity and unrelated Tracker behavior preserved.

### Deliverables

Under Tracker:

- Implemented code changes.
- Regression and integration tests.
- Updated user/developer documentation for the Markdown classification syntax and source-update operation.
- `plans/` implementation report containing:
  - Root causes found.
  - Files and components changed.
  - Schema and compatibility decisions.
  - Exact command and interface for a future authorized source update.
  - Test commands and actual results.
  - Tests skipped or blocked, with reasons.
  - Persistence and recovery behavior.
  - G0-D3 correction status.
  - Remaining limitations and the separate priority follow-up.

### Final response format

Finish with a concise engineering report:

- **Implemented:** what changed.
- **Verified:** tests actually executed and their results.
- **Compatibility:** how historical baselines are handled.
- **Governance:** how source updates are authorized and audited.
- **Not performed:** confirm no live owner operations, baseline imports, approvals, deployments, commits, or pushes occurred.
- **Remaining blocker:** state plainly whether the candidate roadmap is now technically importable as a proposal, and identify any remaining manual owner decision.

Do not claim the new roadmap is approved or operationally active. Implementation of the mechanism is not authorization to use it.

This keeps priority ranking separate from the import/governance correction, so the coding agent can resolve the actual live-import blockers without turning the task into another Tracker redesign.