# Plan: Final Task Management Requirements (prompt3)

| Field | Value |
|---|---|
| Status | PLAN — no implementation authorized; awaiting owner go |
| Source prompt | `plans/prompt3.md` (dependency governance, agent queue, project overview, committed concurrency test) |
| Baseline | Append-only governance per `plans/execution/append-only-governance-result.md` (WP0–WP8 complete, all suites green) |
| Output doc | This file (`plans/prompt3_plan.md`) |

## 0. Inspection findings (prompt3 §"inspect first", verified in-tree)

Already implemented — reuse, don't duplicate:

- **Dependencies, stored:** `RoadmapItem.DependsOn` (`internal/domain`),
  harvested from "depends on / blocked by / requires" bullets with alias
  resolution, self-links excluded, duplicates removed
  (`internal/roadmaps/roadmaps.go`). `DependencyChanged` event +
  `depends` amendment kind + owner-only `resolve-proposal` application
  (`internal/service/resolve.go`). Dependency closure in context
  fingerprints (`internal/service/fingerprint.go`); stale detection
  already covers downstream tasks via fingerprint mismatch plus the
  task+deps event scan (`internal/service/stale.go`).
- **Lifecycle reconciliation:** six statuses with P/R/V/A separation,
  claim-vs-observed split, unmapped review list (`internal/reconcile`).
- **Surfaces:** 37 CLI commands, 7 MCP tools, 14 HTTP routes, one service
  layer (`cmd/tracker`, `internal/{mcp,http}`). Forbidden-surface
  enumeration test guards the boundary.
- **Dashboard:** 7 read-only views over 7 GET endpoints; portfolio cards
  already show baseline version + status and per-status counts.
- **Concurrency:** mutex+flock append with a 50-goroutine test
  (`internal/ledger`); the 16-process check exists only as the uncommitted
  `/tmp/conc.py` recipe.

Genuinely missing (the whole work list):

1. Dependency graph validation: no self/dup/invalid/cycle rejection
   anywhere (resolve checks existence only); no transitive validation.
2. Readiness/eligibility derivation and any queue operation (zero
   `queue|readiness|eligible` hits in Go source).
3. Dashboard: ready/blocked lists, awaiting-verification/acceptance
   lists, recent owner decisions feed (no decisions endpoint exists).
4. A committed multi-process append test.
5. Note: all three live baselines are `proposed`, so an approval-gated
   queue starts empty until an owner approves — correct per spec, and the
   E2E plan approves baselines explicitly as owner acts.

## 1. Key decisions

**D1 — Approved = member of the latest approved baseline.** No per-task
approval primitive exists or will be added; "approved tasks" and
"unapproved scope" resolve against baseline versions. Empty approved set
→ empty actionable queue with an explicit explanation, never silent
emptiness and never fallback to proposed items.

**D2 — Queue eligibility (derived, deterministic).** For each item in the
latest approved baseline, in roadmap order: `accepted` (accepted_at set);
else `blocked` (open blocker, open scope proposal, or any prerequisite
not accepted — listing exact blocking IDs/reasons); else `verified`
(verified, awaiting acceptance) or `in-progress` (any session activity)
shown under "In progress" with the sub-state visible; else `ready`.
Unmapped observations and proposed-baseline items never appear as
actionable. Verified-but-unaccepted stays out of Ready (work may still
need acceptance) — completion, verification, and acceptance are never
collapsed. Pure function over ledger projection + latest assessment; no
stored flags, no priority system.

**D3 — Validation boundaries.** Amendment path (`resolve-proposal`)
hard-rejects self-dependencies, duplicates, cross-project/unknown
references, and cycles (full transitive DFS over the would-be graph).
Harvest path preserves verbatim and never fails an import; unresolvable
mentions and detected cycles surface as import warnings (new, printed +
returned, non-fatal). Rationale: sources are evidence, amendments are
governance acts.

**D4 — Downstream staleness already holds; prove it, don't rebuild it.**
Dep closures in fingerprints plus task+deps event scoping cover
amendment→downstream invalidation by construction. The dependency-
amendment-staleness test is new; the mechanism is asserted as-is unless
the test fails (then fix, don't fork).

**D5 — Overview = extend Portfolio, add one endpoint.** No new view, no
new nav, no dashboard writes. Per-project cards gain: approved revision,
state counts (existing), ready IDs, blocked IDs with reasons,
awaiting-verification / awaiting-acceptance IDs, latest assessment id,
material deviations count, recent owner decisions (5). One new read
endpoint `GET /v1/decisions?project=` projecting decision events
(approvals, acceptances, resolutions, rejections). GET-only bundle
re-audited after the change.

**D6 — Committed concurrency test via helper-process pattern.** A Go test
spawning N independent `os.Executable` children (env-gated helper mode)
appending to one ledger with distinct keys; asserts exact-once presence,
dense sequences, chain verify, expected head, byte-intact records.
`runtime.GOOS` skip with an explicit "flock unavailable, not run" message
on non-Linux — never a fake pass. No new test dependencies.

**D7 — Queue transport shape.** Service `Queue(project)` returns the
classified structure; CLI `tracker queue --project` (text + `--format
json`); MCP `tracker_get_queue`; HTTP `GET /v1/queue?project=`. Adapters
serialize only, per the parity rule.

## 2. Work plan (narrow; architecture untouched)

**P1 — Dependency validation.** New `internal/depgraph` (or roadmaps
addition if it fits without coupling): `Validate(items)` rejecting self,
duplicate, unknown/cross-project refs, and cycles via transitive DFS with
the offending path in the error. Wire into `resolve.go` depends/item
application (item edits can't break the graph either — validate the
would-be full graph, not just the delta). Harvest gains non-fatal
warnings for unresolvable mentions and cycles. Tests: direct + transitive
valid graphs; self/dup/unknown/cross-project/cycle rejection; owner-accept
vs agent-propose authority (existing resolve tests extended);
reject/defer leaves graph bytes identical.

**P2 — Readiness + queue service.** `service.Queue(project)`: latest
approved baseline (none → empty result with reason), items in roadmap
order, latest assessment verdicts, open blockers/proposals from reports,
acceptance map; classify per D2 with blocking reasons. Tests: all five
classifications incl. verified-awaiting-acceptance placement; unapproved
exclusion; exact blocking IDs; approved-amendment reflips eligibility;
determinism (same ledger → byte-identical JSON twice).

**P3 — Queue adapters.** CLI/MCP/HTTP per D7, serialization only. Tests:
parity test running one scripted cycle and asserting identical queue
payloads across all three transports.

**P4 — Staleness proof for dependencies.** Test: context → reports →
approved dependency/criteria amendment → old reports stale, downstream
reports stale, history intact (extends the WP3 regression test; asserts
D4 instead of rebuilding it).

**P5 — Overview + decisions feed.** Service decisions projection
(approvals, acceptances, resolutions with actor/reason/time, newest
first, cap 20) + `GET /v1/decisions?project=`; Portfolio cards extended
per D5; store fetches queue + decisions. Tests: decisions content test;
view-level assertions via the existing headless pattern only if cheap —
otherwise endpoint + no-mutation bundle audit (no POST/PUT/DELETE,
read-only DOM: no inputs writing state). Rebuild + serve smoke required.

**P6 — Committed concurrency test.** Helper-process test per D6 (N=8
processes × M appends, distinct keys): exact-once presence, dense
sequences 1..N*M, `Verify()` green, expected head, record byte-integrity
spot check. Non-Linux skip with explicit message. Also keep the /tmp
recipe reference in the result file for the manual 16-process run.

**P7 — E2E + docs + result.** Approve live baselines (owner acts on the
real tree, recorded as events); full agent cycle incl. a dependency
amendment through proposal→resolve; `assess`; queue output before/after;
dashboard smoke; `gofmt`, `go vet ./...`, `go test -count=1 ./...`,
`go test -race` on ledger/service, ledger-verify all projects, transport
parity, dogfood assessment. Docs: README/DEV command + semantics updates,
decisions log entry, `plans/execution/final-task-management-result.md`
per prompt3 §7 (all 8 sections, exact commands and results).

## 3. Validation plan (prompt3 §5 mapped)

Dependencies: P1 tests (direct/transitive valid; invalid/cross-project/
self/cycle rejection; authority; reject/defer no-op incl. byte-identical
graph files) + P2 (unaccepted-blocks / acceptance-unblocks) + P4
(amendment staleness incl. downstream, history intact). Queue: P2 tests
(classification, exclusion, blocking IDs, amendment reactivity,
determinism) + P3 parity test. Lifecycle/overview: P5 tests (states from
events/evidence; completion≠verification≠acceptance asserted on queue
buckets; read-only via bundle audit + no-mutation DOM check).
Concurrency: P6 committed test. Suite: P7 gate list exactly as specified
(gofmt, vet, full tests, race on ledger/service, ledger-verify, parity,
live dogfood). No check is claimed without execution.

## 4. Risks, non-goals, open questions

**Risks.** (1) Empty-queue surprise: with zero approved baselines the
queue is legitimately empty — mitigated by the explicit reason string
plus P7 approving the live baselines. (2) Harvest-warning noise on large
roadmaps — cap warnings, keep import green. (3) Scope creep into
scheduling/assignment — refused per prompt3 §6 (queue has no priority,
no owners, no dates).

**Non-goals.** Everything in prompt3 §6 stands: no database, no second
status store, no sprints/Kanban/estimates/assignment, no autonomous
decisions, no push/chat, no Miniapp/Studio concepts in core, no monitored-
repo writes, no commits. No WP0–WP8 redesign; no adversarial review in
this task (it follows separately).

**Open questions.** None — inspection answered every material unknown and
the prompt decides the rest. This plan needs only the owner's go.
