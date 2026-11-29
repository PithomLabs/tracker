# Prompt5.1 remediation plan (consolidated per prompt5_review)

Supersedes `plans/prompt5_plan.md` on exactly the three points the
review rejected; keeps its WP0–WP10 structure and sequencing per the
review's instruction. Primary specification remains
`plans/prompt4_review.md` (BLOCK); mission brief `plans/prompt5.md`;
POC-scope honesty per `plans/plan4_review.md`. Do not start
implementation until the owner approves this consolidation.

## 0. Precedence, safety, phases (unchanged)

Prompt5 §2 restrictions override everything, then the review's
per-finding remediations, then this plan. No WP performs, or
requires performing, any owner operation on the live development
root or monitored repositories; approval-dependent verification
uses throwaway roots plus test-only grants (D6). WP0 records live
heads read-only; WP10 re-checks heads and greps for new native
owner-actor events — any delta fails the milestone. P0 gate:
BLOCK lifts only when WP1–WP4 all demonstrate green. WPs run in
listed order; each starts only on a green tree.

## D. Binding design decisions

**D1 (AMENDED per review §1) — Owner authority is a human-presence
signature over the exact operation fingerprint, never a TTY check
or a same-readable file.** The prompt5_plan ceremony/MAC/`0600`
design is withdrawn as the authority boundary: same-uid agents
read 0600 files, and TTY presence does not prove humanity (a
pty-driving agent automates confirmation), so shipping it would
repeat F-01 cosmetically. New rule:

- Authority = digital signature over the exact operation
  fingerprint (op, project, target IDs/versions, params hash,
  root ID) verified offline against an owner PUBLIC key
  registered in the root by interactive `tracker owner-init`.
  No secret in the repo, agent env, prompts, argv, or logs —
  the repo holds only the pubkey.
- Key custody tiers, strongest first: Tier 1, hardware-backed
  signer (FIDO2 sk-ssh key or token-held key; touch/user-presence
  per signature — a software agent cannot fabricate the touch).
  Tier 2, OS-mediated user presence (passphrase-held key with
  per-use confirmation such as `ssh-add -c`, or equivalent
  confirmation agent). Tier 3 (only where 1–2 are unavailable),
  genuinely separate OS identity for agent processes with the
  signing capability unreadable to that identity — a deployment
  contract recorded in root config and enforced by uid checks at
  grant-mint time, never assumed. The old interactive ceremony
  survives at most as a UX confirmation echo, never as proof.
- Grants are replay-harmless by construction, not by nonce
  state: each grant binds exactly one target, and every
  privileged target carries an already-decided guard
  (approve/reject/accept/resolve are once-per-target), so a
  replayed grant re-asserts an identical, already-settled fact.
- Threat model (stated, not implied): stops unattended same-uid
  agents (no touch, no passphrase, no confirmation click, or
  wrong uid). Does NOT stop: an owner who leaves an unlocked
  no-confirmation agent or a present token unattended; a
  compromised owner workstation; coercion. Those are documented
  residuals, out of scope. MCP/HTTP gain no owner routes.

**D2 (AMENDED per review §2) — Validation coverage is versioned,
owner-approved governance configuration carried by the baseline,
and execution identity is a worktree content digest.**

- Coverage mappings live in the BASELINE artifact (new
  `validation_coverage` field on `RoadmapBaseline`), not the
  project manifest: they are versioned per baseline, approved
  via baseline approval, changed only via a new `coverage`
  structured-amendment kind + owner resolution accept, and
  represented in history through the resulting amendment/
  approval events. Agent manifest edits cannot touch coverage;
  manifests are not authoritative for it. Baseline import seeds
  empty coverage (safe default: nothing verified until the
  owner approves coverage).
- Context snapshots and fingerprints bind the approved coverage
  version (coverage content digest recorded alongside the
  baseline version); coverage changes therefore stale exactly
  the affected contexts through the normal rule.
- Project-wide `*` coverage is permitted only as an explicit
  baseline value, i.e. it requires the same owner approval as
  any baseline content — never a silent default, never an
  agent-settable flag.
- `ExecRecord` gains `worktree_digest`: a content hash over the
  actual effective execution copy (sorted paths + bytes,
  computed AFTER overlay under the F-16 symlink policy, so
  dirty/untracked/deleted/renamed content is covered). HEAD
  shas are recorded as additional provenance, never as sole
  identity. The verified rule (WP2) matches evidence to the
  digest of the work being assessed.

**D3 (AMENDED per review §3) — No automatic trust for unanchored
suffixes; explicit owner-authorized recovery only.** The
auto-advance-on-valid-extension rule is withdrawn: a crash after
append and a forged hash-valid append are indistinguishable by
hashes, so auto-advance could legitimize a fabricated owner
event. New rule:

- `Verify` fails closed on ANY anchor/ledger divergence: ledger
  shorter than anchor, head-hash mismatch, missing/corrupt
  anchor, AND ledger longer than anchor with an unanchored
  suffix — even when the suffix is internally hash-valid.
- Recovery is always explicit via owner-authorized
  `ledger-recover` (D1 grant; shared procedure with the F-06
  torn-tail salvage path): it classifies each unanchored event
  (corroborated crash residue vs uncorroborated content,
  governance-advancing/owner-actor vs non-governance),
  preserves original bytes, and records a decision event with
  the suffix digest + classification. Corroborated non-governance
  crash residue may be anchor-accepted with the decision on
  record; uncorroborated or owner-actor/governance content is
  quarantined (F-06 segmented continuation), never legitimized
  by anchoring. Bootstrap (no anchor + empty ledger) stays the
  only silent-create case.
- Regression test added: unauthorized hash-valid appended owner
  event → verify fails, recovery refuses to legitimize, bytes
  preserved.

**D4 — Approved baseline is the operational baseline
(unchanged).** Assess, context, fingerprint, stale detection,
task detail, queue, status-effective-version resolve approved;
`Status` exposes `approved_baseline`, `newest_baseline`,
`newest_status`; proposed baselines never stale approved
contexts; dashboard shows approved prominently + newest-proposed
distinctly.

**D5 — Browser E2E: committed Python Playwright suite, no new Go
deps (unchanged).** `browser/e2e/` pinned requirements,
throwaway-root fixtures, per-state service-vs-DOM agreement,
read-only DOM, state + viewport matrix, console/page-error
gates, committed screenshots, cleanup guarantees.

**D6 — Test-only grants are build-tag-gated (amended
mechanism, same guarantee).** Test minting lives behind
`//go:build tracker_test` and now exercises the REAL D1 path:
a test keypair registered in the throwaway root's config, real
sign/verify code, test-only key. Hidden `owner-test-grant`
exists only in tag-built binaries for lab/harness approvals.
Negative CLI tests run the normally built binary; no env-var
backdoor.

## WP0 — Phase 0 safety and baseline (unchanged)

Record read-only: `ledger-head` + `ledger-verify` for all live
projects; `git status`; native `actor:owner` census (expect
exactly miniapp seq 120, tracker seq 38–39). Establish the
throwaway-root test convention (mktemp root, `init`, test
credential; helpers fail any test touching the dev root path).
Confirm no committed script mutates the dev root.
Exit: heads recorded for the appendix; suite green.

## WP1 — P0.1 F-01 owner authorization (AMENDED per D1)

New `internal/ownerauth`: owner pubkey registration + tier
record in root config (`owner-init`, interactive); operation
fingerprint canonicalization; signature mint (owner side, via
hardware/OS-mediated signer) and offline verify; tag-gated
test mint (D6). Service: `ApproveBaseline`/`RejectBaseline`
(`baseline.go:202–227`), `AcceptItem` (`assess.go:234`),
`AdoptDraft` (`probe.go:36`), `ResolveProposal`
(`resolve.go:79`, replacing the `actor` string check), and
`MigrateLedger` apply (`migrate.go:36`) require a verified
grant covering the exact op; CLI threads grants via file/stdin,
never argv; `forbidden_test.go` upgraded to attempted-call
assertions; MCP/HTTP gain no owner routes. Red-first:
agent-credential owner ops fail; direct service calls without a
grant fail; `actor="owner"` strings confer nothing; grant for
op A rejected for op B; tampered fingerprint and unregistered
key rejected; secrets absent from argv/logs/reports/context.
Exit: prompt5 §3 tests green plus the grant-scoping cases;
successor decision appended; D1 threat model documented.

## WP2 — P0.2 F-02 independent verification (AMENDED per D2)

`ExecRecord` + `RunTestCommands` (`evidence.go:61–116`):
`worktree_digest` over the effective copy, HEAD shas,
executor identity, timestamp. `RoadmapBaseline` gains
`validation_coverage`; new `coverage` amendment kind;
import seeds empty coverage. `reconcile.Inputs` gains
`Independent`; `verdict` (`reconcile.go:100–157`) applies:
required files/observed evidence present, ≥1 passing
independent run covering the task under APPROVED coverage,
zero failing covering runs, evidence matching the assessed
digest, scope/context constraints satisfied — else
`implemented-unverified` with the exact gap. Fingerprints bind
the coverage digest. Queue prerequisites rest on sound
`verified` (extend queue tests). Rewrite `TestStatuses` item D
and `TestAssessFlow` as an explicit contract change.
Red-first: claims-only → verified on the unpatched tree, then
all eight prompt5 §3 cases green.
Exit: no covering independent pass ⇒ never verified; `*`
exists only via owner-approved baseline content.

## WP3 — P0.3 ledger head anchor (AMENDED per D3)

Anchor read/write under the append flock
(`ledger.go:107–113`), fsync discipline, `Verify` checks
(`ledger.go:220–255`) failing closed on shorter / mismatch /
missing-corrupt / unanchored-suffix; anchor-aware `Head`;
owner-authorized `ledger-recover` implementing the D3
procedure (classify, preserve bytes, decision event,
anchor-accept only corroborated non-governance residue,
quarantine otherwise). CLI surfaces failures naming seq
ranges. Red-first on throwaway copies: truncation verifies OK
today; post-fix all six prompt5 §3 tests green plus the new
unauthorized-hash-valid-append test (verify fails, recovery
refuses to legitimize, bytes preserved).
Exit: threat model (two-file bar, not crypto immutability)
documented; tamper/flock/multi-process tests still green.

## WP4 — P0.4 approved-baseline consistency (unchanged)

Switch operational consumers (`assess.go:73,235`,
`context.go:40`, `stale.go:59`, `views.go:46,96`,
`evidence.go:25`, `session.go:43`, `resolve.go:231` — audit
each; proposal-versioning paths keep newest semantics where
genuine) to approved; `Status` gains the three labeled
fields; dashboard gov line + attention updated. Red-first
v1-approved/v2-proposed fixture; post-fix matrix asserts all
consumers on v1, v2 visible-as-proposed, v1 contexts
un-staled; approve v2 via D6 test grant, assert joint
transition + staling.
Exit: prompt5 §3 matrix green; snapshot-G equivalent
re-verified consistent.

## WP5 — Historical owner-action review (unchanged in scope)

After WP1 defines the mechanism: `plans/reviews/` review of
miniapp seq 120 and tracker seq 38–39 (effects, projections,
provenance gap, label explanation) plus the safe owner-only
reaffirm/supersede procedure via D1 signatures (new events
referencing historical IDs). No ratification created, no
disposition chosen, no live mutation.
Exit: document complete; live heads unchanged from WP0.

## WP6 — Phase 2 P1 reliability (F-06 shares the D3 procedure)

- F-05: `depgraph.Transitive` (`depgraph.go:74`) into
  fingerprint `Deps` (`fingerprint.go:51–60`) and scope sets
  (`decisionsFor` 88–113, `govChangedSince` `stale.go:84–99`);
  sorted, bounded with explicit overflow error. Tests: A→B→C
  tail amend stales A + B, unrelated clean; diamond; 10-deep
  perf sanity.
- F-06: shared flock (`LOCK_SH`) in `Read`
  (`ledger.go:172`) covering Verify/Head/Summarize; deadlock
  audit; torn tail → explicit recovery-required error, append
  refuses. Recovery reuses the WP3 `ledger-recover` procedure
  and D1 grant (one procedure, two entry conditions: torn tail
  vs unanchored suffix); damaged bytes preserved as evidence;
  seq range + digest + decision recorded; no silent truncate.
  Tests per prompt5 §5 incl. append+verify stress; existing
  multi-process suite stays green.
- F-07: deterministic decision IDs
  (`DeterministicID("decision", project, proposalID)`,
  `envelope.go:51`) collapsing concurrent resolves to
  `ErrDuplicate` with the original receipt; per-project mutex
  over check-apply-materialize; legacy duplicates pinned
  first-wins (documented). Tests: double-accept,
  accept-vs-reject, same-key retry, interruption + recovery,
  exactly-once amendment.
- F-11: central `validProject`
  (`^[A-Za-z0-9][A-Za-z0-9._-]{0,64}$`) in `ledger.Open`
  (`ledger.go:72`) + `ledgerFor` + HTTP/MCP/CLI flags;
  `Timeline` gains `GetProject` gating. Layer + traversal
  tests.
- F-13: exclude `origin:imported` establishment from
  `decisionsFor` + `govChangedSince`; genuine effective-state
  changes stay explicit via fingerprint comparison. Tests:
  late top-up stales nothing; native amend stales; mixed
  ordering deterministic.
- F-14: `stale.go:38–44` split — empty ID stays
  `context_unknown`; non-empty missing file → stale;
  optional `ContextIssued` cross-check. Tests: deleted
  snapshot stales and cannot resurrect verified; restore
  recomputes deterministically.
Exit: every prompt5 §5 test green; race suite extended where
concurrency is implicated.

## WP7 — Phase 3 P2 operational correctness (unchanged)

F-08 `amendment` passthrough in `handleScope` (`http.go:156`)
+ `scopeArgs`/`ToolProposeScope` (`mcp.go:71,156`) with
identical cross-transport errors; F-09 `findProposal`
shape-gated seq fast-path + exact-ID matching; F-10
type-filtered `findByKey` + `EventType`-verifying
`sessionFromEvent` + explicit cross-type conflict; F-12
fail-closed `ListBaselines`/`ListPrompts` with contextual
errors surfaced by the dashboard; F-15 per-run
`linkReplaces` scoping + full cleanup; F-16 `copyFile`
symlink materialization policy with provenance-recorded
skips (also feeds the D2 worktree digest: digest what
executed). CLI-only deliberate gaps pinned as contract.
Exit: prompt5 §6 tests green; parity extended; no
live-root or monitored-repo writes.

## WP8 — Phase 4 P3 F-17 sub-items (unchanged)

Review priority order, code change + test each: `Rebuild`
verify-before-delete; `Evidence` rebase-tolerance;
`Activity ?limit=` (100/500); ID collision regenerate;
`GetPrompt` accuracy; `BaselineAccepted` decision;
payload-version honesty; `claims()` strictness; 400-vs-404
documentation (contract unchanged absent explicit owner
decision). Evidence for inapplicable items, not silence.
Exit: each fixed+tested or dispositioned.

## WP9 — Durable browser E2E (lab approvals via D6)

Committed `browser/e2e/` per D5: pinned requirements,
throwaway-root fixtures, lab approvals through D6 test
keypairs (same sign/verify path, test-only key; never live,
never real owner ops), service-vs-DOM agreement per state,
distinctness, read-only DOM, state + viewport matrix,
console/page-error gates, committed screenshots, cleanup +
no-live-binary-overwrite guarantees, dependency preflight.
Exit: green from a clean checkout (modulo documented
system-Chrome requirement); §8 checklist mapped.

## WP10 — Phase 5 final verification + report (unchanged)

Full prompt5 §11 battery; live heads match WP0 + zero new
native owner events; final diff inspection;
`plans/execution/prompt5-remediation-result.md` per §14 (12
sections, every finding dispositioned, readiness
recommendation); §13 decisions appended.
Exit: evidenced BLOCK recommendation; report complete; tree
uncommitted.

## R. Risks, non-goals, open questions

Risks: (1) Hardware/confirmation signer availability varies
by owner machine — Tier 2/3 fallbacks exist, but each
downgrade must be recorded with its narrowed threat model,
never silently. (2) Baseline-carried coverage changes the
baseline artifact — import seeds empty coverage (safe
default: unverified until approved), amendments use the new
`coverage` kind; no silent migration of meaning. (3) F-02
test rewrites are contract changes — recorded as such.
(4) Owner-ceremony friction is inherent to the property.
Non-goals: prompt5 §9 prohibitions; no live ratification
(human checkpoint); no cloud. Open questions: none blocking.
The three review amendments are resolved above; any
implementation-time safety blocker follows prompt5 §10
(document the smallest required decision, never weaken the
invariant).

