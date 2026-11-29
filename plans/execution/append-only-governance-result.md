# Result — Append-Only Governance Implementation (prompt2 + 2.1 review)

Date: 2026-11-29. Plan `plans/prompt2.1_plan.md` (consolidated), approved per
`plans/prompt2.1_plan_review.md` with four guardrails. All WP0–WP8 executed.

## What was implemented

- **Ledger core** (`internal/ledger`): per-project JSONL hash-chained logs
  with dual revisions (sequence + governance), UUIDv4 native IDs, 128-bit
  deterministic import IDs, pinned canonical form with golden tests,
  mutex+flock atomic append, strict readers, verify/head/summarize. ~40-type
  verbatim vocabulary with an exhaustive, test-enforced advance table.
- **Semantic contract** (`internal/semantics`): versioned term registries
  seeded verbatim from harvests (unreviewed, never invented), additive
  projection (imports can't clobber native amendments — found live),
  taxonomy versions on import and amendment.
- **Snapshots + staleness**: immutable UUID snapshots (both revisions,
  fingerprint, versions, repo states as info-only), required `--context`
  on all submissions across CLI/MCP/HTTP, bound prompts, relevance-scoped
  stale marking (fingerprint decides, event scan explains); stale reports
  stay visible but never advance status.
- **Event-ified mutations**: approve/reject baselines, accept work,
  adopt drafts (drafts kept, `store.Remove` deleted), sessions, reports
  (with idempotency keys), observations, test runs, assessments,
  deviations, prompts — all ledger events. ID collisions fixed
  (UUID/random suffixes, sequence-embedded report IDs, legacy IDs
  preserved).
- **Resolution engine**: `resolve-proposal` (owner-only,
  accept/reject/defer) with six structured amendment kinds; acceptance
  applies amend events and materializes new proposed baselines.
- **Inspection**: `ledger-verify`, `ledger-head`, `ledger-log`, `rebuild`
  (delete-safe projections), `migrate-ledger` (dry-run default).
- **Migration**: 206 live records imported as genesis events (plus 9 in a
  top-up for registration/taxonomy coverage), originals byte-identical,
  approvals only where evidenced, idempotent re-runs (0 new / 206 skipped).

## Exact commands and results

- `gofmt -l .` clean; `go vet ./...` clean; `go test -count=1 ./...`:
  all 15 packages pass (incl. new ledger/semantics suites, golden vectors,
  50-goroutine append test, stale regression test, migration tests).
- Live: `migrate-ledger --apply` → 206+9 events; all three chains
  `ledger-verify OK` (miniapp 119/r105, studio 59/r51, tracker 42+/r24+).
- Live cycle: register → context → prompt → propose (taxonomy-term) →
  resolve accept → taxonomy v2 projected with the definition; head
  revisions advanced exactly per the advance table.
- Transport parity E2E (`/tmp/parity.sh`): identical CLI/HTTP/MCP verdicts
  (`verified` on the worked task).
- Dogfood `assess --project tracker`: 19 items, verdicts stable,
  `source_changed=false` throughout; dashboard endpoints all 200.

## Acceptance coverage (prompt2 §13)

All 18 green: versioned contexts, real/coexisting taxonomies, append-only
submissions (grep + `store.Remove` deletion proof), history-preserving
corrections, idempotency incl. report keys, concurrent appends, tamper
naming, deterministic reconstruction, lossless rebuild, version
resolution, D9R staleness regression, claims-never-verify, owner-only
approval (incl. forbidden-surface enumeration test), traceable
assessments, transport parity, source-edits-don't-touch-governance.

## Deviations and limitations (honest)

1. Plan said 12-hex import IDs; implemented 32-hex per review Rec A
   (plan erratum, the stronger requirement).
2. Release binding stays a derived file pointer (no release events):
   build tooling, not governance — same documented category as sprite
   transcripts.
3. Multi-process concurrency is covered by a live check (`/tmp/conc.py`
   recipe: 16 concurrent CLI appends, 0 failures, chain verifies), not a
   committed test — goroutine-level coverage is in-suite and exercises
   the same flock path.
4. Dashboard reads through unchanged service APIs (smoke-tested); no UI
   changes were needed or made.
5. Go toolchain + Linux assumed (flock build-gated with a clear error).
