# Prompt6 execution plan — miniapp-studio baseline rebuild

Assignment: reconstruct miniapp-studio's Tracker baseline as a
governed, dependency-aware engineering roadmap plus evidence review.
This plan sequences the work; it does not do it. No owner operations
anywhere (live or scratch), no live ledger appends, no monitored-repo
writes, no commits.

## 0. Hard boundaries (from prompt6 §3/§7/§10, restated as bans)

- NEVER execute, on any root: `approve-baseline`,
  `reject-baseline`, `accept-item`, `resolve-proposal`,
  `adopt-draft`, `migrate-ledger --apply`. No actor spoofing,
  no direct privileged service calls, no pty/confirmation
  bypass (the pty helper exists for committed tests only and
  stays unused here).
- NEVER mutate live state: no live `assess` (it appends),
  no new live reports/claims against v1 or the candidate, no
  manifest/baseline/ledger/context edits, no `probe` writes
  beyond its read-only survey output. The existing v1,
  assessment, and ledger stay byte-identical (verified by
  hash at WP0 and WP8).
- NEVER modify the miniapp-studio checkout (read-only
  inspection: `git`, `grep`, file reads).
- Reference resolution (verified this turn): the timestamped
  `AGENTS(20261129-092317).md` copy is absent from the tree —
  use root `AGENTS.md` + `BASELINE.md` and record hashes;
  `asm-miniapp-studio-20261129-085804-922dd82c.json` resolves
  to `plans/assessments/miniapp-studio/`; `v1.json` to
  `plans/baselines/miniapp-studio/`. Read-only; never modify.

## WP0. Verify target and freeze the record

Record: local HEAD (`git rev-parse HEAD`, `git status
--short` — must be clean or differences recorded), remote
HEAD attempt (`git ls-remote origin main`, network may fail
in sandbox — record attempt + outcome either way), comparison
against prompt6's `19cdea3d` and the assessment's recorded
SHA. Census live state read-only: manifest, baselines +
approval status, ledger head + `ledger-verify`, existing
assessment/reports, roadmap-source config. Hash v1.json and
the assessment file for the WP8 intactness proof.
Exit: revision verdict (match/diverged/unverifiable-remote)
plus the frozen baseline record.

## WP1. Source authority (read-only)

Read: `AGENTS.md` (repo protocol, Proposed — not proof),
`plans/miniapp-studio-ultimate-roadmap.md` (PROPOSAL status;
separate umbrella scope from owner-approved amendments),
`plans/owner-gate-results.md` (W1 PILOT 2026-11-28),
`plans/prompt40_review.md` (ADOPT recommendation — a review,
not a decision), `docs/rpa-s2-dbospilot-evidence.md`
(bounded pilot authorization + evidence). Build the
authority table: D-1/D-2/D-4/D-5 OPEN, D-3 CLOSED (B0–B5),
Part II approved amendments (B0–B5, UI roadmaps A/B, F0
core, R0–R8, environment/track reconciliation, six-state
capability vocabulary). Rule the W1 question: PILOT stands
unless a FORMAL owner decision superseding it is found in
writing; otherwise record the PILOT-vs-ADOPT discrepancy as
an unresolved governance item and keep W1 scope bounded
(no platform-wide DBOS inference, no Class-D generalization).
Exit: authority table with per-claim source paths; open
decisions enumerated with actual scope (D-4 = umbrella
ratification only, never a blanket blocker).

## WP2. Interface investigation (the v2-live verdict)

Confirm by code citation (already pre-verified for this
plan; re-confirm against the binary): (1) roadmap sources
must live inside an allowlisted repo (`repo:path`, escape
refused — `internal/roadmaps/roadmaps.go` source
resolution), so a Tracker-review-area file cannot be a live
source; (2) no CLI updates an existing project's manifest
sources; (3) `adopt-draft` refuses to overwrite live
manifests. Expected verdict: live v2 import is BLOCKED by
interface limitation (not by governance), so deliverable B
ships as: corrected source in the review area + scratch
proof (WP5) + the specified missing operation (an
owner-gated manifest-source update) as the human step.
Also confirm: `harvest`/`import-roadmap` take only
`--project` (sources come from the manifest).
Exit: written verdict with file:line cites; no live calls
beyond the read-only census already done in WP0.

## WP3. Evidence inspection at the verified commit

Per meaningful work package (Phase 0–9 deliverables, F0
core, tenancy/delegation, automation entity, Class A–D
contracts, UI architectures, R0–R8 commitments, W1 pilot):
inspect source, tests (names + what they prove, incl.
negative tests), migrations, handlers, CLI commands,
manifests, deployment logic, and evidence docs. Use PII.1
(Nov 27) as a starting point only; current code wins every
conflict. Classify each: implemented / partial /
design-only / planned / deferred-or-blocked / missing.
Cite exact paths and test names. Never mark complete on
design presence, prior agent claims, "accepted" prose,
unrelated passing tests, or fixtures/mocks. Keep
reported/observed/verified/accepted strictly distinct
(all findings here are at most reported+observed — no
independent Tracker validation runs in this assignment).
Exit: evidence ledger (work package → verdict → paths).

## WP4. Author the corrected roadmap source

Write ONE corrected markdown file (review area, e.g.
`plans/reviews/miniapp-studio-roadmap-v2.md`) in the
importer's exact dialect — verified, not assumed:
- Headings → items (hierarchy by level); every actionable
  leaf gets outcome title, scope prose, explicit acceptance
  criteria as bullets matching `criteria|acceptance|accept|
  requires|must|exit|definition of done` (observable
  outcomes per prompt6 §5.5, never vague verbs).
- Dependency edges ONLY via `Requires <Alias>` bullets
  (bare `Depends on`/`Blocked by`/`Needs` bullets are
  dropped by the importer — confirmed behavior); aliases
  must be digit-bearing title tokens 2–24 chars
  (`Phase3`, `B0`, `R7`); first-use wins on duplicates.
- Structure: Phase 0–9 primary (§9.2), six tracks as
  vocabulary references (no new Tracker fields), Roadmap A
  vs B distinct (B stays proposed-only), R0–R8 attached
  without duplicating Phase items (B-series vs R-series
  never confused; R7 metering yes, billing deferred; R8
  enterprise, not imminent), D-1/D-2/D-4/D-5 as scoped
  governance items depended upon ONLY where the source
  requires (D-4 gates umbrella-ratified scope, never
  independently authorized streams), W1 pilot bounded with
  the PILOT/ADOPT discrepancy visible as an open decision.
- Group only where independent verification would be
  meaningless; never one-task-per-paragraph.
Exit: source file complete; every leaf meets §5.5.

## WP5. Scratch validation loop (no live writes)

On a mktemp root (hand-written scratch manifest pointing
at a scratch repo dir containing ONLY the corrected file —
procedure scaffolding, never a deliverable): `harvest`
(text + JSON) → fix warnings → `import-roadmap` (agent
command, allowed; creates v1-ON-SCRATCH, proposed) →
verify item/criteria/edge counts, alias resolution, and
the full deliverable-C checklist (no unknown refs, dupes,
self-deps, cycles, prose-accidents; Phase 0–9 order;
R0–R8 separate; B vs R distinct; A vs B distinct; D-items
scoped). NEVER approve/resolve/adopt/assess on scratch
(prompt6 §7 has no throwaway exception). Iterate WP4↔WP5
until the harvest is warning-clean on every material
check; record final outputs verbatim.
Exit: green checklist with pasted command outputs.

## WP6. Validation coverage map (read-only)

Inspect the project's real test commands (read the
manifest + the commands' actual behavior; check whether
short-mode skips Neon/integration tests by reading test
code and build tags). Per command: what it executes,
which packages/behaviors, which work IDs it genuinely
covers, and its kind (unit/integration/static/live/
manual). No wildcard coverage without owner approval
(none granted here). Preserve the prior `go vet` /
`go test -short` passes accurately without inflating
their meaning. This map is advisory text for the human,
not a coverage amendment (that would need owner acts).
Exit: per-command coverage table with evidence cites.

## WP7. Write the review package (no commits/pushes)

A. `plans/reviews/miniapp-studio-baseline-rebuild.md` —
   all 10 prompt6 §9 sections (verdict on v1, verified
   SHA, authority table, open decisions + conflicts,
   hierarchy explanation, item inventory with criteria +
   deps, implementation/evidence summary, validation map,
   v1-vs-candidate comparison, exact human steps).
B. Candidate: corrected source (§WP4) + scratch proof
   (§WP5) + the WP2 verdict: live import blocked pending
   (i) a supported manifest-source update operation and
   (ii) owner review/approval of v2. No invented IDs, no
   hand-edited baseline JSON, no ledger writes.
C. Harvest proof record (commands + outputs + checklist).
D. Handoff: exact next human command(s)/decision(s),
   readiness statement (review-ready vs blocked-by-what).
Exit: all four artifacts present and cross-consistent.

## WP8. Acceptance self-audit and final response

Re-hash v1/assessment/ledger heads (must equal WP0);
confirm zero owner ops (no new native owner events),
zero monitored-repo modifications (`git status` clean),
zero commits/pushes/deployments. Walk prompt6 §10's 17
criteria one by one, marking each met/unmet-with-reason.
Final response per §11: artifacts, version status,
verified revision, improvements, validation results,
limitations, exact human action required, what was not
done. Stop there — no redesign proposals beyond the
missing-operation specification already required by B.
