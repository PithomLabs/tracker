# Prompt5 remediation plan (adversarial findings F-01–F-17)

Primary specification: `plans/prompt4_review.md` (verdict BLOCK).
Mission brief: `plans/prompt5.md`. Context: `plans/plan4_review.md`
(POC-scope honesty — this plan preserves it: no sandbox, no
deployment platform, no overclaim; remediation repairs governance
truth, it does not gild the POC).

## 0. Precedence, safety, phases

P0 order: prompt5 §2 safety restrictions override everything, then the
review's per-finding remediations, then this plan's sequencing. No WP
below performs, or requires performing, any owner operation on the
live development root or monitored repositories. All
approval-dependent verification uses throwaway roots plus the
test-only grant mechanism (D6).

Phase map (prompt5 §10): WP0 → WP1–WP4 (P0 gate: BLOCK lifts only
when all four demonstrate green) → WP5 (historical review doc, needs
WP1's mechanism defined) → WP6 (P1) → WP7 (P2) → WP8 (P3) → WP9
(committed browser E2E) → WP10 (final verification + result file).
Within a phase, WPs run in listed order; no WP starts until the prior
WP's exit criteria are met and the tree is green (`gofmt`, `go vet
./...`, `go test -count=1 ./...`).

Safety freeze (process, zero code): from WP0 on, the agent runs no
`approve-baseline`, `reject-baseline`, `accept-item`,
`resolve-proposal`, `adopt-draft`, or `migrate-ledger --apply`
against the live root, and no assessment (assessment appends events).
Compliance is verified, not trusted: WP0 records live ledger heads
read-only; WP10 re-checks heads and greps for new native
owner-actor events — any delta fails the milestone.

## D. Binding design decisions

**D1 — Owner authorization: interactive ceremony + MAC grants.**
Same-OS-identity file secrets cannot be the boundary (prompt5 §3
says so explicitly), so the boundary is an interactive TTY ceremony:
owner commands fail closed unless stdin is a terminal and the owner
confirms the exact operation fingerprint shown. Long-term owner
secret lives OUTSIDE the repo and agent env (`$HOME/.tracker/
owner.key`, 0600, created by interactive `tracker owner-init`, never
echoed/logged/passed via argv). Service methods take an
`ownerauth.Grant{op, params-hash, mac}` verified with the secret;
every privileged method enforces it (never a caller string).
Operation-scoped: the MAC covers op + project + target IDs, so a
grant cannot be reused across actions. MCP/HTTP gain no owner
routes. Honest residual: the ceremony trusts the terminal; agents
with a live owner TTY are out of scope — documented, not claimed away.

**D2 — Independent verification coverage contract (additive).**
`reconcile.Inputs` gains `Independent []IndependentResult` with
project, task-or-scope attribution, command, exit code, executor
identity, timestamp, and exact repo/worktree snapshot pin (HEAD
shas; `ExecRecord` extended, `RunTestCommands` records them).
Project manifest gains optional `coverage: {command-name: [taskIDs |
"*"]}` mapping independent runs to tasks they validate ("*" is an
explicit owner-approved project-wide opt-in, never the default).
`verified` requires: required files/observed evidence present, ≥1
passing independent run covering the task, zero failing runs
covering it, evidence matching the assessed work, scope/context
constraints satisfied. Otherwise `implemented-unverified` with the
exact gap (which validation is missing/failing/stale). Agent
`ReportTests` stay supporting evidence only. `TestStatuses` /
`TestAssessFlow` are rewritten to the new contract per prompt5 §3.

**D3 — Ledger head anchor.** Per-project
`plans/ledger/<p>.head.json` `{seq, event_hash, gov_rev}`, written
under the same exclusive flock as append, with file + directory
fsync. `Verify` fails closed on: ledger shorter than anchor,
head-hash mismatch, missing/corrupt anchor. Deterministic crash
rule: a hash-valid ledger LONGER than its anchor advances the
anchor (crash between append and anchor write); nothing else moves
it backward or recreates it. Bootstrap (no anchor + empty ledger)
is the only silent-create case. Threat model documented honestly:
two-file consistency bar against same-user accidents/bugs, NOT
cryptographic immutability; consistent dual rewrite wins.

**D4 — Approved baseline is the operational baseline.** Assess,
context, fingerprint, stale detection, task detail, queue, and
status-effective-version all resolve `LatestBaseline(project,
true)`. `Status` additionally exposes `approved_baseline`,
`newest_baseline`, `newest_status` as labeled fields. Proposed
baselines never stale approved contexts; amendment acceptance still
stales through its advancing events (already correct, kept).
Approving v2 flips every consumer together. Dashboard gov line
shows approved prominently + newest-proposed distinctly; the
"queue runs on approved vX" hedge is replaced by the explicit dual
display.

**D5 — Browser E2E: committed Python Playwright suite, no new Go
deps.** `browser/e2e/` with pinned `requirements.txt`, lab builder
(port of `dashboard-e2e.sh` stages against throwaway roots, using
D6 test grants for approvals), assertions per §8 (service-vs-DOM
agreement, state distinctness, read-only DOM, loading/empty/error/
success, 1440px + 390px, console/page errors, screenshots to
`browser/e2e/artifacts/`), self-cleaning, never touching the live
root or real owner ops. System Chrome (already present) via
channel; skip with a clear message when deps are absent.

**D6 — Test-only owner grants are build-tag-gated, never in shipped
binaries.** `internal/ownerauth` grant minting for tests lives
behind `//go:build tracker_test`; a hidden `owner-test-grant` CLI
exists only in tag-built binaries for lab/harness use. Negative
CLI tests run against the normally built binary; positive approval
flows run tag-built binaries on throwaway roots only. No env-var
backdoor.

## WP0 — Phase 0 safety and baseline

Record read-only: `ledger-head` + `ledger-verify` for all live
projects; `git status`; list of native `actor:owner` events (expect
exactly miniapp seq 120, tracker seq 38–39). Establish the
throwaway-root test convention used by every later WP (mktemp root,
`init`, test credential; assert helpers fail any test touching the
dev root path). Confirm no committed script mutates the dev root
(`dashboard-e2e.sh` already throwaway-safe except its `./tracker`
rebuild line — note for WP9).
Exit: heads recorded in the result-file appendix; suite green.

## WP1 — P0.1 F-01 real owner authorization

New `internal/ownerauth` (secret load outside root, TTY ceremony,
grant mint/verify, tag-gated test mint). Service: `ApproveBaseline`/`RejectBaseline` (`baseline.go:202–227`),
`AcceptItem` (`assess.go:234`), `AdoptDraft` (`probe.go:36`), `ResolveProposal`
(`resolve.go:79`, replacing the `actor` string check), and
`MigrateLedger` apply path (`migrate.go:36`) take a verified grant and
reject otherwise. CLI: owner commands obtain grants only via the
ceremony; `owner-init` creates the secret interactively. MCP/HTTP:
no owner routes (extend `forbidden_test.go` from name-grep to
attempted-call assertions). Red-first: agent-credential
approve/accept/resolve/adopt/migrate-apply on a throwaway root must
fail; direct service calls without a grant must fail; caller
`actor="owner"` strings confer nothing; argv/log/report/context
fixtures contain no owner secret.
Exit: all ten prompt5 §3 regression tests green; successor decision
appended to `plans/decisions.md`.

## WP2 — P0.2 F-02 independent verification

`domain.ExecRecord` + `RunTestCommands` (`evidence.go:61–116`):
record HEAD snapshot pins per repo, executor identity, timestamp;
`reconcile.Inputs` gains `Independent`; `verdict`
(`reconcile.go:100–157`) applies the D2 rule with exact-gap text.
Project manifest `coverage` map (additive, optional; absent = no
task covered). Queue prerequisite logic unchanged in shape but now
rests on sound `verified` (extend queue tests: claims-only never
unblocks). Rewrite `TestStatuses` item D and `TestAssessFlow` to
the new contract (prompt5 orders this; record the rewrite as a
contract change, not a silent edit). Red-first on an unpatched
checkout: claims-only → verified (demonstrates the bug), then
green: all eight prompt5 §3 cases.
Exit: `verified` unattainable without a passing covering
independent run; gaps name the missing/failing validation.

## WP3 — P0.3 F-03 ledger head anchor

`internal/ledger`: anchor read/write under the append flock
(`ledger.go:107–113`), fsync discipline, `Verify` anchor checks
(`ledger.go:220–255`), deterministic crash rule (D3), anchor-aware
`Head`. CLI `ledger-verify` surfaces anchor failures naming seq
ranges. Red-first on throwaway copies: truncation verifies OK
today (demonstrates the hole), then fails post-fix; recomputed-hash
rewrite fails; missing/corrupt anchor fails closed; crash-between
fixture advances deterministically; anchor never moves backward.
Exit: six prompt5 §3 tests green; threat model documented in code
+ decisions; existing tamper/flock/multi-process tests still green.

## WP4 — P0.4 approved-baseline consistency

Switch `assess.go:73,235`, `context.go:40`, `stale.go:59`,
`views.go:46,96`, `evidence.go:25`, `session.go:43`,
`resolve.go:231` (audit each: operational consumers → approved;
amendment materialization keeps newest-proposed semantics where
it genuinely versions proposals). `Status` gains the three
labeled fields; dashboard gov line + attention updated (D4).
Red-first fixture: v1 approved + v2 proposed with criteria
amendment — today status/assess/context/task resolve v2 while
queue resolves v1. Post-fix matrix test asserts all consumers on
v1, v2 visible-as-proposed, v1 contexts un-staled; then approve
v2 with a D6 test grant and assert joint transition + staling.
Exit: prompt5 §3 matrix green; lab snapshot-G equivalent
re-verified consistent.

## WP5 — Historical owner-action review (prompt5 §4/§12A)

After WP1 defines the mechanism: write `plans/reviews/`
human-readable review of miniapp seq 120 and tracker seq 38–39
(effects, projections, provenance gap, `actor:owner`-label
explanation), plus the safe owner-only reaffirm/supersede
procedure (new authenticated events referencing historical IDs).
No ratification events created; no disposition chosen; no live
mutation. Exit: document complete; live heads unchanged from WP0.

## WP6 — Phase 2 P1 reliability (F-05, F-06, F-07, F-11, F-13, F-14)

- F-05: `depgraph.Transitive` (`depgraph.go:74`) into fingerprint
  `Deps` (`fingerprint.go:51–60`) and scope sets (`decisionsFor`
  88–113, `govChangedSince` `stale.go:84–99`); sorted, bounded
  with explicit overflow error. Tests: A→B→C tail amend stales A
  + B, unrelated clean; diamond; 10-deep perf sanity.
- F-06: shared flock (`LOCK_SH`, new `lock_linux.go` helper) in
  `Read` (`ledger.go:172`) covering Verify/Head/Summarize;
  deadlock audit of append-reads-under-lock; torn tail → explicit
  recovery-required error, append refuses; owner-authorized
  `ledger-salvage` design (D1 grant; preserves damaged bytes as
  evidence; records seq range + digest + decision event; no
  silent truncate). Tests per prompt5 §5 incl. concurrent
  append+verify stress and multi-process suite still green.
- F-07: deterministic decision event IDs
  (`DeterministicID("decision", project, proposalID)` in
  `envelope.go:51`) so concurrent resolves collapse to
  `ErrDuplicate` returning the original receipt; service-level
  per-project mutex serializing check-apply-materialize;
  duplicate legacy decisions pinned first-wins (documented).
  Tests: double-accept, accept-vs-reject, same-key retry,
  interrupted resolution + recovery, exactly-once amendment.
- F-11: central `validProject` (`^[A-Za-z0-9][A-Za-z0-9._-]{0,64}$`,
  reject empty/`.`/`..`/separators) in `ledger.Open`
  (`ledger.go:72`) + `ledgerFor` + HTTP/MCP/CLI project flags;
  `Timeline` gains `GetProject` gating (unknown → error, not
  empty). Tests at ledger/service/HTTP layers + traversal set.
- F-13: exclude `origin:imported` establishment events from
  `decisionsFor` + `govChangedSince` (origin exclusion, not
  `RecordedAt` — attacker-influenced); keep genuine
  effective-state changes explicit via fingerprint comparison.
  Tests: late top-up stales nothing; native amend still stales;
  mixed ordering deterministic.
- F-14: `stale.go:38–44` split — empty snapshot ID stays
  grandfathered `context_unknown`; non-empty ID + missing file →
  stale ("context snapshot missing; re-report"); optional
  `ContextIssued` cross-check. Tests: deleted snapshot stales,
  cannot resurrect verified; restore recomputes deterministically.
Exit: every prompt5 §5 test green; race suite extended
where concurrency is implicated.

## WP7 — Phase 3 P2 operational correctness (F-08–F-10, F-12, F-15, F-16)

- F-08: `amendment` raw-JSON passthrough in `handleScope`
  (`http.go:156`) + `scopeArgs`/`ToolProposeScope`
  (`mcp.go:71,156`) into `PutReport` (existing `parseAmendment`
  validation); malformed → identical 400/errors on all three
  transports; note-only still accepted. If any op stays
  CLI-only, pin it as explicit contract + test.
- F-09: `findProposal` (`resolve.go:137`) — seq fast-path only
  for `^ses-\d{8}-[0-9a-f]+-\d+$`, else exact
  `reportFromEvent(e).ID` / legacy-ID equality. Coexistence
  tests (legacy `x-123` vs native seq 123).
- F-10: `findByKey` (`session.go:92`) filters by expected event
  type; `sessionFromEvent` verifies `EventType`; cross-type key
  reuse → explicit conflict error. Same-op retry receipts
  unchanged.
- F-12: `ListBaselines` (`browse.go:29`) + `ListPrompts` (123)
  return contextual errors (project/version) instead of
  `continue`; dashboard status-oracle surfaces errors, never
  healthy-looking partial data. Repair-restores-siblings test.
- F-15: `linkReplaces` (`isolate.go:141`) scoped to a per-run
  parent dir (or copy-only go.mod replace rewrite — implementer
  picks, documents); full-parent cleanup. Concurrent
  different-target + post-cleanup `/tmp` assertions.
- F-16: `copyFile` (`isolate.go:238`) symlink policy — resolve +
  materialize safe in-tree files, skip/reject outside-tree and
  dir links with provenance-recorded reasons; hostile-symlink
  test proves victim trees untouched; monitored repos unmodified.
Exit: prompt5 §6 tests green; parity suite extended for
amendments; no live-root or monitored-repo writes.

## WP8 — Phase 4 P3 F-17 sub-items

In review priority order, code change + regression test each, no
platform expansion: `Rebuild` verify-before-`RemoveAll`;
`Evidence` rebase-tolerance (`git-error` evidence, continue with
worktree changes); `Activity ?limit=` (default 100, max 500);
prompt/session ID collision-check-and-regenerate; `GetPrompt`
doc-vs-snapshot accuracy (fix comment or bind); `BaselineAccepted`
emit-or-remove decision (recorded); taxonomy payload-version
honesty; `claims()` strictness; HTTP 400-vs-404 documentation
(contract unchanged unless an explicit owner decision says
otherwise). Inapplicable items need evidence, not silence.
Exit: each sub-item fixed+tested or dispositioned with evidence.

## WP9 — Durable browser E2E (§8, D5)

Port the nine-state lab (currently `dashboard-e2e.sh` + throwaway
probes) into committed `browser/e2e/`: pinned requirements,
throwaway-root fixtures, D6 test grants for lab approvals (never
live, never real owner ops), per-state service-vs-DOM agreement
assertions, distinctness checks, read-only DOM checks, state +
viewport matrix, console/page-error gates, committed screenshots,
cleanup + no-live-binary-overwrite guarantees. Runner script with
dependency preflight. Exit: full suite green from a clean
checkout (modulo documented system-Chrome requirement); §8
checklist mappings recorded.

## WP10 — Phase 5 final verification + report

Re-run the prompt5 §11 battery end to end (gofmt, vet, full
suite, race suites, multi-process/concurrency, anchor/integrity,
auth negative+positive, verification matrix, baseline matrix,
staleness direct+transitive, resolution races, parity,
traversal, symlink/isolation, migration idempotency in isolated
roots, browser E2E, GET-only/read-only audits, disposable-root
multi-project dogfood). Re-verify live heads match WP0 + zero
new native owner events. Inspect the final diff. Write
`plans/execution/prompt5-remediation-result.md` per §14 (all 12
sections; every finding dispositioned FIXED AND VERIFIED /
FIXED, NOT FULLY REPRODUCED / NOT FIXED / DEFERRED WITH
RATIONALE / REQUIRES HUMAN OWNER DECISION / NOT APPLICABLE,
WITH EVIDENCE; readiness recommendation). Append §13 decisions.
Exit: BLOCK lift/downgrade recommendation evidenced; report
complete; tree uncommitted.

## R. Risks, non-goals, open questions

Risks: (1) F-02 contract rewrites committed tests — sequenced in
WP2 with the rewrite recorded as a contract change. (2) Anchor +
shared-lock interplay (F-03/F-06) — WP3 lands the anchor first,
WP6 re-verifies under concurrency. (3) Owner-ceremony UX friction
is inherent to the security property — accepted, documented.
Non-goals: prompt5 §9 prohibitions stand (no DB, no redesign, no
sandbox claims, no Miniapp concepts in core); no live-owner-act
ratification (human checkpoint, WP5 prepares only); no cloud.
Open questions: none blocking — the owner-factor choice is
delegated to the implementer by prompt5 §3 ("choose a practical
local-first mechanism"); D1 records the recommendation and its
honest residual. If implementation hits a genuine safety blocker,
it documents the smallest required decision per §10 instead of
weakening the invariant.

