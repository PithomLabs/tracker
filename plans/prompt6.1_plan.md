# Prompt6.1 execution plan — miniapp-studio baseline rebuild (consolidated)

Consolidates `plans/prompt6_plan.md` with the mandatory actionability
gate from `plans/prompt6_plan_review.md` (conditional approval).
Only WP2/WP4/WP5, deliverable C, and acceptance change; all review
disposition constraints (§no owner ops incl. scratch, no live
writes, v1 byte-identical, no redesign/commits/pushes, D-4/W1
rules) stand unchanged. On owner approval, execution proceeds
with no further plan cycle.

## 0. Hard boundaries (unchanged from prompt6_plan §0)

- NEVER execute, on any root: `approve-baseline`,
  `reject-baseline`, `accept-item`, `resolve-proposal`,
  `adopt-draft`, `migrate-ledger --apply`. No actor spoofing,
  no direct privileged service calls, no pty/confirmation
  bypass.
- NEVER mutate live state: no live `assess`, no new live
  reports/claims, no manifest/baseline/ledger/context edits.
- NEVER modify the miniapp-studio checkout (read-only).
- References: root `AGENTS.md` + `BASELINE.md` (record
  hashes; the timestamped AGENTS copy is absent),
  `plans/assessments/miniapp-studio/asm-miniapp-studio-20261129-085804-922dd82c.json`,
  `plans/baselines/miniapp-studio/v1.json`. Read-only.

## WP0. Verify target and freeze the record (unchanged)

Local HEAD + cleanliness, remote HEAD attempt (record outcome
either way), comparison against prompt6's `19cdea3d` and the
assessment's recorded SHA. Read-only census (manifest,
baselines + approval, ledger head + verify, assessment,
reports, sources). Hash v1/assessment/ledger heads for WP8.
Exit: revision verdict + frozen record.

## WP1. Source authority (unchanged)

Authority table from the five named docs + discovered ADRs:
D-1/D-2/D-4/D-5 OPEN, D-3 CLOSED, Part II approved
amendments preserved, W1 PILOT standing unless a FORMAL
owner supersession is found in writing (else open
discrepancy, bounded scope, no platform DBOS inference).
AGENTS.md (Proposed) never treated as implementation proof.
Exit: sourced table; D-4 scoped to umbrella ratification.

## WP2. Interface investigation + IMPORTER ACTIONABILITY GATE

Confirm the v2-live verdict (sources must live in an
allowlisted repo; no manifest-update op; adopt refuses
overwrites) AND answer the four gate questions by code
citation (pre-verified for this plan; execution re-confirms
against the installed binary):

1. Kind vocabulary: `interpretMarkdown` hardcodes
   `Kind: "section"` for EVERY heading
   (`internal/roadmaps/roadmaps.go`, item construction) —
   the importer has NO kind vocabulary and NO syntax for
   actionable leaves. Structural vs actionable is therefore
   NOT representable in `kind` today.
2. Consequence: every corrected leaf will also import as
   `section`. Per the review, this is reported as a
   Tracker interface limitation, NOT papered over: the
   rebuilt baseline is NOT declared successful merely for
   being warning-free. Execution must identify the
   SMALLEST Tracker capability change that would fix it
   (candidates to evaluate, not pre-decide: leaf-with-
   criteria heuristic kind; explicit marker syntax;
   kind-override via the amendment flow) and leave
   implementation outside the assignment. No invented
   markers in the authored source; no hand-edited JSON.
3. `Requires <Alias>` bullets match `criteriaRe`, so each
   one is stored BOTH as a criteria line AND as a
   dependency edge (dual interpretation is current
   contract). The scratch report MUST count acceptance
   criteria and dependency-restatement lines separately —
   a leaf whose only "criteria" are `Requires` lines has
   NO acceptance criteria.
4. Aliases collide silently first-wins (`byAlias`, no
   collision warning; warnings exist only for
   self-mention, unresolvable-looking refs, cycles).
   The corrected source must keep every depended-upon
   alias unique, and scratch validation must enumerate
   duplicate/ambiguous aliases explicitly.
Exit: written verdicts (v2-live + actionability) with
file:line cites; smallest-fix recommendation recorded.

## WP3. Evidence inspection at the verified commit (unchanged)

Per work package at the WP0 commit: source/tests (names +
what they prove, incl. negatives)/migrations/handlers/CLI/
manifests/evidence docs. PII.1 as start only; code wins.
Classify implemented/partial/design-only/planned/
deferred-or-blocked/missing with exact paths. Findings are
at most reported+observed. Exit: evidence ledger.

## WP4. Author the corrected roadmap source (+ actionability)

Write ONE corrected markdown file in the review area in the
importer's exact dialect: headings → items; acceptance
bullets matching the criteria regex (observable outcomes,
prompt6 §5.5); edges ONLY via `Requires <Alias>` with
unique digit-bearing aliases; Phase 0–9 primary; tracks as
vocabulary; A vs B distinct (B proposed-only); R0–R8
attached without duplicating Phase items (B vs R never
confused); D-items scoped (D-4 gates only umbrella-
ratified scope); W1 bounded with the discrepancy visible.
GATE ADDITION: because `kind` cannot mark leaves, the
source must make leaf-vs-structure determinable WITHOUT
inventing syntax — every actionable leaf carries explicit
non-`Requires` acceptance criteria, and purely structural
headings carry none. The authoring pass reports, per
leaf: acceptance-criteria count EXCLUDING `Requires`
lines. Any leaf that cannot meet §5.5 stays structural
(no fake tasks).
Exit: source complete; leaf/structural split explicit.

## WP5. Scratch validation loop (+ kind-count report)

Mktemp root, scratch manifest pointing at a scratch dir
holding ONLY the corrected file (procedure scaffolding,
never a deliverable): `harvest` (text + JSON) → fix →
`import-roadmap` (agent-allowed; v1-on-scratch, proposed).
No approve/resolve/adopt/assess anywhere. Iterate WP4↔WP5
until green, then report ALL of: total items; counts by
`kind`; structural count; actionable-leaf count (leaves
with non-`Requires` acceptance criteria — the honest
proxy given the `kind` limitation); parents with
children; edge count + unresolved refs; duplicate/
ambiguous aliases; Phase 0–9 order; R0–R8 separation;
B-vs-R and A-vs-B distinctions; D-items scoped.
Exit: warning-clean material checks + full count table
with pasted outputs.

## WP6. Validation coverage map (unchanged)

Per real test command: behavior, packages, genuinely
covered work IDs, kind (unit/integration/static/live/
manual); short-mode Neon-skip check; no wildcard without
owner approval (none granted); prior vet/short passes
preserved without inflation. Advisory text, not an
amendment. Exit: evidenced per-command table.

## WP7. Review package (report gains §11)

A. `plans/reviews/miniapp-studio-baseline-rebuild.md` —
   prompt6's 10 sections PLUS §11 importer-actionability
   findings (kind verdict, smallest-fix recommendation,
   acceptance-vs-Requires accounting, alias audit).
B. Candidate: corrected source + scratch proof + BOTH
   verdicts (live-v2-blocked limiter + kind limiter),
   smallest-fix spec, human steps. No invented IDs/JSON.
C. Harvest proof record (WP5 outputs + full checklist).
D. Handoff: exact human commands/decisions,
   review-ready vs blocked-by-what.
Exit: four artifacts, cross-consistent.

## WP8. Acceptance self-audit and final response

Re-hash v1/assessment/heads (equal WP0); zero owner ops
(no new native owner events); checkout clean; zero
commits/pushes. Walk prompt6 §10's 17 criteria PLUS the
review's gate: every assessable package imports with the
appropriate SUPPORTED kind treatment (given §2's finding,
this means: honestly reported as `section` + the
leaf/structural accounting + the limitation on record —
never a false "actionable kind" claim). Final response
per prompt6 §11 + what was not done. Stop.
