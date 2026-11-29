The latest `main` branch currently matches commit `19cdea3d21c16a5a763b06f7273e1cf85d5627cf` (the same SHA recorded in your assessment). So the generated assessment did inspect the current repository revision; this is not primarily a stale-checkout problem.

The bigger problem is the generated baseline itself. `v1.json` contains 48 entries, and **all 48 are classified as&#x20;**`section`. It has almost no acceptance criteria: only one entry has criteria, containing ten phase-level exit statements. It also mixes the ultimate roadmap, its reconciliation appendix, and the W1 DBOS decision into one task hierarchy. That is a document-heading import, not a useful engineering-governance baseline.

I’m checking the source roadmap and current repository evidence now so the execution prompt can require a meaningful, evidence-based task model rather than merely rerunning `harvest` or polishing the same 48 headings.

My recommendation is to have the agent rebuild the **baseline as a governed, dependency-aware engineering roadmap**, not simply rerun the importer. The key correction is to separate actual work packages from document structure, preserve owner decisions, and prevent the open D-4 umbrella approval from incorrectly blocking unrelated work.

I’ve included the current repository revision and the issues found in the existing baseline in the prompt.

# Execute: Rebuild the Miniapp Studio Tracker Baseline

## Role

Act as a senior software architect, engineering-governance analyst, and experienced operator of the currently implemented Tracker.

Your assignment is to establish a substantially better, reviewable Tracker baseline for the existing Miniapp Studio repository.

This is a baseline reconstruction and evidence-gathering task. It is **not** a request to redesign Tracker, implement Miniapp Studio features, or conduct another general adversarial review.

The objective is to make Tracker useful for governing the actual Miniapp Studio engineering roadmap: meaningful work items, explicit acceptance criteria, correct dependencies, evidence-based current-state assessment, and honest separation of proposed work from owner-approved decisions.

Execute the work. Do not merely write another plan describing how it might be done.

---

## 1. Target and reference material

Tracker project:

- Project name: `miniapp-studio`
- Repository: `https://github.com/PithomLabs/miniapp-studio`
- Local repository path recorded in the existing project baseline: `/home/chaschel/Documents/go/miniapp-studio`
- Branch: `main`
- Last verified repository HEAD: `19cdea3d21c16a5a763b06f7273e1cf85d5627cf`

The latest GitHub `main` revision checked for this task was the same SHA recorded by the existing Tracker assessment. Verify the current remote HEAD and local checkout before relying on that revision. Do not assume it has remained unchanged.

Read these supplied reference files:

- `AGENTS(20261129-092317).md` — Tracker's current mechanism and operating specification.
- `BASELINE.md` — existing procedure for using Tracker to assess a codebase.
- `asm-miniapp-studio-20261129-085804-922dd82c.json` — previous assessment.
- `v1.json` — previously generated baseline.

These are reference materials. Do not modify them.

Read the current repository's relevant sources, particularly:

- `AGENTS.md`
- `plans/miniapp-studio-ultimate-roadmap.md`
- `plans/owner-gate-results.md`
- `plans/prompt40_review.md`
- `docs/rpa-s2-dbospilot-evidence.md`
- Other directly relevant ADRs, plans, implementation evidence, code, and tests discovered during the investigation.

The code is the authority for what is implemented. A roadmap, proposal, review report, or acceptance claim is not proof of implementation.

---

## 2. Why the existing baseline must be corrected

The existing baseline is not an adequate engineering-governance model.

The generated `v1.json` contains 48 items. All 48 are classified as `section`. It has 45 parent-child relationships, but only one item has acceptance criteria: the broad Phase 0–9 section, with ten phase-level criteria.

It effectively converts document headings into work items. It does not sufficiently translate the roadmap into independently assessable engineering deliverables.

The existing assessment reports:

| Status                 | Count |
| ---------------------- | ----- |
| Blocked                | 1     |
| Not started            | 40    |
| Implemented-unverified | 5     |
| In progress            | 2     |

Its evidence includes only:

- `go vet ./...`
- `go test -short -count=1 ./...`

Both passed in the isolated execution recorded by Tracker. Do not exaggerate what these runs prove.

The assessment does not establish that the 48 imported headings are suitable work packages. Nor does a passing project-wide test suite prove every roadmap requirement.

The generated root item is blocked because D-4 umbrella approval remains open. Investigate whether the previous agent incorrectly propagated that governance decision into a blanket project-wide blocker. D-4 must be represented according to its actual scope.

**Do not preserve the current structure merely because it already exists in the ledger.**

---

## 3. Binding architecture and governance rules

Respect the following architectural model:

1. There are exactly two AI entity categories: **Brains** and **Hands**.
2. Brains are coding agents and agent harnesses that reason, plan, decide, orchestrate, and select tools.
3. Hands are specialized agents generated by Miniapp Studio and responsible for their domain capabilities and execution.
4. Miniapp Studio is the agent factory and lifecycle platform, not a third AI entity category.
5. Tracker is one specialized Studio-generated Hand for project governance. It can remain independently usable, but it does not become another platform or governance plane between Studio and coding agents.
6. Studio owns the generated agents' lifecycle. Tracker owns its own project-governance records, task/dependency rules, evidence assessment, and acceptance history.
7. Do not create duplicate sources of truth or redesign the existing Studio/Tracker responsibility boundary.

Tracker remains the current local-first, append-only governance system described in its supplied `AGENTS.md`.

Additional rules:

- Preserve the existing Tracker implementation and its current contracts.
- Do not modify Tracker application code or architecture.
- Do not make Tracker a project-management suite.
- Do not invent status, owners, schedules, estimates, or approval decisions.
- Agent reports are claims, not independent verification.
- A human owner alone performs owner-only governance operations.
- Existing historical records and assessments must remain intact.

---

## 4. Establish the actual source authority

Before reconstructing the roadmap, build a source-authority table in your review report.

The following distinctions are important.

### 4.1 Ultimate Roadmap

`plans/miniapp-studio-ultimate-roadmap.md` identifies itself as a unified product and engineering roadmap with status **PROPOSAL for Project Owner ratification**.

It contains both proposed umbrella scope and owner-approved amendments.

Preserve these distinctions:

- D-1: OPEN.
- D-2: OPEN.
- D-3: CLOSED. B0–B5 numbering is canonical.
- D-4: OPEN. Approval of the umbrella roadmap.
- D-5: OPEN.

Part II, Prompt31.1 reconciliation, contains owner-approved amendments. Preserve its canonical decisions, including:

- B0–B5 milestone numbering.
- The two distinct UI roadmaps, A and B.
- The F0 domain-core structure.
- The R0–R8 productization roadmap.
- The environment and track reconciliation.
- The explicit distinction between accepted, implemented, designed, planned, partial, and deferred capabilities.

Do not silently treat every statement in the proposal as owner-approved merely because it appears in the same document.

### 4.2 D-4 must not become a blanket blocker

D-4 concerns ratifying the umbrella roadmap under which existing streams and B-milestones continue.

Do not make the entire Miniapp Studio project blocked simply because D-4 remains open.

Represent the umbrella-ratification decision as a specific governance item. Apply it as a dependency only where the source actually requires it.

Existing approved streams and work that are independently authorized must not be blocked by an invented dependency on D-4.

Likewise, D-1, D-2, and D-5 must be represented as specific unresolved decisions, not generic blockers on all unrelated engineering work.

### 4.3 W1 / DBOS decision

There is a material status discrepancy requiring explicit handling:

- `plans/owner-gate-results.md` records an owner-authorized **PILOT** decision for W1 only, dated November 28, 2026.
- `docs/rpa-s2-dbospilot-evidence.md` preserves that bounded pilot authorization and the associated evidence.
- `plans/prompt40_review.md` contains a later review recommending an ADOPT disposition and describes further verification.

Do not silently promote the owner-recorded PILOT to ADOPT merely because a review recommends it.

Inspect the latest evidence and identify whether a formal owner decision superseding PILOT exists. If none exists, record the discrepancy as an unresolved governance decision and retain the narrower authorized scope.

Do not turn W1-specific DBOS evidence into approval for general platform-wide DBOS adoption or all Class D workloads.

### 4.4 Agent protocol

The repository's `AGENTS.md` is an agent-facing protocol marked Proposed. Treat it as a useful source of intended behavior, but not proof that every described protocol stage is implemented.

Verify the actual implementation in the repository before assigning implementation status.

---

## 5. Reconstruct a useful engineering roadmap

Design a coherent work breakdown from the source material. Do not import every heading as an independent task.

The roadmap must preserve the source's structure and vocabulary without creating duplicate work.

### 5.1 Primary delivery sequence: Phase 0–9

Use the canonical Phase 0–9 sequence in §9.2 of the Ultimate Roadmap as the primary delivery sequence.

Represent meaningful deliverables within these phases as separately assessable work items.

The roadmap includes:

- Phase 0 — Foundations.
- Phase 1 — Contracts and tenancy design.
- Phase 2 — Class A/B substrate and Catalog v0.
- Phase 3 — Effects and capability boundary.
- Phase 4 — CI as the third proof.
- Phase 5 — Resident agent and handoff.
- Phase 6 — Per-PR Application Preview.
- Phase 7 — Class C/D and Runs UI.
- Phase 8 — Staging.
- Phase 9 — Production and the operating loop.

Break down the phases into actual outcomes. For example, Phase 3 contains distinct deliverables around the capability proxy, token broker, effect ledger, reconciliation, kill switch, and tenant/principal limits. These should not be collapsed into one vague heading if they can be independently assessed.

Do not turn every paragraph into a task. Group logically related deliverables where independent completion and verification would not be meaningful.

### 5.2 Preserve the six tracks

Retain the track vocabulary and relationships:

- RT — RPA runtime framework.
- T — Tenancy.
- S — Studio control plane and UI.
- E — Engineering lifecycle.
- H — Handoff and continuity.
- O — Observability.

Use these as workstream classifications or references where supported by Tracker's current schema. Do not invent new Tracker features merely to store labels.

### 5.3 Preserve Roadmap A and Roadmap B

Do not merge the two UI experiences into one undifferentiated workstream.

- Roadmap A is the Engineering Studio / Focus Console, including B0–B5.
- Roadmap B is the Automation Operations Studio for operators, QA, and management.

Roadmap B is identified as planned, not implemented. Its proposed information architecture must not be presented as existing functionality.

Avoid duplicating the same implementation task merely because it appears in both a track and a roadmap.

### 5.4 Preserve R0–R8 without duplicating Phase 0–9

The R0–R8 roadmap in PII.5 is a productization roadmap attached to the main delivery sequence.

It is not a replacement for Phase 0–9 and must not renumber or reorder that sequence.

Represent its meaningful commitments and dependencies without duplicating deliverables already captured in the primary roadmap. Preserve the stated relationship between the R-series and the B-series.

In particular:

- Do not confuse B0–B5 with R0–R8.
- R7 includes quota/metering concerns, but billing/invoicing productization remains deferred.
- R8 is an enterprise-scale stage, not an immediate implementation commitment.

### 5.5 Work-item quality requirements

Every actionable leaf item must have:

1. A clear outcome-oriented title.
2. A concise statement of scope.
3. Explicit, objectively reviewable acceptance criteria.
4. A source reference to the governing document section or relevant code.
5. Dependencies where there is a genuine prerequisite.
6. A distinction between implementation, design/ADR, governance decision, and validation work.

Acceptance criteria must be specific enough that a later agent can determine whether the requirement has been satisfied.

Avoid vague criteria such as:

- "Complete the feature."
- "Make it production ready."
- "Ensure everything works."
- "Implement according to the roadmap."

Prefer observable outcomes, such as:

- A specified interface or behavior exists.
- A documented ADR resolves a named decision and records the selected trade-off.
- A named test demonstrates a defined invariant.
- A negative test proves an unauthorized operation is refused.
- An exact artifact or digest is recorded.
- An owner approval is required and recorded before a specified operation.

Use the dependency syntax supported by the current Tracker importer. Do not invent syntax. Confirm the resulting dependency graph through `harvest`.

---

## 6. Establish actual implementation state

Inspect the current Miniapp Studio source repository at the verified commit.

Use the latest source code, tests, migration files, handlers, CLI commands, manifests, deployment logic, and evidence documents.

The PII.1 capability status matrix is a useful starting point, but its November 27 status labels are not substitutes for current code inspection.

For each meaningful work package, establish whether the repository provides evidence of:

- Implemented behavior.
- Partial implementation.
- Design or documentation only.
- Explicitly planned work.
- Deferred or blocked work.
- Missing evidence.

Use exact repository paths and test names in your findings.

Do not mark a roadmap item complete because:

- Its design exists.
- A previous agent reported completion.
- A section says "accepted."
- A test unrelated to the requirement passes.
- A UI fixture or mock displays the intended state.

Keep these concepts distinct:

- Agent-reported work.
- Observed repository changes.
- Independently verified results.
- Human owner acceptance.

Do not convert one category into another.

---

## 7. Tracker operating procedure

Use the currently implemented Tracker binary and its real command contracts.

Start by inspecting relevant command help and the current project state. Confirm:

- Tracker root.
- Project manifest.
- Existing baselines and their approval status.
- Ledger integrity and head.
- Existing assessments and reports.
- Current roadmap-source configuration.
- Supported ways to create or select a revised roadmap input.

Use the supplied `BASELINE.md` and `AGENTS.md` as procedure references, but verify their commands against the installed binary.

### Immutable history

The existing v1 baseline is historical evidence. Do not overwrite, edit, or delete it.

Do not edit or rewrite the append-only ledger, existing assessments, reports, contexts, or snapshots.

Do not reuse old session reports as evidence for newly structured work items without proving that their contexts and task references remain valid.

### Creating a revised candidate

First determine how the current Tracker implementation supports a revised roadmap source and a new baseline version.

Preferred outcome:

- A new, reviewable proposed baseline version (v2 if available).
- Generated through supported Tracker commands.
- Existing v1 preserved.
- No manual fabrication or editing of baseline JSON.
- No direct ledger manipulation.

If the current manifest or importer does not support a safe revised source without a privileged operation, do not bypass that limitation.

Instead, prepare the corrected roadmap source and baseline reconstruction package in Tracker's review/planning area, document the exact technical limitation, and identify the required human-controlled next step.

Do not modify the Miniapp Studio monitored repository merely to make the importer accept a new roadmap source.

Do not directly rewrite the live project manifest. Use only a supported Tracker operation. If there is no supported operation, report the blocker rather than silently changing the source of truth.

### Approval boundary

The revised baseline must remain PROPOSED pending human review and approval.

Never execute:

- `approve-baseline`
- `reject-baseline`
- `accept-item`
- `resolve-proposal`
- `adopt-draft`
- `migrate-ledger --apply`

Do not spoof `actor:owner`, invoke privileged service methods directly, or bypass interactive confirmation.

Do not accept tasks or resolve the outstanding roadmap decisions.

### Assessment boundary

According to the supplied Tracker operating specification, operational assessment, context issuance, and task registration require an approved baseline.

Therefore, do not force an assessment against an unapproved candidate.

Do not create new completion claims or assessment reports against the candidate before the human approval boundary is crossed.

The existing assessment must remain available as historical evidence. Explain what will need to be reassessed after approval.

---

## 8. Validation coverage

Inspect the actual test commands and their relevance before proposing validation coverage.

The prior assessment independently executed:

- `go vet ./...`
- `go test -short -count=1 ./...`

Both passed. Preserve that evidence accurately.

Do not assume these commands verify all roadmap tasks. In particular, inspect whether short-mode tests skip Neon-dependent integration tests.

For each proposed validation command:

- State exactly what it tests.
- Identify the relevant packages or behaviors.
- Identify the task IDs it genuinely covers.
- Distinguish unit tests, integration tests, static analysis, live infrastructure checks, and manual owner operations.
- Do not assign project-wide wildcard coverage without explicit owner approval.
- Do not invent a validation result or claim an unexecuted command passed.

The objective is a credible validation map, not an artificially high number of verified tasks.

---

## 9. Required deliverables

Create a review package under the Tracker root, without committing or pushing anything.

At minimum, produce:

### A. Baseline reconstruction report

`plans/reviews/miniapp-studio-baseline-rebuild.md`

Include:

1. Executive summary and verdict on the previous baseline.
2. Verified repository branch and commit SHA.
3. Source-authority table.
4. Open governance decisions and conflicting decision records.
5. Explanation of the corrected task hierarchy.
6. Work-item inventory with titles, acceptance criteria, and dependencies.
7. Current implementation/evidence summary.
8. Validation commands and their real coverage.
9. Comparison between the original v1 structure and the revised candidate.
10. Exact outstanding human approval steps.

### B. Revised baseline candidate

If supported by the current Tracker implementation, generate a new proposed baseline through the normal CLI and preserve its generated identity and source hashes.

Do not invent IDs or edit the generated JSON manually.

If import is blocked by a current interface limitation, provide the corrected roadmap source in the review/planning area and explain precisely how it should be introduced through a supported operation.

### C. Dependency and taxonomy proof

Record the output of the relevant `harvest` operation and verify:

- No unknown dependency references.
- No duplicate edges.
- No self-dependencies.
- No cycles.
- No accidental dependencies caused by ambiguous prose.
- The Phase 0–9 sequence is preserved.
- R0–R8 dependencies are preserved separately.
- B0–B5 and R0–R8 are not confused.
- Roadmap A and Roadmap B remain distinct.
- D-1, D-2, D-4, D-5 are not blanket blockers.

### D. Human handoff

Provide the exact next human command or decision, if any, but do not execute it.

State whether the baseline is ready for owner review or remains blocked by a specific Tracker implementation limitation.

---

## 10. Acceptance criteria for this assignment

The assignment is complete only when all applicable criteria below are satisfied:

1. The latest Miniapp Studio repository revision has been verified.
2. The supplied reference files have been read and preserved.
3. The previous v1 baseline and assessment remain unchanged.
4. The revised roadmap is materially more useful than a list of document headings.
5. Every actionable leaf has meaningful acceptance criteria.
6. Dependencies reflect actual prerequisites and pass Tracker validation.
7. Phase 0–9 remains the primary delivery sequence.
8. RT/T/S/E/H/O, Roadmap A/B, B0–B5, and R0–R8 retain their intended distinctions.
9. Proposed, owner-approved, implemented, partial, deferred, and unverified states are not conflated.
10. The D-4 decision is not used to block unrelated work.
11. The W1 DBOS decision discrepancy is visible and not silently resolved.
12. Validation coverage is evidence-based and not inflated.
13. No owner-only action has been performed.
14. No source repository code or planning documents have been modified.
15. No Tracker implementation, ledger, or historical baseline has been rewritten.
16. No commits, pushes, deployments, or cloud mutations have occurred.
17. A human can review the result and decide whether to approve the next proposed baseline.

## 11. Working method

Be decisive. Investigate the root cause of the weak baseline, correct the task model, and execute the supported workflow.

Do not spend time producing another series of plans for the same work. Do not turn this into an endless adversarial-review cycle. Raise only issues that materially affect correctness, governance, or the ability to establish a usable baseline.

If a supported operation is unavailable, document the precise blocker and deliver the best reviewable candidate possible.

**Final response:** report the actual artifacts created, the new baseline version if one was safely generated, the verified source revision, the key improvements, validation results, limitations, and the exact human action still required. Be explicit about what was not done.

The most important safeguards are that the agent must preserve `v1`, avoid owner-only actions, and not let D-4 block work that the roadmap explicitly allows to continue. This should give you a materially better result to inspect without turning the exercise into another Tracker redesign.