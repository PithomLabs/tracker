# Miniapp Studio baseline rebuild — review report

Candidate reconstruction for owner review. PROPOSED ONLY. No owner
acts performed, no live state touched, no code written to either
repository (this report and its sibling source file are the only
new files).

## 1. Executive summary and verdict on v1

The v1 baseline (48 items, all `kind: section`, one item with
criteria) is a document-heading import, not an engineering work
breakdown: it mixes the umbrella roadmap, the reconciliation
appendix, and the W1 DBOS decision into one flat hierarchy with
no assessable leaves. Verdict: REPLACE for governance purposes
(preserved byte-identical as history). The candidate in
`plans/reviews/miniapp-studio-roadmap-v2.md` restructures the
same source material into 54 actionable leaves with explicit
acceptance criteria plus 17 structural nodes, 25 verified
dependency edges, scoped (non-blanket) governance items, and
the bounded W1 scope. Two Tracker interface limitations bound
what import can express (kind vocabulary; live source
registration) — both reported honestly in §11 and §10 below.

## 2. Verified repository revision

- Local HEAD `19cdea3d21c16a5a763b06f7273e1cf85d5627cf`,
  tree clean; remote `origin/main` identical (live
  `ls-remote` at execution time). Matches the assessment's
  recorded revision: not a stale-checkout problem.
- Reference hashes (read-only): root `AGENTS.md`
  `99d4dc5c…`, `BASELINE.md` `56f84b0a…` (the timestamped
  AGENTS copy named in prompt6 is absent from the tree;
  these are the closest in-tree equivalents).
- Live-state note: between assignment and execution the
  owner reset miniapp-studio via the new `reset` command;
  live v1/assessment/ledger now exist ONLY in
  `plans/records/tracker-backup-miniapp-studio-20261129-093626.tar.gz`
  (sha256 `6766fc8d…`, manifest seq 91/gov 52 — the exact
  Phase-C end state). References below were read from a
  scratch extraction (`v1.json` sha `229ec4e6…`,
  assessment `ce0a714d…`). Live miniapp (124) and tracker
  (52) chains verify OK and were untouched.

## 3. Source-authority table

| Claim source | Standing | Treatment |
|---|---|---|
| Ultimate Roadmap header + Part I (§1–§14) | PROPOSAL for ratification | Structure/vocabulary kept; nothing treated as approved |
| Part II owner-approved amendments | APPROVED 2026-11-27 | B0–B5, dual A/B, F0, R0–R8, six-state vocabulary preserved |
| D-3 (B0–B5 numbering) | CLOSED | Recorded; never reopened |
| D-1, D-2, D-4, D-5 | OPEN decisions | Scoped governance items; D-4 gates nothing by default |
| W1 PILOT (owner-gate-results, 2026-11-28) | RECORDED owner decision | Governing scope: bounded pilot only |
| prompt40 ADOPT recommendation + evidence | Review + evidence, NOT a decision | Discrepancy kept visible (see §4) |
| Repo AGENTS.md AMDP-001 v0.1 | Proposed protocol | Intent reference; every stage verified against code |
| Code/tests at 19cdea3d | Authority for implemented | Only evidence accepted for status |

## 4. Open governance decisions and conflicts

- **D-4 done right:** v1's root item is `blocked` on the open
  umbrella approval — a blanket mis-scoping. The candidate
  represents D-4 as item G0-D4 with ZERO dependents: existing
  streams and B-milestones continue by the roadmap's own
  terms. Verified in the import (dependents list empty).
- **W1 PILOT vs ADOPT:** owner-gate-results records PILOT
  with an explicit exit rule (passing never auto-promotes;
  a separate owner decision must record ADOPT/REJECT/
  DEFER). No such decision exists anywhere in the repo
  (gate file unamended since, no `docs/adr/` tree at all),
  while prompt40 and the evidence file's own verdict line
  speak of adoption. Candidate item G0-W1 keeps the
  discrepancy open with PILOT governing; nothing infers
  platform DBOS or general Class-D adoption.
- **D-1/D-2/D-5:** open items with real consumers only
  where the source requires (F0-1 and R1 genuinely need
  the D-1 topology ADR; nothing invented elsewhere).

## 5. Corrected hierarchy

Phases stay the primary sequence (P0–P9 sections); F0
carries domain-core work; U1/U2 carry the two UI
experiences separately; R0–R8 attach as productization
gates with PII.5 dependencies (never renumbering);
G0 holds the six scoped governance items; X1 holds the
threat-model completion. Tracks RT/T/S/E/H/O survive as
vocabulary references in item scope text (no Tracker
schema exists for labels, and none was invented).
Structural parents (17) carry no acceptance criteria by
rule, so they can never pose as tasks.

## 6. Work-item inventory (54 leaves)

All leaves carry 2–4 explicit acceptance criteria
(observable outcomes: interfaces, ADRs, named tests,
negative probes, digests, recorded approvals) plus a
`Source:` section/code reference, a work-kind note
(implementation / design-ADR / governance / validation),
and an explicit `- Role: task` marker (structural headings
stay unmarked sections; the closed G0-D3 record lives as
G0 section prose, never imported). Full text:
`plans/reviews/miniapp-studio-roadmap-v2.md`.
Counts: G0 ×5, P0 ×5, P1 ×3, P2 ×4, P3 ×6, P4 ×3, P5 ×1,
P6 ×1, P7 ×3, P8 ×1, P9 ×1, F0 ×4, U1 ×6, U2 ×1, R0–R8
×9, X1 ×1. Dependency edges: 25, all resolving to the
intended targets (verified, §9).

## 7. Implementation and evidence summary (at 19cdea3d)

- **Implemented (code + tests):** Class A runtime path
  (`runner/`, `spec/`, P0 spike); Neon-first data layer
  (`dbenv/`, `store/` + 70 migrations, `migratedb/`,
  `testdb/`); tenant isolation mechanics (RLS, tenant
  suites); B0/B1 console areas; automation definition
  store (`automation/`); w1pilot bounded pilot + drill
  tests; credential broker (`broker/`); artifact pipeline
  (`artifact/`); agent gateway/session machinery
  (`gateway/`); R0 types (`r0/`).
- **Partial:** B2 console/connectors (controls live, live
  proofs pending); B3 scenes (dry-run fixtures functional,
  controller T3-gated); B5 area (candidate view reads real
  state; promotion/rollback planned); B4 (real audit
  trail; incident management planned); tenant envelopes
  without provisioning/offboarding/quotas.
- **Design/doc only:** lifecycle threat model; PII.6
  concise model; AMDP-001 protocol (Proposed).
- **Missing:** River substrate (not a dependency),
  capability proxy, effect ledger, reconciler sweeper,
  kill switch, tenant provisioning/lifecycle, catalog
  scene, Runs scene, approval inbox, CI controller,
  preview/staging/prod environments, metering/billing
  (deferred by design), ADR directory.
- Code-vs-matrix deltas vs PII.1 (Nov 27): B3/B4/B5 now
  have honest placeholder handlers (labeled
  Planned/Partial per the honesty rule) rather than no
  routes; substance unchanged — still not functional.

## 8. Validation commands and real coverage

Project manifest commands (from the preserved manifest):
`go vet ./...` and `go test -short -count=1 ./...`.
Verified facts: the studio repo contains ZERO
`testing.Short()` gates — `-short` skips nothing by
itself; Neon DB suites skip only when `TEST_DATABASE_URL`
is unset (`testdb/` env gating); Tracker's exec
allowlist drops all `TEST_*/NEON_*` variables, so in
Tracker runs the DB suites skip deterministically.
Honest coverage: vet = static hygiene for all packages
(never behavioral proof); `go test -short` = unit +
contract + non-DB tests only. It does NOT cover DB
acceptance (w1pilot DB suites, tenant live proofs,
migrations), E2E runbooks (`e2e/`, incl. Python), live
infra, or manual gates. Prior passes preserved as
stated, with this scope. No wildcard coverage exists or
is proposed here (that needs owner approval).

## 9. v1 vs candidate comparison + dependency proof

| | v1 (48) | Candidate (71) |
|---|---|---|
| Kinds | all `section` | `kind` still `section` everywhere (preserved); roles 54 task / 17 section |
| Leaves with real criteria | 0 of ~40 | 54 of 54 |
| Dependency edges | 0 | 25, all resolving, zero warnings |
| Alias collisions | n/a | none (3 found and fixed in authoring) |
| Cycles | none | none (explicit DFS check) |
| D-4 dependents | whole tree (root blocked) | none |
| W1 scope | merged appendix | bounded pilot + open discrepancy item |

Scratch proof: mktemp root + manifest pointing at a
scratch dir holding only the candidate file →
`harvest` (71 items, source sha
`ca8cef7363…`) → `import-roadmap` (71 items,
zero warnings) → scripted assertions (counts,
criteria accounting excluding `Requires` lines,
edge targets incl. R1→{R0,G0-D1},
G0-D4/D-2/D-5/W1 zero dependents, B-vs-R and
A-vs-B separation, Phase order). R-series gates
resolve exactly per PII.5; the one authoring
misroute found (`R0` initially resolving to the
F0-3 title) was fixed and re-verified.

## 10. Outstanding human approval steps

1. Review this package; decide whether the candidate
   becomes proposed v2 (requires the missing
   manifest-source update operation — see limitation 2).
2. Decide W1: record ADOPT, REJECT, or DEFER superseding
   PILOT (or leave PILOT governing).
3. Decide D-1, D-2, D-4, D-5 (or leave open; nothing
   here forces them).
4. If v2 is ever approved: re-assess from scratch (old
   v1 reports must NOT be reused as evidence for
   restructured items without revalidation).

## 11. Interface limitations (honest, blocking nothing here)

1. **No actionable item kinds — REMEDIED by the prompt7
   implementation (not in this review pass).** At review
   time the importer hardcoded `Kind: "section"`; the
   follow-up added an explicit `role` field (`task` /
   `section`, `- Role:` bullet syntax, absent = actionable
   for full backward compatibility) with assessment/queue
   filtering, structural-target edge rejection, and
   regression tests. `kind` itself is untouched everywhere.
2. **No live source registration — REMEDIED by the
   prompt7 implementation (not in this review pass).**
   At review time no CLI updated an existing manifest's
   sources and `adopt-draft` refused overwrites; the
   follow-up added owner-gated `update-sources`
   (checkpoint + typed project name, harvest-validated,
   event-first audit with deterministic recovery,
   idempotent retry). The candidate can now proceed
   through the governed path once the owner reviews
   and authorizes each step.
3. Companion facts for reviewers: `Requires` lines dual-
   land as criteria + edges (counted separately here);
   aliases collide silently first-wins (audited clean);
   `Requires` is the ONLY bullet verb that survives both
   filters (`Depends on`/`Blocked by`/`Needs` are
   dropped).
