# Prompt5 POC remediation result

Scope: owner-directed POC implementation of `plans/prompt5.1_plan.md`.
Must-fix F-01 (human checkpoint), F-02, F-04, F-05; simplified F-03
and F-08 as documented contracts; F-06–F-17 deferred except
demo-affecting defects (none found). No commits; working tree is the
deliverable. No live owner operations were performed by the agent;
live heads verified unchanged (see §7).

## 1. Executive summary and BLOCK assessment

The POC milestone is achieved: agents cannot perform owner acts
through the normal CLI (interactive checkpoint refuses
non-interactive invocation); `verified` requires a passing
Tracker-executed validation on approved coverage bound to the
current worktree digest; dashboard/queue/assessment/context/task
agree on the approved baseline; transitive dependency changes
stale downstream contexts. The five demo proofs execute green on a
throwaway root with human checkpoints.

On the review's full production terms, BLOCK is NOT claimed
lifted: F-01 is a practice control rather than the required
presence-backed authorization boundary, F-03 has no anchor,
F-06/F-07 concurrency hardening and F-09–F-17 are deferred. The
honest verdict is POC-READY (credible governed demo under the
documented local trust boundary), with the deferred items
explicitly listed in §11 for the next milestone.

## 2. Finding dispositions (prompt5 §14 categories)

- F-01 owner authorization: FIXED AND VERIFIED **at POC scope**
  (human checkpoint + service-side grant verification; the
  production presence boundary of prompt5.1 D1 is DEFERRED WITH
  RATIONALE — hackathon scope, no FIDO2/multi-user infra).
- F-02 independent verification: FIXED AND VERIFIED.
- F-03 truncation: DEFERRED WITH RATIONALE (hash-chain retained;
  same-UID limitation documented in code + README; external
  anchoring deferred per owner table).
- F-04 approved-baseline consistency: FIXED AND VERIFIED.
- F-05 transitive staleness: FIXED AND VERIFIED.
- F-06 readers/salvage: DEFERRED WITH RATIONALE (no demo impact;
  single-operator POC; needs the D1 production boundary for a
  safe salvage op).
- F-07 resolution races: DEFERRED WITH RATIONALE (single-operator
  POC; no concurrent-owner scenario in the demo).
- F-08 amendment parity: FIXED AND VERIFIED as the review's
  allowed alternative (explicit CLI-only contract, pinned by
  test + docs).
- F-09 legacy IDs, F-10 idempotency scope, F-11 project names,
  F-12 corrupt listings, F-13 import staleness, F-14 missing
  snapshots, F-15 replace links, F-16 symlinks: DEFERRED WITH
  RATIONALE (each: no demo-path impact; production hardening
  for the next milestone). No demo-affecting defect was found
  in any of them during implementation.
- F-17 sub-items: DEFERRED WITH RATIONALE (same).
- Historical owner events (miniapp 120, tracker 38–39):
  REQUIRES HUMAN OWNER DECISION (procedure prepared in
  `plans/reviews/historical-owner-actions.md`; untouched).

## 3. Files and components changed

- New: `internal/ownerauth/` (grant, ceremony, verify, tests);
  `internal/service/closure.go`; `internal/exec/digest.go`;
  `internal/service/{ownerauth,baseline_consistency,verify_independent,transitive_stale}_test.go`;
  `cmd/tracker/owner_checkpoint_test.go`;
  `internal/exec/digest_test.go`;
  `plans/execution/{poc-demo.sh,pty-confirm.py}`;
  `plans/reviews/historical-owner-actions.md`.
- Modified: 6 service owner methods + 6 CLI call sites (grant
  plumbing); `reconcile` verdict + inputs; `Assess` wiring;
  `ExecRecord`/`RoadmapBaseline`/`IndependentResult` types;
  `RunTestCommands` provenance; `coverage` amendment kind +
  `CoverageAmended` event + exhaustive table; fingerprint
  coverage binding; `SignalsStaleness` predicate + consumers;
  7× `LatestBaseline(...,true)` consumer switches; `Status`
  triple fields; `TaskDetail.Validations`; queue
  verified+accepted prerequisites + reasons; `webui` gov line
  dual display + validation block; ~20 test files (grants,
  approvals, rewritten obsolete contracts); runbook owner
  invocations via pty helper; README/DEV honesty notes;
  `decisions.md` (D-impl-11 rule, D-impl-16).

## 4. Root cause and correction per fixed finding

- F-01: uniform credential + CLI-hardcoded `actor="owner"`,
  service methods unchecked. Correction: interactive
  TTY+typed-fingerprint checkpoint minting exact-op grants
  (`root/op/project/target/params` MAC domain); every
  privileged service method verifies; MCP/HTTP expose no
  owner routes (attempted-call test).
- F-02: verdict counted agent `ReportTests` exit-0; independent
  runs never reached `Reconcile`. Correction: `Independent`
  per-task inputs from approved coverage expansion; pass
  requires exit 0 + digest match to current worktree; any
  covering failure blocks; agent claims are supporting info
  with explicit gaps. Queue prerequisites require
  verified + accepted with distinct waiting reasons.
- F-04: assess/context/fingerprint/task/status resolved
  newest while queue resolved approved. Correction: all
  operational consumers resolve approved; status exposes
  approved + newest labeled; establishment/observation event
  types (`TaskDefined`, `RoadmapImported`, `TaxonomyDefined`)
  excluded from staleness signals so bare proposals never
  invalidate (decisions/amendments/approvals still do).
- F-05: fingerprint/scope used direct `DependsOn` only.
  Correction: `depgraph.Transitive` closure in both signals,
  sorted, bounded (1024, explicit error).
- F-08 (alternative): amendment field silently dropped by
  HTTP/MCP. Correction: explicit CLI-only contract, pinned
  by `TestScopeAmendmentCLIOnly` + code comments + DEV note.

## 5. New regression tests and red/green evidence

- F-01: ownerauth unit (zero/cross-op/cross-root/tamper
  reject); service zero-grant ×6 + scoping; CLI non-TTY
  refusal ×6 + pipe-stdin TTY-stage case; CLI pty positive
  (real binary, throwaway root); HTTP 404 attempted-call ×6;
  MCP exact-8-tool allowlist. Red: pre-fix code has no
  enforcement point (review §F-01 demonstration stands as
  red); new negative tests fail against it by construction.
- F-02: rewritten `TestStatuses` (A–I incl. stale-digest and
  failure cases) and `TestAssessFlow` (claims-only gap, then
  coverage lifecycle to verified) — recorded contract
  changes; `TestIndependentFailureBlocksVerification`,
  `TestIndependentCoverageIsTaskScoped`,
  `TestStarCoverageNeedsOwnerApproval`,
  `TestCoverageAmendmentValidatesTasks`,
  `TestQueueRequiresVerifiedPlusAccepted` (+ lifecycle
  negative half), digest determinism/symlink tests. Red: the
  pre-rewrite tests asserting claims→verified are the
  documented red (review §E).
- F-04: `TestApprovedBaselineConsistency` matrix (v1/v2
  consumers, proposal non-staling, joint flip + staling on
  approval). Red: review §F-04 snapshot-G demonstration.
- F-05: chain/diamond/10-deep tests + bound test. Red/green
  demonstrated live: temporary direct-only reversion fails
  all three (observed), restore passes.
- F-08: `TestScopeAmendmentCLIOnly` green.

## 6. Exact commands and test results

- `gofmt -l` (excl. webui): clean. `go vet ./...`: clean.
- `go test -count=1 ./...`: all packages ok.
- `go test -race ./internal/ledger/ ./internal/service/`: ok.
- `TestQueueParity`: ok. `npm run build` (webui): ok.
- `ledger-verify`: miniapp 120 OK, miniapp-studio 59 OK,
  tracker 52 OK.
- `poc-demo.sh` (POC_DEMO_AUTO=1 validation run): all beats
  green incl. bypass-refusal, claims→unverified,
  unmapped, independent `go test` → verified, accept →
  unblock, blocker → re-gate.
- `dashboard-e2e.sh`: all snapshots A–G rebuild green.
- Browser probes (system Chrome + Playwright, throwaway
  roots): gov dual display, health, queue, populated
  validation row, acceptance block — all pass, zero
  console/page errors.

## 7. Ledger and governance integrity verification

WP0 baseline (read-only): miniapp 120/r106, miniapp-studio
59/r51, tracker 52/r24; exactly 3 native `actor:owner`
events. Final state: identical heads, identical census, all
chains `ledger-verify OK`. No assessment, owner act, or
migration touched live roots (all mutating verification ran
on mktemp roots; browser probes served snapshots).

## 8. Human authorization mechanism and security boundaries

Owner acts require an interactive terminal + typed
confirmation of the displayed operation fingerprint; grants
bind root/op/project/target/params and are verified
service-side, so direct invocation without a grant fails.
Stated boundaries (POC): stops non-interactive agents and
scripts (the demonstrated failure mode); does NOT stop a
malicious same-UID process (pty driving, in-process calls,
file edits) or a coerced/compromised owner terminal;
production needs prompt5.1 D1 presence-backed signatures
(deferred, owner-directed). Test-only minting
(`TestGrant`, pty helper) is confined to throwaway roots by
convention + root-bound fingerprints; no CLI/HTTP/MCP path
mints grants.

## 9. Historical owner events and disposition

Miniapp seq 120 (`BaselineApproved` v1), tracker seq 38
(`ScopeChangeApproved`) and 39 (`TaxonomyAmended`) remain
untouched with unattributed human provenance. Review,
effects, projections, and the safe owner-only
reaffirm/supersede procedure are prepared in
`plans/reviews/historical-owner-actions.md`. Disposition
REQUIRES HUMAN OWNER DECISION; the agent must never perform
these steps.

## 10. Remaining limitations

- One-time restale: F-02/F-04/F-05 change fingerprint
  inputs, so pre-existing snapshots recompute stale on next
  assess (honest: old fingerprints were incomplete).
- Validation covers the first repo only (pre-existing
  `RunTestCommands` scope); multi-repo tasks validate repo 1.
- Tasks that no command can meaningfully validate need an
  explicit owner coverage decision (even `true`-style) or
  their dependents wait — by strict design (§4 case 8).
- `assess`/`get-context`/session registration now require an
  approved baseline (strict F-04 consequence).
- Task detail on proposed-only projects shows the empty
  state (400 by pinned contract, gracefully handled).
- GEA: `val` joins `d`/`e` as a forbidden map-param name
  (recorded in D-impl-11).
- POC trust boundary as in §8; no sandbox, no anchor, no
  concurrency hardening (deferred items).

## 11. Deferred items with rationale

F-03 anchor, F-06 read-lock/salvage, F-07 resolution races,
F-09 exact IDs, F-10 key scope, F-11 project validation,
F-12 corrupt listings, F-13 import staleness, F-14 missing
snapshots, F-15 replace links, F-16 symlinks, all F-17
sub-items, committed browser E2E, production D1 presence:
each deferred per the owner-approved POC table (no demo-path
impact found; production hardening belongs to the next
milestone). None was found demo-blocking during
implementation; the demo and full suite pass without them.

## 12. Readiness recommendation

Ready for the POC milestone: credible governed demo,
dogfooding under the documented local trust boundary
(single-operator, same-trust agents, human checkpoints,
advisory-not-authoritative reliance on history
immutability). NOT ready for broader internal use (needs
deferred F-06/F-07/F-11 at minimum) or external adoption
(needs the full prompt5.1 hardening + production D1). Next
review should be the final adversarial review after this
implementation, per owner direction — no further plan rounds.
