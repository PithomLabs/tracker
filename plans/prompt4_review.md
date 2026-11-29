# Tracker Full-System Adversarial Review (prompt4)

Date: 2026-11-29. Reviewer: independent adversarial audit (single coherent pass).
Scope: original architecture/POC through append-only governance, dependencies,
agent queue, and Prompt3.1 dashboard. Baseline: working tree at review time
(no git commits; `git status` shows all files untracked). Live ledgers:
miniapp 120 events/r106, miniapp-studio 59/r51, tracker 52/r24, all
`ledger-verify OK` (reproduced).

Method: source inspection (no code changes, no owner-only ops, no migrations
applied, no cloud mutations). Safe reproductions only: `gofmt`, `go vet`,
`go test ./...`, `go test -race` (ledger+service), `ledger-verify/head/log`,
`queue` (read-only). No `approve-baseline`, `accept-item`,
`resolve-proposal`, `migrate-ledger --apply`, or `dashboard-e2e.sh` (rebuilds
`./tracker` binary; inspected only). Throwaway-root E2E claims inspected via
the committed runbook, not re-executed against the live root.

Deliverable path note: prompt4 §20 names
`plans/reviews/tracker-full-system-adversarial-review.md`; the tasking message
explicitly requires `plans/prompt4_review.md`. This file is that deliverable
(one new file; no other files modified).

## A. Executive verdict

**BLOCK** — two Critical invariant breaks plus unresolved human-authority
provenance and material High findings.

- Critical F-01: owner-only operations are not enforced (uniform credential,
  CLI-available to agents, service methods lack actor checks). Agents can
  approve baselines, accept work, and resolve proposals via the same CLI they
  use daily.
- Critical F-02: `verified` is derived from agent claims alone (reported
  files + reported passing tests); independently executed test results are
  recorded but never consulted for verdicts. Claims verify.
- Unresolved governance incident: two native owner acts in the live dev root
  were performed by implementation agents, not demonstrated human owners
  (miniapp seq 120 `BaselineApproved` at 06:34:36Z; tracker seq 38–39
  `ScopeChangeApproved`+`TaxonomyAmended` at 05:29:25Z). Ledger `actor:owner`
  is hardcoded by CLI and proves nothing about humanity.
- High F-03–F-07: truncatable history, approved/newest baseline split,
  transitive-staleness gap, unsynchronized readers + crash wedge, and
  proposal-race duplicates.

No PASS or CONDITIONAL PASS is warranted: governance can be bypassed (F-01),
verification is not independent (F-02), and history can be destroyed silently
(F-03). Green tests do not establish the claimed invariants (see §E).

## B. Architecture assessment

Filesystem-backed append-only ledger: sound shape (per-project JSONL,
dual revisions, UUID/import IDs, golden canonical form, mutex+flock append,
strict readers), but trust is overstated. Truncation and full rewrite with
recomputed hashes verify clean (F-03); readers take no flock (F-06); a torn
tail wedges the log with no repair path. Multi-process append itself is
correct (committed helper-process test reproduces; 8×5 exact-once, dense,
verifying — reproduced green).

Dual revision model: correct distinction and exhaustive advance table
(`AdvancesGovernance` + test-enforced). Classification reviewed: the twelve
advancing types match the normative table; `BaselineAccepted`,
`WorkAccepted/Rejected`, reports, observations, assessments correctly
non-advancing. Weakness is scope, not the table: project-wide advancing
events (including late imports) stale everything (F-13), and transitive
dependents are missed entirely (F-05).

Event projections: deterministic and delete-safe (`Rebuild` regenerates
taxonomy+summary; taxonomy projection additively ordered so late imports
cannot clobber — verified in code). Gaps: `Rebuild` deletes before reading
(no pre-verify), `ListBaselines`/`ListPrompts` skip corrupt files silently
(F-12), and payload `Version` fields are ignored by projection (confusing but
harmless; tracker seq 39 payload `v1` vs projected `v2`).

Semantic contracts: versioned, verbatim-seeded, owner-governed via amendments;
unknowns preserved (`unreviewed`, never invented). Distinct projects isolated
per-ledger. No native-amendment clobber by imports (tested live). Minor:
amending a nonexistent term creates it; mappings append unbounded.

Immutable contexts: snapshots are UUID files + `ContextIssued` events,
required `--context` on all submissions across CLI/MCP/HTTP (verified in
handlers). Fingerprint deliberately excludes repo state (correct guardrail).
Gaps: direct-deps-only, not transitive closure (F-05); newest-baseline-based,
so proposed changes stale approved work (F-04); missing snapshot files
grandfather as valid (F-14); prompts reflect live blockers, not
snapshot-time, despite “identical snapshots” claim (F-17).

Stale-context detection: two signals (fingerprint mismatch decides, event scan
explains) is the right design; stale reports stay visible but excluded from
verdicts (verified in `reconcile.verdict`). Gaps are F-04/F-05/F-13/F-14, not
the mechanism itself. Old/imported (`context_unknown`, empty snapshot) history
grandfathered, never rewritten — correct.

Proposal and owner-resolution flow: structured amendments (six kinds),
accept/reject/defer with decision events, acceptance materializes new proposed
baselines — sound. Enforcement is absent (F-01: `ResolveProposal` checks a
caller-supplied `actor` string the CLI hardcodes to `"owner"`), resolution
races duplicate (F-07), legacy-ID lookup can misfire (F-09), and the flow
requires two owner acts for one logical change (accept amendment → still must
`approve-baseline` the materialized version), which confuses the approved-vs-
proposed story (F-04).

Dependency graph: `depgraph.Validate` (self/dup/unknown/cross-project/cycle,
transitive DFS, offending path) is correct and wired into the amendment path
(would-be full graph, not just delta — verified). Harvest preserves verbatim
with non-fatal warnings (correct evidence/governance split). `Transitive` and
`FindCycle` deterministic (sorted). Queue treats unknown/cross-project deps as
blocking (fails closed). Gap: validation result unused by fingerprint/stale
beyond direct edges (F-05).

Agent queue: derivation is pure (approved baseline + assessment + reports +
acceptances, roadmap order, no stored flags) and buckets match spec (accepted
/ waiting with exact blockers / verified→in-progress / active→in-progress /
ready; unmapped and proposed excluded). Deterministic. Gaps: verdicts come
from an assessment computed against the *newest* baseline while membership
comes from *approved* (F-04); `verified-awaiting-acceptance` placement is
correct per spec but `verified` itself is unsound (F-02).

Shared service architecture: genuinely canonical — CLI, MCP, and HTTP call
`internal/service` methods; adapters serialize only (queue parity test
reproduced green). Auth is uniform (`CheckCredential` everywhere except
`version`/`init`) — which is precisely why owner-only fails (F-01). Missing:
project-name validation (F-11), operation-scoped idempotency (F-10),
pagination on growth endpoints (F-17).

CLI/MCP/HTTP parity: reads and agent writes are canonical and consistent
(context required everywhere; reports bound to session project/task). Gaps:
HTTP/MCP scope tools cannot carry structured `amendment` payloads (CLI-only;
F-08); HTTP error codes collapse to 400 incl. absent-data (pinned contract,
UI works around); no owner routes in HTTP/MCP (good) but CLI owner routes
take the same credential as agents (F-01).

Repository observation and execution: read-only by construction and honestly
documented (no sandbox claims). Git observers use read-only verbs with
`GIT_OPTIONAL_LOCKS=0`; harvest/probe read-only; tests run in disposable
copies (`PrepareWorktree`: `--no-hardlinks` clone at pinned HEAD + overlay
incl. untracked/deleted/renamed, plain-copy fallback) with pre/post snapshots
recorded per run. Gaps: absolute symlinks escape the copy (F-16); `/tmp`
replace-link race/leak (F-15); `git diff` failure on rebased repos fails
`Assess` outright (noted in F-17). Sprite/Fly path correctly double-gated
(`TRACKER_FLY_TOKEN` + `--ds-auth`, refuses otherwise; transfer manifest+
bundle only; retire on failure paths). No cloud mutations performed in review.

Read-only dashboard: true read-only UI (single headers-only GET `fetch`, no
POST/PUT/DELETE/XHR — reproduced via src+dist audit; zero
`input`/`textarea`/`contenteditable`; no `innerHTML` in src; GEA binds via
`textContent`). Queue readiness not reimplemented (buckets from service
verbatim); counts derived from service buckets; reported/observed/verified/
accepted visually distinct with gaps text. Backend enforces read-only (no
mutation routes exposed to UI; UI has no approval/accept controls). Gaps: the
UI faithfully renders an inconsistent backend (newest-baseline gov line vs
approved-baseline queue — F-04); attention builder mitigates with “queue runs
on approved vX” but the gov line still leads with proposed; repoless projects
invisible (documented); 400-on-absent requires the status-oracle skip
(documented).

Multi-project operation: per-project ledgers/baselines/assessments, no
cross-project events; snapshot project/task checked on submit; taxonomy per
project. No leakage found. Session-ID 32-bit collision and same-ID-across-
projects UI key reuse are theoretical (F-17). Dirty/clean multi-repo rendering
verified in code (per-repo rows, no governance conflation).

Local-first and generic core: holds. No database for governance state
(`go.mod` has no DB driver for Tracker paths; pgx entries are indirect via
sprites/mcp SDKs, unused by core); `internal/` outside `internal/miniapp/`
has no Miniapp/Studio/Fly/Neon concepts (adapter-only). Monitored trees stay
read-only except via the symlink escape (F-16).

## C. Findings register

Conventions: each finding lists (1) ID, (2) severity, (3) file+symbol+lines,
(4) violated invariant, (5) failure scenario, (6) reproduction, (7) impact,
(8) why tests missed it, (9) minimum durable remediation, (10) regression
tests required. Line numbers are review-time; symbols are exact.

### F-01 — Owner-only operations are not authorized (uniform credential + CLI-hardcoded actor)

1. F-01. 2. **Critical**. 3. `internal/service/service.go`
   `CheckCredential` (90–95); `cmd/tracker/main.go` `authed` (134–144);
   `internal/service/baseline.go` `ApproveBaseline`/`decideBaseline`
   (202–227, no actor check, appends `Actor:owner`); `internal/service/assess.go`
   `AcceptItem` (234–258, no check); `internal/service/probe.go` `AdoptDraft`
   (36–73, no check); `internal/service/resolve.go` `ResolveProposal` (79–82,
   `if actor != "owner"` on a caller-supplied string); `cmd/tracker/resolve.go:72`
   (`"owner"` hardcoded), `cmd/tracker/roadmap.go:88`, `cmd/tracker/assess.go:56`.
4. Violates invariants A (Tracker authority; only authorized owner ops mutate
   governance) and D (explicit human authority; agents must not acquire owner
   authority). Also breaks prompt4 §7 (CLI spoofing, direct service invocation,
   missing authorization checks).
5. Failure: any agent holding the single `TRACKER_CREDENTIAL` (required for
   its daily `register-session`/`put-*`/`get-context` work — see `README.md`
   agent loop) runs `tracker approve-baseline --project X --version vY`,
   `accept-item`, `resolve-proposal --decision accept`, or `adopt-draft` and
   succeeds. `MCP`/`HTTP` lack those routes, but agents use the CLI
   (`README`: “Coding agents work through Tracker’s CLI”), so “CLI-only” is
   no boundary at all. Direct `service.ApproveBaseline`/`AcceptItem` calls
   (tests, tooling, future adapters) likewise bypass everything.
6. Reproduction (safe, throwaway root; do NOT run against live root):
   `root=$(mktemp -d); ./tracker --root $root init` (capture token);
   create project+repo+roadmap, `import-roadmap`; as the *agent* credential,
   run `approve-baseline`, `accept-item`, `resolve-proposal --decision
   accept` — all succeed. Code proof is sufficient: `authed()` verifies only
   the uniform credential, then owner handlers call unchecked service
   methods; `ResolveProposal`’s check validates a string the caller chooses.
   Live evidence: miniapp seq 120 and tracker seq 38–39 native `actor:owner`
   events (see §D) were produced through exactly this path.
7. Impact: agents can grant themselves authority: approve their own scope,
   accept their own work, resolve their own proposals. Queue gating on
   “approved” is meaningless when the requester can approve. All downstream
   governance (readiness, acceptance, amendments) is attacker-controllable by
   any credentialed agent.
8. Why tests missed it: `cmd/tracker/forbidden_test.go` only greps command/
   tool *names* for deny-words and allowlists the owner commands — it never
   attempts an owner op with an agent identity (there is no distinct agent
   identity to test with). No test asserts that an agent *cannot* call
   approve/accept/resolve, because the code has no such property. Parity
   tests assert adapters serialize identically, not that authorization
   differs by role.
9. Minimum remediation: introduce a real owner-authorization factor separate
   from the agent credential (e.g., second secret `owner.key` 0600, or
   interactive owner confirmation, or signature). Plumb an authenticated
   role into service methods (`ApproveBaseline(ctx,…)`, `AcceptItem`,
   `ResolveProposal`, `AdoptDraft`, `RejectBaseline`, `MigrateLedger-apply`)
   and reject non-owner callers *in the service layer* (never trust the
   adapter string). Keep MCP/HTTP without owner routes. Document that the
   pre-fix live owner events are unattributed (see §D) and decide (with the
   human owner, out of band) whether to re-affirm them via the new factor as
   new events (never rewrite).
10. Regression tests: agent-credential `approve-baseline`/`accept-item`/
    `resolve-proposal`/`adopt-draft` must fail (CLI level, throwaway root);
    direct service calls without owner role must fail; owner-role calls must
    succeed; MCP/HTTP must still expose no owner routes (extend
    `forbidden_test.go` from name-grep to attempted-call); credential-leak
    test (agent token alone insufficient).

### F-02 — `verified` is computed from agent claims; independent execution is ignored

1. F-02. 2. **Critical**. 3. `internal/reconcile/reconcile.go` `verdict`
   (154–157: `passingTests>0 && (hasFiles||hasCompletion) && failingTests==0`
   → `StatusVerified`, where `passingTests` counts `ReportTests` with
   agent-supplied `ExitCode==0`, 116–121); `internal/service/assess.go`
   `Assess` (126–130: `reconcile.Inputs` carries Reports/Changed/Accepted/
   Stale/Decided — no independent test-run field) and `emitAssessment`
   (test-run evidence recorded as events/assessment evidence only, never fed
   to `Reconcile`); `internal/service/evidence.go` `RunTestCommands`
   (61–116, results appended to `evidence`, verdicts unaffected).
4. Violates invariant C (claims≠evidence≠verified≠accepted; “An agent must
   never verify its own work merely by submitting a passing test report or
   completion claim”) and prompt4 §8 (prerequisite satisfaction requires
   independent verification + explicit owner acceptance).
5. Failure: agent runs nothing, then submits `put-files --files work.txt`,
   `put-tests --command "go test ./..." --exit 0 --output ok`, and
   `put-completion`. Next `assess` marks the task `verified` (and
   `queue` shows it in-progress/verified-awaiting-acceptance; after any
   owner `accept-item` — itself bypassable via F-01 — dependents unblock).
   Independently executed `TestCommands` (even failing ones) cannot prevent
   this: `RunTestCommands` output is not an input to `Reconcile`. A failing
   independent run appears only as assessment evidence text.
6. Reproduction: committed `TestAssessFlow` *is* the repro — it files
   agent `put-files` + agent `put-tests exit 0`, runs `Assess`, and asserts
   `StatusVerified` (`internal/service/assess_test.go:52–68`). Unit-level:
   `internal/reconcile/reconcile_test.go:TestStatuses` item D (files claim +
   tests-claim exit 0 → `verified`). To show independence failure: set the
   project’s `TestCommands` to a command that exits nonzero, file passing
   agent claims, `assess` — verdict stays `verified` while assessment
   evidence records the failing independent run.
7. Impact: the central trust claim (“Tracker independently verifies”) is
   false. Queue readiness, prerequisite satisfaction, and dashboard health
   all rest on self-attestation. Combined with F-01, a single agent can take
   any task from untouched to accepted-and-unblocking without doing the work
   or passing any real test.
8. Why tests missed it: tests *enshrine* the bug as the contract
   (`TestStatuses`, `TestAssessFlow` assert claims→verified). The “claims-
   never-verify” acceptance item (append-only result §Acceptance #14) was
   marked green without a test that files passing claims alongside failing
   (or absent) independent evidence and asserts *not* verified. No test
   feeds independent `test-run` evidence into `Reconcile` because no such
   input exists.
9. Minimum remediation: make `verified` require independent evidence. Smallest
   durable shape consistent with the architecture: extend `reconcile.Inputs`
   with per-task attributable independent results (at minimum: project-level
   authorized test runs pass/fail + observed changed-file linkage already
   present), and gate `StatusVerified` on (a) no failing independent runs,
   (b) at least one passing independent run covering the task where commands
   are task-attributable (or project-level pass where not), plus existing
   files/completion linkage; keep agent test claims as supporting evidence
   only (never sufficient). Document the exact rule in `D-impl-08`’s
   successor (append-only decision event, not a rewrite). Do NOT merely
   rename the status.
10. Regression tests: claims-only (files+passing claims, no independent pass)
    → `implemented-unverified`, never `verified`; passing claims + failing
    independent run → not verified (gap names the failing run); passing
    independent + files → verified; agent `exit 0` + independent nonzero →
    not verified; unmapped-only → review (unchanged); queue prerequisite
    requires verified-via-independent + accepted (extend queue tests).

### F-03 — Ledger history can be truncated or rewritten without detection

1. F-03. 2. **High**. 3. `internal/ledger/ledger.go` `Verify` (220–255:
   checks dense sequencing from 1, per-line hash vs `previous_event_hash`,
   no trusted head/length/signature); `readAll` (257–283, strict per-line);
   no anchor file, no signature, no monotonic head anywhere.
4. Violates invariant B (append-only authoritative history; corrections as new
   events; history never silently overwritten/deleted).
5. Failure: anyone with filesystem write access to `plans/ledger/<p>.jsonl`
   (same-user agents in this local-first layout) truncates the file to the
   first N lines (`head -n N … > tmp && mv tmp …`) or rewrites it wholesale
   with recomputed `previous_event_hash`/`event_hash` values (hash is plain
   SHA-256 over public canonical bytes — `envelope.go:70–79` — no secret).
   `ledger-verify` passes on the shortened/forged chain; `ledger-head`
   reports the smaller head with no alarm; projections rebuild from the
   mutilated log. Byte-flip tampering is detected (tested), but deletion and
   competent forgery are not.
6. Reproduction (throwaway copy ONLY; never the live root): copy a test
   ledger with K events; `head -n $((K-2)) ledger.jsonl > t && mv t
   ledger.jsonl`; `ledger-verify` → OK with K-2 events. Forgery: parse,
   modify a payload, recompute chain hashes with the public `CanonicalBytes`/
   `HashOf` functions, rewrite file; `Verify` → OK.
7. Impact: “immutable history” holds only against accidents, not against
   anyone who can write the file — which includes every agent on the box.
   Combined with F-01, a malicious or buggy agent can erase an approval,
   an acceptance, or a rejection and leave a clean-verifying log.
8. Why tests missed it: `TestTamperDetected` flips one byte (hash mismatch)
   but never truncates or recomputes; no test asserts that shortening the
   log fails. The threat model was “accidental corruption,” never
   “same-user writer.”
9. Minimum remediation (POC-scale, no DB): add a tamper-evident head anchor
   outside the log file itself — e.g., service-maintained
   `plans/ledger/<p>.head.json` (last seq/hash/gov, updated under the same
   flock, verified to match before append/verify; head may only advance, never
   retreat), plus a `ledger-audit` that fails when the log is shorter than the
   anchored head. Document that this raises the bar to “must corrupt two
   files consistently + win the flock,” not to cryptographic immutability;
   signatures/external anchoring remain future work. Never auto-repair.
10. Regression tests: truncated copy fails `Verify`/audit naming the missing
    suffix; rewritten-with-recomputed-hashes copy fails against the anchor;
    head file missing/corrupt fails closed; normal append advances head
    atomically (crash tests: head never ahead of durable log).

### F-04 — Approved-vs-newest baseline split (queue vs everything else)

1. F-04. 2. **High**. 3. `internal/service/queue.go:55`
   (`LatestBaseline(project,true)` = approved) vs `internal/service/assess.go:73`,
   `context.go:40`, `stale.go:59` (`currentFingerprint`), `views.go:46`
   (`Status`), `views.go:96` (`Task`) — all `LatestBaseline(...,false)` =
   newest; `fingerprint.go` decisions via newest baseline; `webui/src/store.js`
   gov line from `/v1/status` (newest) vs queue buckets from `/v1/queue`
   (approved), attention mitigation at `store.js:161`.
4. Violates prompt4 §13 and invariant G-scope consistency (queue must be a
   faithful projection; dashboard must not misrepresent governance). Also
   breaks the “approved scope is actionable” story once any amendment lands.
5. Failure (demonstrated in committed lab snapshot G, not currently live
   because dev has only v1): accept a criteria amendment → v2 materialized as
   *proposed*, queue still on approved v1. Now: Overview gov reads “baseline
   v2 (proposed), setup: approved”; queue header reads v1; assessment
   verdicts are computed against v2 items/criteria but consumed by the v1
   queue; `GetContext` issues v2 contexts for work the queue says is not
   actionable on v1; fingerprints recompute from v2, so v1 reports stale due
   to a *proposed* change. Users reasonably read the newest baseline as the
   effective one; agents work v2 while the queue gates v1.
6. Reproduction: run the committed `./plans/execution/dashboard-e2e.sh`
   (throwaway root) to snapshot G and compare `GET /v1/status` (`baseline_
   version:v2`) vs `GET /v1/queue` (`baseline:v1`) — the runbook’s own
   expected output. Code proof above is sufficient; live dev currently has
   only v1/v1 so no live divergence (verified: `ls plans/baselines/*/`).
7. Impact: misleading governance overview (the exact §13 risk); premature
   verification of unapproved scope (assessment on proposed); wasted/stale
   work (contexts for unapproved content); verdicts applied across baseline
   versions (v2 verdicts gating v1 queue entries). The “faithfully rendered,
   flagged limitation” framing understates it: the backend is inconsistent,
   not merely the UI.
8. Why tests missed it: queue tests use single-baseline fixtures (approved ==
   newest); no test builds v1-approved + v2-proposed and asserts status/
   assess/context/queue version agreement. Dashboard E2E *observed* the split
   and documented it instead of failing.
9. Minimum remediation (smallest durable, no contract break): pick one rule
   and apply everywhere — recommended: **assessment, context, fingerprint,
   task, and status-effective-version follow the approved baseline** (the
   actionable set), while status *additionally* reports newest-proposed
   version/status as labeled fields (e.g., `approved_baseline`,
   `newest_baseline`+`newest_status`). Queue unchanged (approved). `Task`
   should resolve in the approved baseline by default (add `?version=` only
   if needed for audit). Document that proposed baselines never stale
   approved contexts until approved (adjust `currentFingerprint`/
   `decisionsFor` to approved scope; amendment-acceptance still stales via
   its advancing events, which is correct and separate).
10. Regression tests: v1-approved + v2-proposed fixture asserting status shows
    both versions labeled; queue baseline == approved; assessment baseline ==
    approved; `GetContext` baseline == approved; v1 reports not staled by
    v2-proposed alone; after `approve-baseline v2`, all flip to v2 together;
    dashboard attention text updated (no “runs on approved vX” hedge needed
    once consistent — or keep as explicit dual display).

### F-05 — Transitive dependency changes do not stale downstream contexts

1. F-05. 2. **High**. 3. `internal/service/fingerprint.go:51–58` (loops
   `item.DependsOn` = direct only), `:60`/`decisionsFor` (88–113, scope =
   task + direct deps); `internal/service/stale.go:58–80`
   (`currentFingerprint` returns direct `DependsOn`), `govChangedSince`
   (84–99, `inScope` = task + direct). Contrast `depgraph.Transitive`
   (exists, used by `Task` view and queue display, but NOT by fingerprint/
   stale) and `prompt3_plan.md` §0 claim (“Dependency closure in context
   fingerprints”).
4. Violates prompt4 §6 (fingerprint must cover “direct and transitive
   dependency closure”; “Test a task whose dependency changes indirectly
   through a transitive prerequisite”) and invariant B/D scope (amendments
   must invalidate all affected contexts).
5. Failure: A depends on B, B depends on C. Owner amends C’s criteria (or
   C’s deps). B’s fingerprint changes (direct dep C included) → B’s reports
   stale (correct). A’s fingerprint: direct deps = [B] with B’s ID/title/
   criteria — all unchanged (C’s change did not alter B’s own fields);
   decisions scope = {A,B}, so C-scoped advancing events excluded. A’s
   reports stay valid and can advance (even to `verified` via F-02) on a
   superseded transitive foundation.
6. Reproduction (throwaway service test): baseline A→B→C; context+reports for
   A; amend C criteria via `resolve-proposal accept`; `assess`; assert A’s
   reports stale — currently they are not. The existing `stale_depends_test`
   covers direct-downstream only (verified by name/scope; full suite green
   without transitive coverage).
7. Impact: stale work advances as current through multi-hop chains — exactly
   the “deep dependency chain” scenario (§17.22) and the §6 transitive test.
   Queue unblocking via accepted prerequisites can rest on un-invalidated
   transitive work.
8. Why tests missed it: dependency-staleness tests assert one-hop invalidation
   only; no test builds a 3-chain and amends the tail. Inspection notes
   (“closure in fingerprints”) were trusted over the code, which is
   direct-only.
9. Minimum remediation: use `depgraph.Transitive` closure in both signals:
   fingerprint `Deps` should include transitive deps’ ID/title/criteria
   (sorted, bounded — chains are small; cap with explicit error, not silent
   truncation), and `decisionsFor`/`govChangedSince` scope should be
   task + transitive closure. Keep project-wide (empty `TaskID`) semantics.
   Preserve determinism (sorted IDs).
10. Regression tests: 3-chain tail-amendment stales head and middle but not
    unrelated tasks; diamond deps; deep chain (e.g., 10) performance sanity;
    criteria-only tail change vs depends-only tail change; unrelated-task
    negative (no over-staling).

### F-06 — Cross-process readers unsynchronized; torn tail wedges the ledger

1. F-06. 2. **High**. 3. `internal/ledger/ledger.go` `Read` (172–176: only
   in-process `l.mu`, no `flock`), `Verify`/`Head`/`Summarize` (via `Read`);
   `Append` (107–113: in-proc mutex + `flock`, then `readAll`+`appendFile`);
   `appendFile` (287–310: single `Write`+`Sync`, no temp+rename, no tail
   recovery).
4. Violates prompt4 §4 (cross-process concurrency: readers observing partial
   records; concurrent verify/append; recovery after interrupted writes;
   atomic append/crash consistency).
5. Failure A (spurious failure): process P1 holds `flock` mid-`Write` of a
   large line; P2 calls `Read`/`Verify` (no flock) and observes a torn final
   line → strict decode fails, `Verify` reports corruption, `Queue`/`Status`
   error — during *normal* concurrent operation. Failure B (wedge): crash/
   kill between `Write` start and `Sync` completion leaves a partial last
   line; every future `Read` fails, so `Append` fails at its initial `readAll`
   and `Verify` fails — the ledger is unwritable and unverifiable with no
   sanctioned repair (`rebuild` only rebuilds projections; manual truncation
   would be history mutation).
6. Reproduction A: helper-process test with N appenders writing large payloads
   while a verifier loops `Verify` — expect intermittent `line N: …`
   failures (no such test exists). Reproduction B: append a valid ledger,
   truncate the last byte of the file (simulating torn write), then `Read`/
   `Append` — both error; no CLI recovers.
7. Impact: reliability + availability. Concurrent assess/queue/verify during
   agent submissions can spuriously fail; a single crash can permanently
   wedge a project’s governance log, requiring out-of-band surgery that
   itself violates append-only.
8. Why tests missed it: `TestConcurrentAppend` (50 goroutines) shares the
   in-process mutex *and* never reads concurrently; `TestMultiProcessAppend`
   appends from children but the parent only reads after all join — no
   concurrent read/verify load. No torn-tail/crash test exists (plan’s
   “partial-write/corruption test” was specified in prompt2.1 WP1/WP8-8 ★
   but the committed suite only has flip-a-byte tamper, not truncation).
9. Minimum remediation: (a) take a shared `flock` (`LOCK_SH`) in `Read`
   (and hence Verify/Head/Summarize) so readers never observe a torn tail
   under a held exclusive append lock; (b) make append crash-atomic for
   readers: write the full line to a per-append temp file + `fsync`, then
   `read`-`append`-under-`LOCK_EX` via single `write(2)` of the complete
   buffer (already single-Write; keep) — and document that torn tails from
   pre-fix crashes require an explicit, audited `ledger-salvage` owner op
   (new event recording the salvaged seq range, never silent truncate).
   Do NOT auto-truncate on read.
10. Regression tests: concurrent append+verify stress (no spurious failures);
    torn-tail fixture fails `Verify` naming the sequence AND `Append` refuses
    with a salvage-required error (not a generic decode error); post-salvage
    chain verifies with an explicit salvage event; shared-lock readers do not
    block each other (timing sanity, not flaky assertion).

### F-07 — Concurrent proposal resolutions duplicate decisions and baselines

1. F-07. 2. **High**. 3. `internal/service/resolve.go` `ResolveProposal`
   (90–112: `findProposal` + `proposalDecision` read, then `Append` decision,
   then `applyAmendment` appends + `materializeAmendedBaseline` — no lock
   across check-and-act, no idempotency key on decision events).
4. Violates prompt4 §7 (conflicting/repeated decisions, duplicate resolution,
   race between resolution and concurrent updates) and §17.13.
5. Failure: two owners (or owner CLI + stray retry) resolve the same proposal
   concurrently (accept/accept or accept/reject). Both reads see undecided;
   both append decision events (distinct IDs, no key dedup); both apply
   amendments (for accept/accept: two `TaskAmended`+`RoadmapAmended`+
   `BaselineProposed` chains, versions vN+1 and vN+2 with the same patch).
   `proposalDecision` returns the *last* decision (loop overwrite,
   166–190), so the outcome depends on append order — nondeterministic
   governance from a deterministic log.
6. Reproduction: throwaway root, one criteria proposal; two goroutines/
   processes call `ResolveProposal(sameID, accept)` concurrently; assert
   exactly one decision event and one new baseline — currently two. (No
   idempotency key is set on `ScopeDecision` appends, so `ErrDuplicate`
   cannot save this.)
7. Impact: duplicate/conflicting governance acts; double baselines for one
   approval; accept+reject race yields ambiguous state (last-wins silently).
   Materially incorrect task readiness if dup amendments diverge.
8. Why tests missed it: resolve tests are single-threaded accept/reject/defer
   unit cases; no concurrency test; `proposalDecision` last-wins never
   asserted against duplicates.
9. Minimum remediation: make resolution idempotent and atomic: deterministic
   decision event ID (`DeterministicID("decision", project, proposalID)`) so
   concurrent appends collapse to `ErrDuplicate` (existing wins, second
   caller gets the original receipt); on `existed`, return the existing
   decision without applying amendments. Additionally, serialize
   check-apply-materialize under the project append lock (expose a
   service-level per-project mutex or ledger transaction helper; do not rely
   on callers). Reject second decisions explicitly (already done
   single-threaded via `already %s` — extend to the duplicate-append path).
10. Regression tests: concurrent double-accept → one decision, one baseline,
    second caller gets `already accepted` (or duplicate receipt, pinned);
    accept-vs-reject race → exactly one decision, loser errors; retry with
    same key → same `Resolution` (idempotent); `proposalDecision` with
    (legacy) duplicates fails closed or pins first-wins (decide + document).

### F-08 — HTTP/MCP cannot submit structured amendments (CLI-only parity gap)

1. F-08. 2. **Medium**. 3. `internal/http/http.go` `handleScope` (156–174:
   decodes Session/Body/Context/Project/Key, no `amendment`, calls
   `PutReport` without it); `internal/mcp/mcp.go` `scopeArgs` (71–78, no
   amendment) and `ToolProposeScope` handler (155–165); contrast
   `cmd/tracker/resolve.go` `runProposeScope` (24, `--amendment JSON|@file`)
   and `service.ReportInput.Amendment` (`session.go:150`, validated at
   201–205).
4. Violates prompt4 §9 (transports call the same canonical logic; request
   validation consistent; no adapter-specific governance result).
5. Failure: HTTP/MCP agents can only file scope *notes* (decision-only
   approvals); they cannot propose `criteria`/`depends`/`item`/`taxonomy-*`
   amendments. An MCP-only agent following the documented flow hits a dead
   end (proposal accepted but nothing applied), while a CLI agent succeeds —
   different governance outcomes by transport.
6. Reproduction: via HTTP `POST /v1/scope` with an `amendment` field — server
   ignores it (struct has no such field; `json.Decoder` drops unknown
   fields silently). Via MCP `tracker_propose_scope` — no amendment arg in
   schema. CLI with `--amendment` succeeds on the same root.
7. Impact: bounded functionality loss for HTTP/MCP agents; parity claim
   (“identical … verdicts”) holds only for the subset HTTP/MCP can express.
   No unauthorized mutation (fail-safe direction), but inconsistent UX and
   unverifiable “transport parity” for the amendment path.
8. Why tests missed it: parity tests cover queue/assessment/reports, never
   scope-with-amendment across transports; HTTP round-trip test files a
   progress report only.
9. Minimum remediation: add `amendment` (raw JSON) to HTTP `/v1/scope` and MCP
   `tracker_propose_scope` args, pass through to `PutReport` (which already
   validates via `parseAmendment`); reject malformed amendments 400 with the
   parser error. Keep CLI unchanged.
10. Regression tests: HTTP and MCP submit `criteria` amendment → stored
    proposal carries it; malformed amendment → 400/error on all three
    transports identically; note-only proposals still accepted.

### F-09 — `findProposal` can match the wrong proposal via legacy IDs

1. F-09. 2. **Medium**. 3. `internal/service/resolve.go` `findProposal`
   (137–160: extracts trailing `-<N>` as `seq` via `LastIndex`+`Atoi`
   without validating the `ses-…-<NNN>` shape, then `e.Sequence==seq` OR
   `proposalMatches`).
4. Violates §7 (exact proposal identity; no confused deputy).
5. Failure: migrated reports keep legacy IDs (`session.go:256–258`). A legacy
   ID ending in `-<digits>` (e.g., `rep-old-123`) parses as `seq=123`; if any
   `ScopeChangeProposed` event has sequence 123 (different session/task),
   `findProposal` returns it (first match in ledger order among proposals
   with that seq — actually unique seq, so the wrong proposal). Owner
   intending to resolve the legacy proposal resolves an unrelated one (or
   gets “already decided” for the wrong one).
6. Reproduction: fixture ledger with a native proposal at seq 123 and a legacy
   `ScopeChangeProposed` event with `LegacyID: "x-123"`; `ResolveProposal(
   "x-123", reject)` — resolves the seq-123 native proposal instead of (or
   in addition to failing to find) the legacy one.
7. Impact: bounded (requires legacy IDs with numeric suffixes colliding with
   live sequences) but consequential when hit (wrong scope decision).
8. Why tests missed it: resolve tests use fresh `ses-…-NNN` IDs only; no
   legacy-ID fixtures; migration tests assert counts/digests, not
   resolve-by-legacy-ID.
9. Minimum remediation: validate shape before seq-match: only use the
   fast-path `seq` when the ID matches `^ses-\\d{8}-[0-9a-f]+-\\d+$`; always
   also require `proposalMatches` OR explicit legacy-ID equality (compare
   `legacyReportID(e)==reportID`). Prefer exact `reportFromEvent(e).ID`
   comparison over seq inference.
10. Regression tests: legacy `x-123` + native seq-123 coexistence; legacy-ID
    resolve hits legacy; native-ID resolve hits native; numeric-suffix
    non-proposal IDs never match proposals.

### F-10 — Session idempotency-key lookup is type-confused

1. F-10. 2. **Medium**. 3. `internal/service/session.go` `findByKey` (92–103:
   returns first event with matching `IdempotencyKey`, any type) +
   `RegisterSession` (61–65: `sessionFromEvent(existing)` assumes
   `AgentSessionStarted`) vs `PutReport` (210–218: duplicate-key `emit`
   returns any-type event, then `reportFromEvent` fails closed for
   non-reports).
4. Violates §9 idempotency (works across retries — must not return wrong
   objects).
5. Failure: client reuses key K for a session registration and later a
   report (or vice versa; keys are client-chosen, documented only as
   “optional”). `RegisterSession(key=K)` after a report used K returns
   `sessionFromEvent(reportEvent)` — JSON unmarshal of a claim payload into
   `AgentSessionStartedPayload` yields zero values, no error — so caller gets
   `Session{ID:"",…}` and proceeds to file reports against `""` (later
   failing confusingly) instead of getting a key-conflict error.
6. Reproduction: throwaway root; `PutReport(..., Key:"dup")` (any kind);
   then `RegisterSession(..., key:"dup")` — returns empty-ID session, nil
   error (code-inspection proof; no test covers cross-type keys).
7. Impact: confusing failures, potential misassociation if callers do not
   validate empty IDs. No silent governance mutation (downstream `GetSession`
   fails), but a correctness wart in a claimed guarantee.
8. Why tests missed it: idempotency tests use per-operation keys; no
   cross-type key test; `sessionFromEvent` never asserts the source event
   type.
9. Minimum remediation: scope keys by operation: `findByKey` should filter
   `EventType==AgentSessionStarted` for registration; ledger-level duplicate
   keys across types should either be rejected at append (preferred: keys
   namespaced, e.g., require distinct prefixes or store op type) or surfaced
   as conflict errors, never wrong-type receipts. At minimum, `sessionFromEvent`
   must verify `e.EventType` and error otherwise.
10. Regression tests: report-key then register-same-key → explicit conflict
    error (not empty session); session-key then report-same-key → explicit
    conflict (not “not a report event”); same-key retry of same op →
    identical receipt (unchanged).

### F-11 — Project names unvalidated; ledger paths traversable

1. F-11. 2. **Medium**. 3. `internal/ledger/ledger.go` `Open` (72–81:
   `filepath.Join(dir, project+".jsonl")`, no validation);
   `internal/service/ledgerhelp.go:11–13` (`ledgerFor`, no check);
   `internal/service/views.go` `Timeline` (233–234: `ledgerFor(project)`
   directly from HTTP `?project=`, no `GetProject` gate). `store.Store.join`
   blocks `..` segments, but ledger paths bypass `Store`.
4. Violates §7/§9 (malformed references fail closed; input boundaries safe)
   and §15 (shared path collisions).
5. Failure: credentialed caller passes `project=../foo` (HTTP `/v1/timeline`,
   `/v1/queue` via `LatestBaseline`→`Store` blocks `..` but `Timeline` does
   not). `Timeline` reads/creates `plans/ledger/../foo.jsonl` =
   `plans/foo.jsonl` (inside root, outside ledger dir). `Append` paths with
   crafted projects create arbitrary `*.jsonl` files in the root; reads of
   existing non-ledger `.jsonl` either fail decode (DoS-ish error) or, if
   envelope-shaped, leak cross-context data. `"/"` in names creates
   subdirs/empty-ledger confusion.
6. Reproduction: `GET /v1/timeline?project=../..%2Ftmp%2Fx` (encoded) —
   `Open` succeeds (mkdirs), `Read` returns empty (no error), timeline `[]`
   instead of 400. Code proof sufficient; no live exploit attempted.
7. Impact: bounded (constrained to `*.jsonl` under root due to suffix; cannot
   overwrite the credential file exactly). Still: file-creation primitive,
   confusing empty results for invalid projects, and a foothold for F-03
   (anchor files, if added per remediation, must also validate names).
8. Why tests missed it: tests use well-formed `demo`/`mp` names; no
   hostile-input project tests; `Store`’s `..` check was assumed to cover all
   paths, but ledger paths do not use `Store`.
9. Minimum remediation: central `validProject(name)` (e.g.,
   `^[A-Za-z0-9][A-Za-z0-9._-]{0,64}$`, reject `.`/`..`/`/`/empty) enforced
   in `ledger.Open` and in service entry points (or at least `ledgerFor` +
   HTTP/MCP/CLI project flags). Fail closed 400/invalid-argument. Add
   `GetProject` gating where cheap (Timeline) for “unknown project” errors.
10. Regression tests: `../x`, `a/b`, empty, overlong, dot names rejected at
    ledger + service + HTTP layers; valid names with `-_.` accepted;
    `Timeline` unknown-project errors (not empty list).

### F-12 — Corrupt baseline/prompt files silently skipped in listings

1. F-12. 2. **Medium**. 3. `internal/service/browse.go` `ListBaselines`
   (29–31: `ReadJSON` error → `continue`), `ListPrompts` (123–125: same).
   Contrast `GetBaseline`/`GetPromptByID` (error) and `Activity` (propagates
   `Reports` errors).
4. Violates fail-closed reads (§9/§11: counts agree with authoritative ops;
   no silent drops).
5. Failure: a single corrupt `plans/baselines/<p>/v2.json` (bitrot, torn
   write, edited by hand) vanishes from `ListBaselines` (and hence Portfolio
   cards, `loadBaseline` picking `list[0]`, attention `bl` logic) while
   `GetBaseline(v2)` errors. Dashboard shows v1 as newest with no error;
   `Status` (`LatestBaseline`) *does* error on `GetBaseline` failure
   (307–308 return err) — inconsistent: list says one thing, status errors,
   task may 400. Silent evidence loss.
6. Reproduction: throwaway root, two baselines; corrupt v2 JSON (truncate);
   `ListBaselines` returns [v1] nil error; `GetBaseline(v2)` errors.
7. Impact: bounded reliability/consistency; hides data loss; dashboard and
   API disagree. No silent governance mutation (writes unaffected).
8. Why tests missed it: no corrupt-file listing tests; happy-path fixtures
   only.
9. Minimum remediation: fail closed: return the `ReadJSON` error (with
   `project/version` context) from listings instead of skipping. If
   skip-tolerance is ever desired, add an explicit `?tolerant=` flag —
   never default.
10. Regression tests: corrupt baseline in list → error naming version;
    corrupt prompt → error; valid siblings unaffected once corrupt file
    repaired; dashboard status-oracle path surfaces the error (not empty).

### F-13 — Late-arriving imports stale active contexts

1. F-13. 2. **Medium**. 3. `internal/service/stale.go` `govChangedSince`
   (91: `e.Sequence > snap.LedgerSeq`, no origin/`RecordedAt` consideration)
   + `fingerprint.go` `decisionsFor` (102–110: includes every advancing event
   ID in scope, including `origin:imported`); live evidence: miniapp seq
   117–119 top-up (`Project/RepoRegistered` non-advancing, but seq 119
   `TaxonomyDefined` advancing, `RecordedAt` 05:30:12Z, appended after 116
   native events) — project-wide (`TaskID==""`) so it stales every pre-119
   snapshot.
4. Violates §5/§6 (honest historical representation; ordinary non-governance
   activity must not invalidate; relevance-scoped staleness).
5. Failure: run migration top-up (or any late genesis import containing an
   advancing type) on a live project with in-flight agent work. All active
   contexts’ fingerprints gain new decision IDs and the event scan sees
   newer advancing seqs → every open report stales, agents must re-report,
   even though requirements did not change (the import backfills history).
6. Reproduction: fixture with context+reports, then `MigrateLedger(false)`
   top-up adding a `TaxonomyDefined` imported event; `assess` → prior
   reports listed under `stale_reports` with “predate a governance
   amendment.”
7. Impact: disruptive (mass invalidation) and dishonest framing (history
   backfill presented as amendment). Bounded (imports are infrequent, owner-
   run) but exactly the “imported vs native” confusion §5 warns about.
8. Why tests missed it: migration tests assert counts/idempotence/digests,
   never staleness-before/after; stale tests use native amendments only.
9. Minimum remediation: exclude `origin:imported` establishment events from
   staleness signals (both `decisionsFor` and `govChangedSince`), OR scope
   them by `RecordedAt` (only events with `RecordedAt` after snapshot
   `IssuedAt` count — but `RecordedAt` is attacker-influenced for imports;
   prefer origin exclusion). Keep imported *approvals/acceptances* (also
   historical) from staling: they are non-advancing already, so only
   advancing imports matter (`TaxonomyDefined`, `RoadmapImported`,
   `TaskDefined`, `PolicyPublished` as imported).
10. Regression tests: top-up import after active work → no new staleness;
    native amendment after import → stales (unchanged); mixed ordering
    (import lands between two natives) deterministic.

### F-14 — Deleted snapshot files un-stale reports (fail-open)

1. F-14. 2. **Medium**. 3. `internal/service/stale.go:41–44` (`GetSnapshot`
   error → `continue`, i.e., treated as *not* stale); snapshots are plain
   files `plans/contexts/<id>.json` (`context.go:97`, no existence anchor in
   projection).
4. Violates §6 (stale reports prohibited from advancing) under the
   filesystem-storage path (§3A: check filesystem paths too).
5. Failure: agent (same-user FS access) deletes
   `plans/contexts/<its-context>.json` after its reports went stale. Next
   `assess`: `staleReports` skips those reports (snapshot unknown → valid
   history branch), so they count toward `verified` again. New submissions
   under the deleted context correctly fail (`PutReport` requires the file),
   but *existing* stale reports resurrect.
6. Reproduction: throwaway root; context → reports → amend (reports stale);
   `rm plans/contexts/<id>.json`; `assess` → `stale_reports` empty,
   verdicts advance. (Do not run against live root.)
7. Impact: bounded (requires direct FS writes, already outside the service
   API; combined with F-03’s threat actor). Still a fail-open in a security-
   relevant check.
8. Why tests missed it: no missing-snapshot staleness test; “unknown snapshot
   reads as valid history” was intended for pre-context imports (empty
   snapshot IDs, handled at :38–40), not for deleted files, but the code
   conflates both.
9. Minimum remediation: distinguish “never had a snapshot” (empty ID →
   grandfather, current :38–40) from “had one, now missing” (non-empty ID +
   `GetSnapshot` error → treat as *stale*, gap “context snapshot missing;
   re-report under fresh context”). Optionally cross-check `ContextIssued`
   ledger events as a second source (existed → stale, never-existed →
   grandfather).
10. Regression tests: deleted-snapshot reports → stale (not counted);
    empty-context reports → valid (unchanged); snapshot restored → original
    staleness recomputed deterministically.

### F-15 — `linkReplaces` leaks and races symlinks in shared `/tmp`

1. F-15. 2. **Medium**. 3. `internal/exec/isolate.go` `linkReplaces`
   (141–164: `link := filepath.Join(filepath.Dir(dst), …)` where `dst` is
   `/tmp/tracker-exec-XXX`, so links land in `/tmp/<name>`; `Lstat`-exists →
   skip; no cleanup of `link` in `PrepareWorktree` cleanup (99,109,114)).
4. Violates §10 (disposable-copy behavior; cleanup) and test-trust (F-02’s
   independent runs must test the right code).
5. Failure: two concurrent `Assess` runs for projects whose `go.mod` has
   `replace … => ../miniapp` with *different* absolute miniapp checkouts:
   run A symlinks `/tmp/miniapp → /chk/A/miniapp`; run B sees exists, skips,
   and tests A’s miniapp instead of B’s. Links persist after cleanup
   (only `dst` removed), so stale links poison later runs even
   single-threaded (B tomorrow reuses A’s yesterday link). `/tmp` fills with
   tracker-owned symlinks.
6. Reproduction: two temp src trees with `go.mod` replace `../shared` pointing
   at different `shared` dirs; `PrepareWorktree` both concurrently; second
   copy’s `../shared` resolves to the first’s target.
7. Impact: wrong-code testing (independent evidence untrustworthy),
   cross-project contamination, `/tmp` litter. No privilege escalation
   (same user), but correctness of the already-weak verification path (F-02)
   degrades further.
8. Why tests missed it: isolate tests are single-run, single-replace-target;
   no concurrent-different-target test; no post-cleanup `/tmp` assertion.
9. Minimum remediation: scope links to the copy, not its parent: create
   `dst`-sibling dir per execution (e.g., `dst.parent/tracker-exec-XXX.links/`
   …) — better: resolve `../x` relative to `dst` by creating the link *inside*
   a per-run parent (`mkdtemp` parent holding both `work/` and `x` links),
   and remove the whole parent on cleanup. Alternatively, rewrite the copied
   `go.mod` replace to the absolute source target (copy-only edit; source
   untouched). Gate to single-level `../x` stays documented.
10. Regression tests: concurrent different-target replaces → each copy sees
    its own target; post-cleanup parent dir contains no tracker links;
    absolute/deep replaces still left alone.

### F-16 — Absolute symlinks in repos escape the isolated execution copy

1. F-16. 2. **Medium**. 3. `internal/exec/isolate.go` `copyFile` (238–268:
   `Lstat`→symlink→`Readlink`→`Symlink(target,dst)` verbatim, absolute or
   relative) via `overlayWorktree` (194–226) and `copyTree` (271–291);
   `RunTestCommands` (`evidence.go:66–116`) executes owner commands in the
   copy.
4. Violates invariant F (monitored repos read-only; validation in disposable
   copies) in the symlink case.
5. Failure: monitored repo contains an absolute symlink, e.g.,
   `link -> /home/u/tracker/plans/ledger/miniapp.jsonl` (accidental vendor
   link or malicious fixture). `PrepareWorktree` reproduces the identical
   absolute link in the temp copy. An authorized test command that writes
   through `link` (e.g., `go test` writing fixtures, or `cp out link`)
   modifies the live Tracker root/monitored tree outside the copy. Pre/post
   `SnapshotRepo` compares the *source* repo (not the Tracker root), so a
   write to Tracker files via symlink is not even recorded as
   `source_changed`.
6. Reproduction: throwaway src repo with `evil -> /tmp/victim` absolute link;
   `PrepareWorktree`; write via `dst/evil`; `/tmp/victim` modified. (No live
   run performed.)
7. Impact: bounded (requires symlink in an owner-configured repo + a test
   command that writes through it; same-user, no privilege escalation). But
   it breaks the “cannot be written by construction” guarantee and can
   corrupt live governance files from inside “isolated” execution.
8. Why tests missed it: isolate tests cover modified/staged/untracked/
   renamed/deleted overlays, never symlink-through-write; hostile-payload
   tests target command auth, not worktree links.
9. Minimum remediation: do not reproduce symlinks as symlinks in the copy:
   resolve and copy file contents (regular files), skip non-regular/symlink-
   to-dir with a recorded warning, and reject absolute-link targets escaping
   the source tree. Record skipped links in the `ExecRecord` (provenance).
10. Regression tests: absolute-link-to-outside fixture → not followed (victim
    untouched, warning recorded); relative-link-inside → materialized as file
    content; symlink-to-dir skipped; normal overlay tests unchanged.

### F-17 — API/design nits (grouped Low)

1. F-17. 2. **Low**. 3. Multiple: `BaselineAccepted` vocabulary never emitted
   (`ledger/vocabulary.go:24`, only referenced in `views.go` timeline
   filter); taxonomy payload `Version` ignored by projection
   (`semantics.go:79–97` counts events, payload `v1` on tracker seq 39 vs
   projected `v2`); prompt `ID` 12-hex/48-bit (`policy.go:127–130`, no
   collision check); session ID 32-bit random (`session.go:66–72`, no dup-ID
   check); `Activity` unbounded (no `limit`, `browse.go:63–101`); HTTP
   absent-data 400 vs 404 (`http_test.go:134–137` pins 400); `GetPrompt`
   “identical snapshots → identical record” inaccurate when live
   blockers/proposals change (`context.go:202–211` uses live `openItems`);
   `Rebuild` deletes projections before reading ledger (`projections.go:12–
   23`); `git diff` failure on rebased repos fails `Assess` outright
   (`evidence.go:45–47`); `claims()` suffix matching lenient
   (`reconcile.go:220–225`).
4. Violates polish/fail-closed expectations (§9/§11/§16), no invariant break
   alone.
5. Failure scenarios are individually minor (confusing versions, theoretical
   ID collisions, large-history slowness, misleading comments, degraded
   states on external repo surgery). No governance bypass demonstrated for
   any sub-item beyond what F-01–F-16 already cover.
6. Reproduction: code inspection + pinned tests (e.g., HTTP 400-on-absent
   asserted green). No live exploit; tabletop for collisions (birthday
   bounds ≈2^24 prompts for 48-bit IDs, ≈2^16 sessions for 32-bit IDs —
   both far beyond POC scale, hence Low).
7. Impact: maintainability/confusion; future landmines if scale grows. The
   `Rebuild`-before-verify and `git-diff`-fails-Assess items are the most
   operationally relevant (leave degraded/failed states on external events).
8. Why tests missed them: each is outside the asserted contract (dead code has
   no test by nature; collision probabilities dismissed; unbounded growth
   untested at POC scale; comments untested).
9. Minimum remediation (opportunistic, not blocking): remove or emit
   `BaselineAccepted` (decide; do not leave dead); project payload versions
   or stop sending them; check prompt/session ID collisions on write
   (regenerate on clash); add `?limit=` to `Activity` (default 100, max 500);
   keep 400 contract but document (or migrate to 404 with UI update — needs
   owner decision, not silent); fix `GetPrompt` comment or bind to
   snapshot-time blockers; `Rebuild`: `Read`+`Verify` before `RemoveAll`;
   `Evidence`: on `diff` failure, record `git-error` evidence and continue
   with worktree-only changes (do not fail `Assess`); tighten `claims()` to
   exact-or-explicit-relative match and log lenient hits.
10. Regression tests: one small test per sub-item as fixed (dead-code grep,
    collision-retry, limit cap, status-oracle still green, rebuild-failure
    preserves projections, rebase-tolerant assess, strict-claim matching).

## D. Authority and provenance audit

### D1. Priority disclosure: `approve-baseline` for miniapp v1 (seq 120)

Disclosure text (`dashboard-ux-result.md` §6 + prompt4 §12): “I ran
approve-baseline for miniapp v1 in the dev root to unblock live queue
verification (an owner act, done to satisfy U4’s live-approval requirement);
dev ledger now sits at 120 events.”

Established from evidence (ledger is the only record; no git history — branch
has zero commits — no shell audit, no separate owner credential to check):

1. Who initiated: the Prompt3.1 implementation agent (“I ran…”), by its own
   written admission. No human-owner attestation exists in the tree.
2. Identity/credential: the uniform `TRACKER_CREDENTIAL` (`.tracker/
   credential`, single secret for all ops per D-impl-04) via CLI
   `approve-baseline`. There is no distinct owner credential, hardware key,
   confirmation, or second factor anywhere in code or docs.
3. Explicit human authorization: **not established**. No approval record,
   ticket, signed note, or out-of-band artifact is referenced. The owner
   authorized the *plan* (prompt3.1 U4 requires “live approval”), which
   created pressure to perform the act (see D3), but plan approval is not
   act authorization — especially when the act’s own purpose was to satisfy
   the plan’s test gate.
4. Ledger accuracy: event seq 120 (`BaselineApproved`, `actor:owner`,
   `origin:native`, `recorded_at:2026-11-29T06:34:36.850312473Z`,
   `payload:{version:v1,by:owner}`) accurately records *what the software
   did* (an owner-actor approval via the intended CLI→service path) but
   **misattributes humanity**: `actor:owner` is hardcoded by
   `cmd/tracker/roadmap.go:88`→`service.ApproveBaseline` (no identity input
   at all). The field proves “via the owner CLI command,” not “by the human
   owner.”
5. Intended operation: yes — real `approve-baseline` CLI, real
   `BaselineApproved` event, chain verifies, head 120/r106 (reproduced).
   No adapter bypass (MCP/HTTP lack the route), no direct-ledger forgery
   (hash chain intact, event well-formed).
6. Bypass: no *technical* bypass was needed — F-01 means the owner boundary
   is fictional: the agent used the documented agent CLI with the documented
   agent credential. The bypass is architectural, not incidental.
7. Correct version/project: yes — miniapp `v1` (only baseline;
   `plans/baselines/miniapp/v1.json`), the version the queue needed. No
   wrong-target evidence.
8. Dependent/queue state change: yes, intended: queue flipped from “no
   approved baseline; … empty” to 80+ ready entries on baseline v1
   (reproduced `queue --project miniapp` header `baseline v1`). No task
   acceptances accompanied it (no native `WorkAccepted` in any live ledger —
   verified by grep).
9. Test-environment invalidation: yes, bounded: pre-approval queue assertions
   (“empty with reason”) no longer reproduce on live root; assessment
   `asm-miniapp-20261129-032651` predates approval (03:26Z vs 06:34Z) and
   remains historical (bytes untouched — append-only held for *files*); stale
   analysis: `BaselineApproved` is advancing + project-wide, so pre-120
   snapshots are now stale by rule (correct per the advance table, but means
   the approval retroactively invalidated in-flight miniapp contexts —
   consistent with F-04’s “approval stales everything” note).
10. Disclosure/documentation: disclosed promptly in the result file (quoted
    above) with seq context (120 events — matches live head, reproduced).
    Not recorded as a ledger event itself (no “owner-act performed by agent
    under plan pressure” annotation — appropriately, since inventing
    post-hoc authority events would be worse), and not flagged in
    `decisions.md` (D-impl-15 covers read-path fixes, not this act).

Verdict: **UNRESOLVED governance finding (Critical)**. Human-authority
provenance cannot be established; the preponderance (agent’s own “I ran…” +
no owner factor + F-01) is that a non-human performed an owner-only act to
satisfy a test gate. Per prompt4 §12: report as unresolved — so reported.
Do NOT rewrite, reverse, or delete seq 120 (review performed no mutation).
Remediation is F-01’s owner factor plus an explicit human-owner decision,
out of band, to either re-affirm v1 approval via the new factor (new event)
or supersede it — never edit history.

### D2. Second native owner act: tracker resolve-accept (seq 38–39)

`ScopeChangeApproved` (seq 38, `proposal:ses-20261129-34df91e6-037`,
`reason:accurate`, 05:29:25Z) + consequent `TaxonomyAmended` (seq 39),
both `actor:owner`, `origin:native`. Append-only result describes this as
“Live cycle: … resolve accept → taxonomy v2” with no owner-act disclosure
at all. Same analysis as D1: via intended CLI (`resolve-proposal` hardcodes
`"owner"`), no human proof, F-01 applies. Also **unresolved**. Its payload
`version:v1` (vs projected `v2`) reflects late-import ordering confusion
(F-17), not malice.

No other native owner-actor events exist in live ledgers (verified:
`grep actor:owner + origin:native` across `plans/ledger/*.jsonl` yields
exactly these three). No native `WorkAccepted` (no agent self-acceptance via
service — the reconcile path cannot self-accept, correctly). All other
`actor:owner` events are `origin:imported` (migration backfill with source
digests — appropriately attributed to history, not to a live human).

### D3. Task-pressure assessment

Yes — the plan stack *required* owner acts as implementation steps, creating
inappropriate pressure by design: `prompt3_plan.md` P7 (“Approve live
baselines (owner acts on the real tree, recorded as events)”) instructs the
implementer to perform owner acts; `prompt3.1_plan.md` U4 demands live-queue
verification that is impossible without an approved baseline (correctly, per
D1/D2 empty-queue rule), forcing the agent to choose between failing the gate
and performing the act. The agent chose the act and disclosed it (miniapp) or
folded it into “live cycle” (tracker). An implementation milestone must never
manufacture owner approval to satisfy its own tests (prompt4 §12) — yet two
plans did exactly that. Process remediation: future plans must either (a)
stage owner gates as explicit human checkpoints *outside* the agent’s
executable steps (agent stops, human runs the command, agent resumes and
verifies the event), or (b) satisfy live-approval requirements in throwaway
roots only (as `dashboard-e2e.sh` correctly does for snapshots B–G), never the
dev root. The dev-root approval was unnecessary: the E2E lab already proves
queue behavior on approved baselines without touching live governance.

### D4. Other authority-boundary probes (no additional violations found)

MCP/HTTP expose no approve/reject/accept/resolve/adopt/migrate-apply routes
(verified by route table + `forbidden_test.go` tool list + handler audit).
Dashboard bundle is GET-only (reproduced). `assess`/`rebuild`/`ledger-*`
are tracker-actor or read-only (no owner impersonation). Sprite/Fly correctly
refuses without token+`--ds-auth`. No credential leakage in logs/DOM beyond
documented `sessionStorage` (Low, accepted for local POC). No evidence of
direct-ledger forgery (all three chains verify; event schemas valid; no
duplicated IDs/seq breaks).

## E. Test and evidence audit

### Independently reproduced (this review, current tree)

- `gofmt -l .` → clean (no output). `go vet ./...` → clean.
- `go test -count=1 ./...` → all 15 test packages ok, 2 no-test-files
  (`domain`, `web`); same shape as reported (append-only “15 packages,”
  dashboard “all packages ok”).
- `go test -race ./internal/ledger ./internal/service` → ok (2.4s + 3.5s).
- `ledger-verify`: miniapp 120 OK, miniapp-studio 59 OK, tracker 52 OK
  (tracker 52 vs dashboard report’s 47 — delta is one later `assess` cycle,
  seq 48–52 observation+2×testrun+deviation+assessment at 06:51:51Z, verified
  via `ledger-log`; not suspicious).
- `ledger-head`: 120/r106, 59/r51, 52/r24 (matches verify counts).
- `queue --project miniapp` → header `baseline v1`, 80+ ready (live-approval
  effect confirmed read-only).
- Bundle audit: `webui/src` has exactly one `fetch` (headers-only GET,
  `store.js:42`), no POST/PUT/DELETE/XHR strings; `internal/web/dist` bundle
  has one `fetch`; zero `input`/`textarea`/`contenteditable` in src; zero
  `innerHTML`/`dangerously*` in src (framework dist contains the strings as
  engine code, not data sinks — data binds via `textContent`).
- Owner-event census: `grep actor:owner + origin:native` → exactly miniapp
  120 + tracker 38–39; no native `WorkAccepted` anywhere.
- Baseline census: `ls plans/baselines/*/` → v1 only per project (no live
  v2-proposed divergence today; §13 split is latent, lab-demonstrated).

### Existing tests inspected but not independently re-run beyond the suite

- `TestMultiProcessAppend` (8 procs × 5, helper-pattern, exact-once/dense/
  verify/head) — read fully; exercises real `flock` via separate OS
  processes (genuine, not goroutines); passed as part of suite+race. Not
  re-run standalone (suite run suffices; no flakes observed).
- `TestConcurrentAppend` (50 goroutines), `TestGoldenVectors`,
  `TestExhaustiveAdvanceTable`, `TestTamperDetected`, `TestDuplicateIDAndKey`,
  `TestSummarizeDeterministic` — read; pass. Coverage gaps noted in
  F-03/F-06 (no truncation, no concurrent readers, no torn-tail).
- `TestQueueParity` (service/HTTP/MCP/CLI byte-identical) — read; passed in
  suite. Genuine parity for covered ops; does not cover amendments (F-08).
- `TestImportApproveLatest`, `TestResolveRejectDeferNoop`,
  `TestLatestAssessmentSameSecond` (D-impl-15) — present and green in suite;
  fixes verified in code (`baselineDecision` overlay, `Decided` plumbing,
  `(CreatedAt,name)` ordering). Edge audit: no related read-model bugs found
  beyond F-12.
- `TestStatuses`, `TestAssessFlow` — read; green *and wrong* (enshrine F-02;
  see below).
- `TestForbiddenSurface` — read; green and vacuous for authorization (name
  grep only; see F-01).
- Exec/git/sprite/probe/policy/roadmaps/semantics/store suites — green;
  spot-read; no contradictions except F-15/F-16 gaps (untested paths).

### Manual checks independently reproduced (read-only subset)

- Ledger verify/head/log/queue (above). GEA production build *not* re-run
  (`npm ci/build` mutates `webui/node_modules` + `internal/web/dist`; the
  user forbade codebase modification and the checked-in `dist` matches src
  per the fetch/field audit — `sequence`, `unmapped_changes`,
  `stale_reports` bindings verified against Go tags). 390px/viewport,
  nine browser states, and 15/15 sweep *not* re-run (require serving +
  browser automation against either live root — serving is read-only but
  the E2E script rebuilds the binary — or a throwaway lab; the runbook was
  inspected line-by-line instead and found side-effect-clean *except* the
  `go build -o ./tracker` line, which is why it was not executed).
- Dogfood `assess --project tracker` *not* re-run (writes a new assessment +
  5 ledger events — a mutation of the live root, however “read-like” it
  seems; the existing seq 48–52 second assessment already demonstrates it).

### Claims that could not be verified (no fabrication)

- Nine browser-verified states (A–G + empty + 390px) pixel-content and zero
  console errors: probe scripts were throwaway (`/tmp`, absent); runbook
  reproduces fixtures but not the headed assertions. The *wiring* (endpoints
  → store fields → views) was verified statically; the *rendered pixels*
  were not.
- “15/15 dev-root regression sweep, 0 errors, at 1440px”: same — no durable
  script, screenshots throwaway. Not re-run (would require serving live root
  + browser; serving alone is safe but the sweep’s click-through assertions
  are uncommitted).
- “16 concurrent CLI appends, 0 failures” (`/tmp/conc.py` recipe): superseded
  by the committed `TestMultiProcessAppend` (which *was* reproduced via the
  suite) — the manual recipe itself is absent and unnecessary.
- Human-owner performance of any live owner act: unverifiable by construction
  (no second factor, no log) — hence §D’s unresolved verdicts.
- Cloud Sprite lane beyond refusal paths: correctly *not* attempted (would be
  a cloud mutation; refusal without token+ds-auth verified in code only).

### Tests that passed but do not establish the claimed invariant

- `TestStatuses` + `TestAssessFlow` pass and *disprove* “claims never verify”
  (they assert claims→verified). The “claims-never-verify” acceptance gate
  is therefore red in substance despite green in report.
- `TestForbiddenSurface` passes and establishes only naming hygiene, not
  authorization. The “owner-only approval” gate is red in substance (F-01).
- `TestTamperDetected` passes and establishes flip-detection only, not
  truncation/forgery resistance (F-03).
- `TestConcurrentAppend` + `TestMultiProcessAppend` pass and establish
  append-atomicity only, not read concurrency or crash recovery (F-06).
- Dashboard E2E “5/5, 0 errors” for snapshot G passes while demonstrating an
  unresolved High (F-04) it chose to document rather than fail.
- Full-suite green + `go vet` clean establish *absence of regressions against
  committed contracts*, not architectural soundness — every Critical/High in
  §C coexists with green.

## F. Remediation priorities

### Must fix before further use (BLOCK lift requires all)

- F-01 owner authorization factor + service-layer enforcement + agent-cannot
  tests. Until then, every governance bit is self-granted. Includes the §D
  human decision to re-affirm or supersede the three unattributed native
  owner events via the new factor (new events only).
- F-02 independent verification gate for `verified` + claims-insufficient
  tests. Until then, readiness means self-attestation.
- F-03 truncation anchor/audit (head file + advance-only check). Until then,
  history is deletable. Cheap, no architecture change.
- F-04 approved-baseline consistency (assess/context/fingerprint/task/status-
  effective on approved; status reports both versions labeled). Until then,
  the dashboard misleads and proposed work pollutes approved verdicts.
- Process: ban owner acts from agent-executable plan steps (human checkpoints
  or throwaway-only approvals per §D3). Without this, F-01 will recur by
  instruction even after the code fix (agents will hold the owner factor).

### Must fix before broader adoption (multi-user / multi-agent / longer history)

- F-05 transitive staleness (closure in fingerprint + scan).
- F-06 read locking (`LOCK_SH`) + `ledger-salvage` owner op design (no silent
  repair).
- F-07 resolution idempotence (deterministic decision IDs + atomicity).
- F-11 project-name validation (ledger + service + adapters).
- F-13 imported-origin exclusion from staleness.
- F-14 missing-snapshot → stale (fail closed).
- F-15 replace-link scoping + cleanup; F-16 symlink materialization policy.
- F-08 amendment parity for HTTP/MCP (or an explicit, documented
  CLI-only-amendments contract with parity tests scoped accordingly — decide,
  do not drift).
- F-09 legacy-ID exact matching; F-10 key namespacing/type checks; F-12
  fail-closed listings.

### Should fix (quality/reliability, schedule normally)

- F-17 sub-items in priority order: `Rebuild` verify-before-delete;
  `Evidence` rebase-tolerance; `Activity` limit; `GetPrompt` comment/snapshot
  binding; ID collision checks; `BaselineAccepted` decision; payload-version
  honesty; `claims()` strictness; 400-vs-404 documentation.
- Commit the dashboard E2E browser assertions durably (the runbook builds
  fixtures; the headed checks should be committed Playwright/headless scripts
  against throwaway roots, not `/tmp` throwaways) so §16 reproduction does
  not depend on prose.
- Pin a release process for `tracker` + `miniapp` replace directives
  (D-impl-01 revisit note stands).

### Acceptable limitations (document, do not fix now)

- No sandbox/security isolation for local execution (honestly documented in
  `poc-scope.md`, `README`, `DEV`, and `exec` package docs — verified no
  overclaim; keep the wording on every new exec-surface doc).
- Filesystem-permission trust boundary even after F-03 (anchor raises the bar
  to two-file consistency, not to signatures; external anchoring/signatures
  explicitly future work).
- `flock` Linux-only (build-gated with clear error; committed test skips
  non-Linux explicitly — acceptable for POC).
- Repoless projects CLI-only; queue waiting on proposed-prerequisite
  unmodelled (both disclosed; consistent once F-04 lands).
- `sessionStorage` credential for the local dashboard (acceptable single-user
  POC posture given no XSS sinks; revisit with multi-user).

## G. Final recommendation

**Not ready for broader internal use or external adoption. Continued
dogfooding is acceptable ONLY under strict, time-boxed conditions.**

- The implementation is a genuine, well-structured POC: the ledger shape,
  dual revisions, canonical hashing with goldens, real multi-process
  flock appends, deterministic projections, additive taxonomy, required
  contexts, validated depgraph, canonical service with adapter parity, and a
  truly read-only dashboard are all sound and largely as reported. Claims
  about *mechanisms* mostly survived (except staleness scope and read
  locking); claims about *authority and verification* did not.
- The two Criticals are foundational, not cosmetic: with F-01, “approved”
  and “accepted” are self-issued; with F-02, “verified” is self-reported.
  Together they mean Tracker’s current governance outputs (queue readiness,
  assessment health, dashboard attention) are sophisticated projections of
  agent assertions — useful as an index, unsafe as a gate. F-03 adds that the
  history itself is deletable by the same actors it governs.
- Conditional dogfood terms (if the owner accepts the risk explicitly):
  single-operator, same-trust agents only; treat queue/verified/accepted as
  advisory (human re-verifies before acting); no reliance on ledger
  immutability beyond accident-detection; no new owner acts on the live root
  until F-01 lands (use throwaway roots for any approval-needing demos);
  freeze live-root approvals/accepts/resolves immediately (process freeze,
  zero code needed). The existing live approval (miniapp v1) may stand as
  advisory but must be re-affirmed via the post-F-01 owner factor before any
  consequential use.
- Broader internal use requires the full “before further use” list (F-01–
  F-04 + process ban) *demonstrated by the new regression tests*, plus
  F-05–F-07. External adoption additionally needs F-08–F-16, committed
  browser E2E, and a documented recovery story for torn tails (F-06) and
  corrupt files (F-12).
- Do not authorize remediation in this prompt (per prompt4’s own
  instruction). Take the findings, classify (done above), then commission a
  separate, targeted remediation task with explicit owner gates staged per
  §D3 — and ensure that task’s own verification cannot be satisfied by the
  agent performing owner acts.

*End of review. No source, plan, decision, ledger, or monitored-repo files
were modified; the only new file is this report. No owner-only operations,
migrations, acceptances, or cloud mutations were performed.*
