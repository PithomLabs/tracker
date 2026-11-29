# Implementation Decisions (append-only log)

## D-impl-01 — Framework via replace directive (E1)

`github.com/PithomLabs/miniapp` consumed through a `replace` to the local
checkout. Rationale: both repos move daily; avoids pseudo-version churn and
network fetch during POC. Revisit for any release: pin a pseudo-version.

## D-impl-02 — CLI shape (E1)

Subcommand-per-operation CLI on stdlib `flag`, one dispatch table in
`cmd/tracker`. Rationale: nine protocol rows map to explicit subcommands
(see `impl_plan.md`); no CLI framework dependency for the POC.

## D-impl-04 — Uniform credential auth (E2)

Every service operation verifies the local credential via
`Service.CheckCredential`. CLI passes `--credential`/TRACKER_CREDENTIAL;
MCP takes a credential arg per tool (framework convention); HTTP takes
`X-Tracker-Credential` or `?credential=`; the dashboard keeps it in
sessionStorage after one entry. Only `version` and `init` are exempt.

## D-impl-05 — Ordinary execution, honestly documented (E4)

Per poc-scope.md Delta 1: no sandbox, no isolation claims. The executor
provides authorization, pins, no-shell, timeouts, caps, sanitized env,
provenance, disposable clones, and a detection-only integrity check.

## D-impl-09 — Sprite backends (E10)

`LocalBackend` executes the real `sprite-run` handler in a temp dir
(proves the artifact executes). `FlyBackend` uses sprites-go v0.2.2
directly (Fly SDK, not Studio code — no Studio Go imports): create,
FsWriteControl transfer, CommandContext invoke, delete retire. Cloud
needs TRACKER_FLY_TOKEN + --ds-auth together or it refuses naming D-S.
Transfer includes only manifest + test bundle; invoke payload is the
sole remote input.

## D-impl-14 — Append-only governance implementation notes

Ledger: per-project JSONL with dual revisions (sequence + governance),
UUIDv4 native IDs, 128-bit deterministic import IDs (plan said 12 hex;
implemented per review Rec A — plan erratum), pinned canonical form with
golden tests, mutex+flock append, strict readers. Taxonomy projection is
additively ordered (imports landing after native amendments can't clobber
them — found live, tested). Report IDs embed ledger sequence
(`<session>-<NNN>`); migrated reports keep legacy IDs so old evidence refs
resolve. Snapshots are UUID files + ContextIssued events; fingerprints
exclude repo state by guardrail. Migration preserves original timestamps
and actors, mtime only where no timestamp exists, approvals only where
evidenced; sprite transcripts and release pointers skipped as operational.
Owner-only ops stay CLI-only (approve/reject/accept/adopt/resolve/
migrate); MCP/HTTP share the same service methods.

## D-impl-13 — Monitored repos are read-only by construction (isolation)

All repo interactions audited: git observers run read-only verbs with
`GIT_OPTIONAL_LOCKS=0` (the git package cannot write files); harvest and
probe only read; test commands execute in disposable copies
(`PrepareWorktree`: `--no-hardlinks` clone at pinned HEAD + worktree
overlay incl. untracked/deleted/renamed, plain-copy fallback excluding
`.git`), discarded after each run. A pre/post snapshot (HEAD, porcelain
status, index checksum, file manifest) is compared per run and recorded on
every exec record (`isolated`, `source_changed`); any delta is external by
construction. Sibling-relative go.mod replaces are symlinked back (read
use) so copied Go projects still resolve. Proven by hostile-payload tests
and live assessments with byte-identical trees.

## D-impl-12 — Probe drafts, never adopts (probe package)

`probe <folder>` detects git state, toolchain markers, and ranked Markdown
candidates (plans/ > docs/ > root; roadmap-named files first; skips
`.git`/`node_modules`/build dirs, depth 4, 2000-file cap) and writes
`plans/projects/<name>.draft.json`. Discovery/import ignore drafts;
`adopt-draft` validates and promotes, refusing to overwrite live manifests.
Suggested test commands carry `"suggested": true` and the executor refuses
them until the owner confirms. Verified live against the miniapp checkout
(git + go signals, roadmap top-ranked) and a non-git folder.

## D-impl-11 — GEA 1.5.x template constraints (UI fix)

Browser-verified rules for `webui/`: (1) never destructure in component
params or `.map()` callbacks — use `props` / indexed access (the compiler
silently drops destructured bindings); (2) root component is a class with
`template()`; (3) never name a `.map()` callback param `d`, `e`, or
`val` — the 1.5.0 plugin collides with compiler internals (`d` emits
invalid JS "Argument name clash"; `val` silently blanks the whole
component); (4) templates may only bind store paths — derived arrays/objects
must be computed into store fields (`projectRows`, `deviationRows`,
`titles`), never built as render-local plain values; (5) every
`key=` in a `.map()` must be a string — numeric keys silently drop the
row's bindings (whole rows render blank); prefix with a literal
(`'tl'+tl.sequence`); (6) a direct `{obj.prop}` interpolation must be
the SOLE child of its element — sharing an element with raw text or
sibling elements silently renders empty (wrap each in its own `<span>`);
ternary expressions appear exempt but wrapping them is harmless;
(7) a `.map()` callback's EVERY use must be renamed together — a partial
param rename throws `X is not defined` and blanks the whole app;
(8) never conditionally swap element types inside a mapped
row (`cond ? <a> : <span>`, or paired `{c && <a>}{!c && <span>}`)
— the 1.5.0 plugin blanks the whole component with a
`nodeValue` page error; gate in the click handler and the
`class` attribute instead (both proven patterns);
(9) verify every server field name against the live endpoint
(`/v1/timeline` items use `sequence`, not `seq`) — a wrong name renders
empty with no error, indistinguishable from a binding failure.

## D-impl-10 — GEA pins (E9)

@geajs/core 1.5.1, @geajs/vite-plugin 1.5.0, vite 8.4.0 (all exact).
The plugin's README claims a vite ^7 peer, but 1.5.0 requires ^8 —
resolved by installing vite 8, verified by a clean production build.

## D-impl-08 — Reconcile rules + explicit acceptance (E8)

Status per task: open scope proposal → deviation-review; else open blocker
→ blocked; else task-linked passing tests + (files or completion) with no
failures → verified; else files/completion → implemented-unverified; else
plan/progress/findings → in-progress; else not-started. Project-level
command runs are supporting evidence only (not attributable to tasks).
Observed-but-unclaimed files list as unmapped review items, never as creep.
`accepted_at` is set only via owner `accept-item`; agents cannot self-accept.
Blockers/proposals stay open once reported (no resolve op in POC).

## D-impl-07 — Manifest versions (E7)

`miniapp.json` v0.1.0 carries the three local tools. The Sprite tool
(`tracker.assess_bundle`) lands in v0.2.0 with E10, since registry
admission requires every manifest tool to have exactly one binding.
Release-envelope Manifest uses `contract.ProfileDigest` (canonical
struct); `tracker-release.json` uses file digests (exact bytes). Both
are digests; the purposes differ and are documented at each site.

## D-impl-06 — Prompt idempotency (E5)

`GetPrompt` returns the stored record when current inputs reproduce a known
body hash; repo drift naturally yields a new persisted prompt. Body bytes
never contain timestamps, so identical inputs hash identically.

## D-impl-03 — Filesystem store under plans/ (E1)

Runtime records live with planning records: `plans/projects/`,
`plans/baselines/`, `plans/prompts/`, `plans/policy/`, `plans/sessions/`,
`plans/assessments/`, `plans/records/`. Rationale: plan4 §9.5-6 (no
database); git-friendly audit trail. Consequence: `--root` locates the
tracker checkout; store refuses to operate outside it.

## D-impl-15 — Dashboard UX read-path fixes (U2–U4)

E2E verification of the prompt3.1 dashboard surfaced three read-path
defects, all fixed without touching the append-only write model:

(1) `ListBaselines` reported the manifest's import-time status, so an
approved baseline still listed as proposed; it now overlays the ledger
decision via `baselineDecision`, the same source `GetBaseline` uses.

(2) Reconcile counted decided (rejected/deferred) scope proposals as
open, so an owner decision never cleared deviation-review. `Inputs`
gains `Decided` (from the existing `decidedProposals` helper, the same
definition `openProposals` uses); decided proposals stay visible as
evidence but no longer force the verdict.

(3) Latest-assessment selection sorted filenames, but IDs carry only
second precision plus a random suffix, so same-second runs ordered
randomly and a stale assessment could pose as latest in
`GetAssessment`, `Status`, and context snapshots. All three now share
`latestAssessmentName`, ordered by (`CreatedAt`, name).

UI-side, the attention builder keys actionability off the approved
setup state rather than the newest baseline version, so a proposed
amendment reads as "awaiting owner review (queue runs on approved vX)"
instead of falsely claiming nothing is actionable. The assessment fetch
is skipped when `/v1/status` reports no assessment ID, since the
endpoint 400s on absent data by pinned contract and Chrome logs that
as a console error.

## D-impl-16 — POC remediation scope decisions (prompt5, hackathon scope)

Per explicit owner direction, prompt5.1 was implemented at POC scope,
not production-security scope. Fixed: F-01 via an interactive
human checkpoint (`internal/ownerauth`: TTY + typed fingerprint
confirmation; exact-op grants verified service-side) — a practice
control that stops non-interactive agents/scripts, documented as NOT
stopping malicious same-UID processes (hardware/OS-mediated presence
per prompt5.1 D1 stays deferred). F-02 via baseline-carried approved
validation coverage + worktree content digests + independent-only
verification (agent claims never verify; queue prerequisites require
verified + accepted). F-04 via approved-baseline consumers
everywhere + labeled approved/newest status + establishment events
excluded from staleness signals (observations/proposals never
invalidate; decisions/amendments/approvals do). F-05 via transitive
closure in fingerprints and scope sets (sorted, bounded at 1024,
explicit overflow error). Simplified to documented contracts: F-03
(hash-chain retained; same-UID truncation/forgery limitation stated
in code + README) and F-08 (structured amendments CLI-only by
pinned contract + test). Deferred with rationale: F-06–F-07,
F-09–F-17 except demo-affecting issues (none found); committed
browser E2E deferred in favor of throwaway probes + the committed
`poc-demo.sh`/`dashboard-e2e.sh` runbooks. Historical owner events
untouched; disposition procedure in
`plans/reviews/historical-owner-actions.md` awaits the human owner.

## D-impl-17 — Per-project backup and reset (maintenance)

`backup` (read-only, agent credential) archives one project's exact
state set plus a hash manifest; the credential is never included.
`reset` is owner-only (checkpoint + typed project name + typed
danger phrase when native owner history exists), writes a mandatory
backup first, holds the project ledger lock during deletion, and
leaves the sidecar `.lock` in place per the ledger's
created-once/never-deleted invariant. Both share
`ProjectStateFiles` so archived and deleted sets cannot disagree;
global dirs (contexts/prompts/sessions) filter by embedded project.
Restore stays manual tar extraction (future work, explicitly out).

## D-impl-18 — Structural/actionable roles + governed source updates (prompt7)

Roadmap items gain `role` (`task`/`section`, `- Role:` bullet
syntax); absent role on historical records means actionable,
preserving all legacy behavior. Assessment, queue, sessions,
contexts, task detail, and acceptance operate on actionable
items only; proposals may still target any item for governance
without yielding verdicts on structural nodes. Dependency and
coverage targets must be actionable (import + amendments).
`update-sources` is owner-gated (checkpoint + typed project
name), harvest-validated (allowlist, traversal, symlink
containment), event-first audited (`RoadmapSourceUpdated`,
non-advancing), atomically persisted, idempotent on retry,
serialized per project, with harvest/import refusing stale
manifests until recovery completes. CLI-only, like all owner
ops. `kind` semantics unchanged everywhere.
