# Plan: Append-Only Governance for Tracker, Consolidated (prompt2 + 2.1 review)

| Field | Value |
|---|---|
| Status | PLAN — no implementation authorized; awaiting owner go |
| Sources | `plans/prompt2.md` (§IMPLEMENT THIS) as amended by `plans/prompt2.1.md` (review verdict: approve in principle after one correction) |
| Supersedes | `plans/prompt2_plan.md` (all of it stands except D8/D9, replaced below, plus three applied recommendations) |
| Baseline | Working POC per `plans/execution/final_result.md` + probe package |
| Migration | Genesis import per owner answer on prompt2_plan (deterministic, idempotent, originals byte-identical with digests, imports flagged, nothing fabricated) |
| Output doc | This file (`plans/prompt2.1_plan.md`) |

## 0. What changed versus prompt2_plan (the whole delta)

The review approves 12 decisions unchanged (JSONL hash-chained ledger,
mutex+flock, filesystem-only, files preserved with ledger authority,
deterministic projections + rebuild, genesis import, byte-identical
originals, `store.Remove` deletion, versioned semantic contracts, required
context references, proposal → decision → amendment, transport parity).

One functional blocker was found and is corrected here: prompt2_plan D8/D9
equated the ledger sequence with the governance revision, so ordinary agent
reports and Tracker observations would falsely stale their own context
(sequence 100 → 104 with zero requirements change). The correction,
specified below as D8R/D9R: maintain **two separate revisions** —
`ledger_sequence` (every event) and `governance_revision` (authoritative
requirements/semantics changes only) — with an explicit per-event-type
advance table, a context fingerprint over relevant inputs, and
relevance-scoped staleness. Three implementation recommendations are also
applied: UUID-sized event IDs (Rec A), pinned canonical serialization with
golden vectors (Rec B), and durable append handling (Rec C).

## 1. Starting point (verified; unchanged from prompt2_plan §1)

Already compliant: write-once sessions with idempotency keys, JSONL report
append, versioned baseline/policy files, content-addressed prompts,
agent-can't-self-verify reconcile rules + tests, uniform auth, CLI/MCP/HTTP
parity, read-only monitored repos, generic core. Seven violations to fix:
in-place baseline approval rewrite, fixed-filename acceptance overwrite,
draft deletion via `store.Remove`, timestamp-only assessment IDs,
length-derived report IDs without keys, zero locking across processes, and
`tracker-release.json` rewritten per release. Missing entirely: event
envelope/sequence/hash-chain, semantic registry, context snapshots, stale
detection, proposal resolution, amendment flow, ledger inspection commands.
Live migration scope: 3 manifests, baselines v1×3, sessions + reports,
assessments, prompts, records — originals stay byte-identical.

## 2. Key decisions (consolidated)

**D1 — Ledger shape (amended per Rec A).** One JSONL log per project at
`plans/ledger/<project>.jsonl`, envelope fields per prompt2 §4 plus
`origin: native|imported` (with `source_path` + `source_sha256` on imports).
Native `event_id` is a 128-bit UUIDv4 (`crypto/rand`, stdlib only, standard
`8-4-4-4-12` hex form); imported IDs use the first 128 bits of the content
digest (`evt-<32hex of kind+source_path+source_sha256>`). UUIDv7 was
considered and rejected: the sequence already orders events, so v7's
timestamp adds nothing. Same event types for imported and native events.

**D2 — Hash chain (amended per Rec B).** `event_hash =
sha256(canonical_bytes)`; canonical bytes are the envelope serialized with
**pinned field order** (declaration order, never reordered) and **no maps
in hashed content** (slices of key/value pairs instead — maps are banned
from the hashed surface even though Go sorts map keys, so future ports
can't diverge). Genesis `previous_event_hash` is `"genesis"`. Schema
evolution: new `schema_version` gets a new struct; the verifier dispatches
per version and retains every historical verifier; unknown versions fail
closed. `canonical_test.go` pins golden vectors (fixed fixtures → exact
hashes) that must never change.

**D3 — Concurrency + durability (amended per Rec C).** Per-project
in-process mutex plus `flock` (new direct dep `golang.org/x/sys`, cached,
Linux-gated) around read-tail → assign-sequence → append. Durable protocol:
lock file `plans/ledger/<project>.lock` created once and never deleted
(stable inode); single `Write` of one complete line + `\n` under the held
lock; `file.Sync` before unlock; fsync the directory at log creation only.
Readers decode strictly: any undecodable line or hash break fails
verification naming the exact sequence — never skip, truncate, or repair
silently. Lock failure aborts the append; no unsequenced writes exist.

**D4 — Event vocabulary, verbatim + 2.** Prompt2 §5's listed types exactly,
plus `PromptPersisted` and `ScopeChangeDeferred` ("at least" permits both).
Explicit Go structs, shared envelope validation.

**D5 — Files stay, ledger rules.** Baselines/prompts/assessments/policies
remain content files; one lifecycle event per transition referencing the
artifact digest. State = deterministic projection; `plans/projections/`
caches are delete-safe via `tracker rebuild`. `tracker-release.json` is an
explicit derived pointer backed by per-release events (random suffix fixes
the timestamp collision).

**D6 — Mutations become events; `store.Remove` deleted.** Approve, accept,
adopt, resolve, amend append only; approvals/acceptances are one event per
act (latest wins in projection); adopted drafts stay on disk, excluded by
their adoption event. Deleting the method makes append-only compiler-
enforced on the store path.

**D7 — Semantic contract.** Per-project versioned term registry
(`term → {definition, kind, source_refs[], status, since_version}`) plus
track/phase alias maps, seeded at harvest verbatim with unknowns flagged.
Versions bump only via the amendment flow; history in
`TaxonomyDefined/Amended` + `SemanticMappingAdded`; projected to
`plans/projections/<project>/taxonomy-vN.json`.

**D8R — Two revisions + fingerprinted snapshots (REVISED, the blocker fix).**
Every project carries `ledger_sequence` (+1 per appended event of any kind)
and `governance_revision` (+1 per governance-affecting event only), both
assigned under the WP1 append lock. `get-context` persists an immutable
snapshot: `snapshot_id` (`ctx-<ledger-seq>`), both revisions, taxonomy/
roadmap/policy versions, baseline version, latest assessment id, repo
states, and `fingerprint = sha256(canonical(task + criteria + dependency
closure with their criteria + taxonomy version + baseline version + policy
version))`. `get-prompt` binds the prompt bytes to the snapshot. Reports
must carry `--context` (CLI/MCP/HTTP uniformly; the one breaking change);
imported history reads as `context_unknown`.

**D9R — Relevance-scoped staleness (REVISED).** A report is stale ⟺ a
governance-affecting event with `ledger_sequence` greater than the
snapshot's applies to its task — i.e. scope is project-wide (taxonomy,
baseline, policy) or the task itself or its snapshot-recorded dependency
closure — OR the recomputed fingerprint mismatches (fingerprint decides,
the event scan names the cause in the gap text). Agent reports, progress,
test claims, observations, context issuance, prompt persistence, and
assessments can never stale anything, including themselves. Old reports
keep their bytes and revision forever; baseline-version changes additionally
require a fresh context for new submissions on affected tasks.

**Governance-advance table (normative, exhaustively tested).** ADVANCES:
`TaxonomyDefined`, `TaxonomyAmended`, `SemanticMappingAdded`,
`RoadmapImported`, `RoadmapAmended`, `TaskDefined`, `TaskAmended`,
`DependencyChanged`, `AcceptanceCriteriaAmended`, `BaselineApproved`,
`PolicyPublished`, `ScopeChangeApproved`. NEVER ADVANCES: everything else —
notably `BaselineProposed/Rejected`, proposals, all agent reports,
observations, test runs, assessments, deviations, rejections/supersessions
of reports, `WorkAccepted/Rejected`, `BaselineAccepted` (authorization is
not a requirements change), `ContextIssued`, `PromptPersisted`.
`AdvancesGovernance(type)` is an exhaustive switch plus a test that fails
on any vocabulary constant it doesn't classify, so new event types force
an explicit choice. Revision counts governance events, not logical changes;
it is only ever order-compared, never interpreted as a change count.

**D10 — One amendment mechanism (unchanged).** Structured `amendment`
payloads inside `propose-scope`; owner-only
`resolve-proposal --decision accept|reject|defer`; acceptance applies the
`Task/AcceptanceCriteria/Dependency/Taxonomy/RoadmapAmended` events plus a
new proposed baseline version. No separate edit APIs; prompt2 §3's
forbidden list holds by construction.

**D11 — Genesis migration (unchanged, per owner answer).**
`migrate-ledger --dry-run|--apply` in deterministic order with
deterministic IDs, verbatim timestamps/actors, approvals only where files
evidence them, `origin: imported` + source digest everywhere, idempotent
re-runs. Originals never moved, renamed, or rewritten.

**D12 — Policy v1.1.0 (unchanged).** Append-only invariant through the
policy's own amendment rule; existing prompts stay valid.

## 3. Approach (unchanged from prompt2_plan)

Extend, don't rewrite: service, protocol ops, reconcile rules, adapters,
dashboard, and Sprite lane keep working throughout, with the ledger
introduced underneath in dependency order (ledger → contract → snapshots →
event-ified mutations → resolution → migration → parity E2E). Every phase
lands with the full existing suite green plus new tests. CLI changes are
additive except the single breaking `--context` requirement, which ships
with an explicit migration note. One new dependency (`x/sys`); no database,
daemon, or schema registry beyond versioned Go structs.

## 4. Work plan (prompt2_plan WP0–WP8 with 2.1 deltas marked ★)

**WP0 — Baseline + policy (unchanged).** Re-verify HEADs and the §1 audit;
add `plans/ledger/`, `plans/projections/`; publish policy v1.1.0. Exit:
tree matches §1; policy versioned.

**WP1 — Ledger core (★ Rec A/B/C).** Envelope + validation; atomic append
(mutex + flock, sequence + governance-revision assignment, dup-ID and
idempotency-key rejection); UUIDv4 native IDs; pinned canonical form with
golden vectors; `VerifyChain`, `Head`, deterministic reducer; durable
protocol (stable lock inode, single-write + fsync, strict readers). Unit
tests: append/order, dup-ID and dup-key rejection, tamper detection (flip
a byte → verify fails at that sequence), 50-goroutine concurrent append
integrity, projection rebuild equality, ★ golden-vector stability,
★ exhaustive `AdvancesGovernance` classification test. Exit: package green
in isolation.

**WP2 — Semantic contract (unchanged).** Registry types + harvest seeding,
`TaxonomyDefined` on import, versioned projections, contract read API.
Integration tests on Studio UR, miniapp docs, synthetic OKRs — verbatim
preservation, zero core changes. Exit: three contracts projected with
source-ref traceability.

**WP3 — Snapshots + staleness (★ revised to D8R/D9R).** Snapshot issuance
with both revisions + fingerprint; prompt binding; required `--context` on
all transports; relevance-scoped stale marking; `context_unknown` imports.
Tests: snapshot immutability, missing-context rejection on all three
transports, ★ THE regression test from the review (context → reports →
observations → assess stays valid; approved criteria amendment stales the
old context; history byte-identical), fingerprint-mismatch staleness,
prompt determinism unchanged. Exit: protocol change complete with parity.

**WP4 — Event-ify mutations (unchanged).** Approve/accept/adopt/assess/
prompt/release flows emit events; ID-collision fixes; `store.Remove`
deleted. Tests: approve-twice, repeat-acceptance latest-wins, adopt keeps
bytes, existing suite green. Exit: zero rewrites remain (grep proof).

**WP5 — Resolution + amendment application (unchanged + advance-table
coverage).** `resolve-proposal` + application engine producing applied
events and new proposed versions. Tests as in prompt2_plan, plus: every
applied event advances `governance_revision` exactly once (asserted via
head revisions). Exit: proposal lifecycle demonstrable end to end.

**WP6 — Inspection commands (unchanged).** `ledger-verify`, `rebuild`,
`ledger-head`, `ledger-log` (log shows both revisions per event). Tests:
verify passes clean, names first broken sequence on tamper, rebuild
byte-equality. Exit: audit and repair without touching history.

**WP7 — Migration (unchanged).** `migrate-ledger --dry-run|--apply` per
D11; sprite transcripts skipped (documented). Tests: dry-run purity, exact
event multiset, idempotent re-apply with identical chain hash, source
digest match per event, approvals-only-where-evidenced, projection
spot-checks reproducing current baselines and latest verdicts. Exit: live
`plans/` migrated, originals byte-identical.

**WP8 — Parity E2E + docs + result (unchanged + stale case uses D9R).**
Report → assess → follow-up with versions and one stale case per transport
with identical outcomes; dogfood re-assessment; dashboard smoke;
`gofmt`/`vet`/full suite; README/DEV updates;
`plans/execution/append-only-governance-result.md` per prompt2 §15. Exit:
all acceptance tests green, result file complete.

## 5. Validation plan (prompt2 §13; ★ = changed by 2.1)

1. Versioned context retrieval (WP3; ★ now asserts both revisions +
   fingerprint on the snapshot).
2. Context carries real taxonomy (WP2, unchanged).
3. Taxonomies coexist (WP2, unchanged).
4. Submissions append exactly one event (WP1/WP4, unchanged).
5. No overwrite/delete via agent ops (WP5 enumeration + `store.Remove`
   deleted, unchanged).
6. Corrections preserve history (WP4/WP5, unchanged).
7. Idempotency incl. report keys (WP1/WP4, unchanged).
8. Concurrent appends (WP1 goroutine test + WP8 two-process check;
   ★ plus partial-write/corruption test: truncated tail fails verify
   visibly, nothing auto-repaired).
9. Tamper detection (WP1/WP6; ★ plus golden-vector stability test).
10. Deterministic reconstruction (WP1, unchanged).
11. Rebuild without loss (WP6, unchanged).
12. Correct version references (WP3; ★ snapshot, both revisions,
    taxonomy/roadmap/policy refs resolve; wrong ones rejected).
13. ★ Stale detection, revised (WP3, the review's regression test
    verbatim): issue context → submit plan/progress/tests → collect
    observations → assess → context still valid; then approve an
    acceptance-criteria amendment → old context flagged stale with the
    amending event cited; all historical bytes unchanged.
14. Claims never verify (kept + WP8 E2E, unchanged).
15. Owner-only approval (WP5, unchanged).
16. Immutable traceable assessments (WP4; ★ assessments additionally
    record both head revisions at creation).
17. Transport parity (WP3/WP8, unchanged).
18. Source edits don't touch governance (WP8, unchanged).

Integration coverage as in prompt2_plan: miniapp + Studio structures and
synthetic OKRs.

## 6. Risks, non-goals, open questions

**Risks.** (1) `flock` Linux-only (build tags + clear error elsewhere).
(2) ~40-type vocabulary; shared validation; no additions mid-stream.
(3) Migration edge cases: import flagged (`orphan`, `context_unknown`),
never repaired or invented. (4) ★ NEW — fingerprint coverage
completeness: if an amend path changes requirements without altering the
fingerprinted inputs, staleness misses. Mitigation: table-driven test
asserting EVERY governance-advancing type alters the fingerprint when
applied to a fixture (fails closed on new amend paths), plus the event
scan as an independent second signal. (5) Item-editing UI creep — refused.

**Non-goals (unchanged).** No database, daemon/scheduler, GitHub API, push,
conversational agent, cross-project events, at-rest access control beyond
filesystem permissions, or dashboard rewrite.

**Open questions.** None — the review fully specifies the correction and
the migration question was already answered. This consolidated plan needs
only the owner's go; per the review, no further architectural cycle is
necessary.
