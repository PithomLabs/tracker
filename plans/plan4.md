# Tracker — Implementation Roadmap v4 (Sprite lane + enforced isolation)

| Field | Value |
|---|---|
| Status | DRAFT v4 for Project Owner review — no implementation authorized |
| Source prompt | `plans/prompt.md` (PROMPT 001, in-repo) |
| Supersedes | `plans/plan3.md` (v3, two blockers remaining) |
| Review addressed | `plans/plan3_review.md` (Sprite-readiness + executor isolation) |
| Module | `github.com/PithomLabs/tracker` |
| Inspection date | 2026-11-29 (baseline re-verified same-day; §1 findings added) |

## 0. Amendment record (review response)

Narrow amendment per the review instruction: all accepted v3 decisions are
preserved (generic core, thin adapter, local-first persistence, `plans/`
discipline, external `tracker-release.json`, Framework/Studio contract
separation, CLI-canonical protocol, GEA dashboard, generic roadmap model,
independent evidence, human-approved baselines). Only the two blockers change.
The v3 local-target analysis stands with one correction in direction: D-X
(local Studio deployment target) stays deferred, and Sprite readiness is
restored as its own explicitly gated lane — not via a local target.

- **C-1 — Sprite deployment lane restored (was: excluded with cloud).**
  The requirement is local-first Tracker *plus* a separate POC proving Studio
  can deploy the Tracker Miniapp to Fly Sprites. v4 keeps the authoritative
  core fully local and adds a bounded Sprite lane: a Sprite-compatible
  manifest profile (`PlacementSprite` tool with a data-bundle-only input
  schema — no repo paths accepted), deployed through Studio's existing
  sprite lifecycle (`app.create` → `deploy.provision` → ready `https` URL),
  invoked once with explicit test data, then retired — every cloud step
  behind owner gate D-S. The Sprite never touches local repos or Tracker
  data; its only input is the invocation payload. Resolved in §1 (finding
  16), §3, §4, §9 (row 9), §10 (Phases 5, 8), §11, §13–§16.
- **C-2 — OS-enforced executor isolation (was: detection-only).**
  A disposable clone is a workspace, not a security boundary: same-machine
  repo code could write back to the monitored source, and the 6-point check
  only detects afterward. v4 runs every authorized command inside a Linux
  user+mount namespace sandbox (Go-native re-exec, verified working on this
  machine: kernel 6.14, `unshare -Urm` OK, no Docker present or required):
  monitored roots are hidden by overmount, the rest of the filesystem is
  remounted read-only, only the disposable clone and designated scratch are
  writable, network/pid isolation applied where available and recorded.
  Fail closed: probe failure, non-Linux, or root launcher disables command
  execution with a typed error (read-only observers keep working). Tests
  prove writes to source files and `.git` are *denied*, not merely detected;
  the 6-point proof is retained as defense-in-depth. Resolved in §1 (finding
  17), §7 (step 7), §10 (Phase 3), §11, §12, §16 (Q6).

## 1. Inspected baseline (what is true locally)

Re-verified this revision: Studio `main` @ `19cdea3`, clean; Framework `main` @
`f5525f7`, clean; tracker still not a git repo (plans only, no `go.mod`, no
code); no UR ratification (D-4 still OPEN). v1/v2/v3 findings stand, except
v3's "no provision, no cloud execution" scope line, which C-1 narrows to the
core (the Sprite lane is explicitly gated cloud). New findings:

16. **Studio's Sprite deployment path exists and is the correct vehicle.**
    `fly.SpriteAdapter` wraps `sprites-go` v0.2.2 (create/get by
    deterministic name, labels, region; handle ops for exec/filesystem/
    checkpoints; token from server-side secret state only —
    `fly/sprites.go`). `tools/build_provision.go` shows the established
    pattern: ensure/attach by stable name, token-only URL auth, embedded
    install bundle (no fetch at provision time, no drift), setup, service
    refresh, verify running, record sprite + URL. `server/deploy.go`
    provisions via the `deploy.provision` tool with async status polling;
    ready = recorded `https` URL per `apps.Deployment.Validate`. Framework
    side: `contract/tasks.go` carries `SpritePolicy`, `TaskAuthority`,
    `TaskRecord`/`TaskState`, and `deploy/targets.go` freezes the bounded
    `TaskRequest` (capped inputs, timeout, network policy). v4's lane uses
    exactly this machinery — no new target kind, no D-X.
17. **Unprivileged OS sandboxing works on this machine today.** Kernel
    `6.14.0-37-generic`; `unshare` present; `unshare -Urm true` succeeds;
    `user.max_user_namespaces=50809`; no Docker, no systemd-run. So the
    executor's enforcement layer is user+mount namespaces (Go-native re-exec,
    mounts via `golang.org/x/sys/unix` — already in Studio's module graph),
    with pid/network namespaces applied when available and recorded in
    provenance. No daemon, no root, no new third-party sandbox dependency
    (Landlock considered; rejected for POC to avoid a new dependency when
    namespaces suffice — §15 note).

Inspection boundary: v1–v3 boundaries plus `fly/sprites.go` head,
`tools/build_provision.go` head, `server/deploy.go` head, `contract/tasks.go`
sprite/task types, and the machine capability probe above. Full ADR texts and
`deploy/{machine,rest,sprite}/` remain sampled.

## 2. Product definition

Unchanged from v3 (approved, incl. I-1–I-6), with the C-1 lane made explicit:
Tracker is a generic, local-first engineering-governance service whose
authoritative core (state, roadmaps, plans, prompts, assessments, evidence,
repository observation, primary CLI/MCP/HTTP operation) runs locally — and
whose POC additionally proves, in a separately gated lane, that Miniapp
Studio can deploy the Tracker Miniapp to Fly Sprites. GEA stays the local
dashboard framework; Miniapp stays the application framework.

## 3. Scope and non-goals (C-1 lane added)

In scope for the POC: everything in v3 (local discovery, generic import,
versioned policy + persisted prompts, CLI-first protocol, evidence,
reconciliation, GEA dashboard, thin Miniapp boundary, dogfooding) **plus the
bounded Sprite lane (C-1)**: Sprite-compatible manifest profile + one
data-bundle-only Sprite tool (build, no cloud); one gated demo through
Studio's sprite lifecycle (provision → ready → single test invocation →
retire) behind owner gate D-S.

Out of scope (binding): v3 list kept, with the cloud line redrawn precisely —
excluded: standing cloud infrastructure; any Sprite access to local repos or
Tracker data (no tunnel, mount, sync, or ambient credential); unattended or
standing-authorization provisioning; GitHub API; Box; remote indexing; cloud
database for Tracker state. D-X (local Studio deployment target) stays
deferred as a different issue. No MiniappSpec change; no fake Deployment
records.

## 4. Architectural overview (C-1 lane added)

Generic core + thin adapter (unchanged), plus a data-diagrammed Sprite lane:

```
LOCAL (authoritative)                          CLOUD (gated demo only)
tracker service ──CLI/MCP/HTTP── agents        Studio ──deploy.provision──► Sprite
  │ observers ──► local repos (read-only)        Tracker Miniapp (PlacementSprite
  │ store ──► local plans/records                  tool, test-data payload only)
  │ GEA dashboard (localhost)                              │
  │                                                        │ result in response
  └─ NO edge: no tunnel/mount/sync/creds ──────────────────┘
```

Lane mechanics: `miniapp.json` gains a Sprite deployment profile alongside
the local one (same 8 frozen fields; per-tool placement selects the profile):
local tools stay `PlacementLocal`; one tool (e.g. `tracker.assess_bundle`)
is `PlacementSprite` with an input schema accepting ONLY a self-contained
data bundle (roadmap fragment + evidence bundle, size-capped) — repo paths
rejected at the schema boundary (tested). Studio flow: existing `app.create`
→ `deploy.provision` (sprite kind) → poll `deploy.status` → ready (`https`
URL recorded) → single invocation with explicit test payload → `retire`.
Sprite token handling stays entirely inside Studio server-side secret state
(per `fly/sprites.go`); Tracker never sees cloud credentials. Every cloud
step requires D-S authorization; provision and retire are paired in the same
authorization (no orphaned sprites by design; orphan reconcile by label as
backstop, §14 R-10).

Data-exchange rule (binding): the invocation payload is the ONLY input the
Sprite receives, and the invocation response its ONLY output. Anything else
— repository access, plan sync, follow-up queries against local data —
requires a separately designed, reviewed, and authorized connection that
does not exist in this POC.

## 5. Generic domain model

Unchanged from v3 (approved): ten generic entities; stable identity,
hierarchy, cross-refs, source doc + location, original terminology,
approval/amendment history, evidence refs, four-timestamp lifecycle;
byte-identical Markdown preservation; `TRK-` IDs with source-native aliases;
harvest + interpret import with human-approved baselines. Firewall note
stands. C-1 note: the Sprite tool's data-bundle input uses these same
generic types serialized — no new domain concepts.

## 6. Agent interaction and prompt governance

Unchanged from v3 (approved): versioned policy; persisted dynamic prompts
with ID/time/hash/refs; stale detection; nine-op CLI-canonical protocol;
env-carried credential with service-side enforcement; idempotency-keyed
reports; untrusted-content quoting with redaction.

## 7. Repository and evidence workflow (C-2 step 7 enforced)

v3 lifecycle with step 7 enforcement-corrected per C-2 (executor spec §12):

1. **Workspace discovery** — configured manifests; git state; doc inventory.
   Read-only; never pull/checkout/reset.
2. **Roadmap discovery/import** — harvest + interpret; versioned baselines;
   proposed ≠ approved.
3. **Task selection/context** — criteria, deps, decisions, repo state, scope.
4. **Prompt generation** — assemble, persist, then serve.
5. **Agent execution** — agent works normally; Tracker not in the loop.
6. **Bidirectional reporting** — correlated by session/task ID, never trusted.
7. **Independent evidence (C-2)** — read-only observers for git/files/docs;
   test/build outputs ONLY via the sandboxed executor: owner-authorized
   argv-exact commands, no shell, disposable clone, sanitized env, bounds,
   provenance — executed inside a user+mount namespace where monitored
   roots are hidden and the rest of the filesystem is read-only, so writes
   to source files and `.git` are *denied by the OS*; fail closed without
   isolation; 6-point proof retained as defense-in-depth. Discovered
   commands never execute.
8. **Reconciliation** — six-state status; no weighted percentages; unmapped
   code flagged for review.
9. **Dashboard** — evidence, freshness, gaps, blockers, deviations.
10. **Human continuation** — user + agent decide; Tracker never amends or
    authorizes scope.

## 8. GEA dashboard scope

Unchanged from v3 (approved): pinned GEA 1.5.1, Vite build, embedded `dist/`,
no CDN; Focus Console theme tokens; seven read-only views; honesty rules;
external `tracker-release.json` binding (envelope + `webDist`) verified by
`tracker verify-release`. C-1 note: the dashboard is the local Tracker
interface and is NOT bundled into the Sprite deployment artifact — the GEA
binding question for deployed frontends does not arise in this POC, per the
review's scoping.

## 9. Integration boundaries (C-1 row 9 added)

v3 rows 1–8 kept; row 1 wording updated for the restored lane; row 9 added.

| # | Question | Recommendation | Change vs v3 |
|---|---|---|---|
| 1 | Standalone vs Studio-integrated | Generic core + thin adapter; local demo (Validate → Register+envelope → `app.create`, status `none`) **plus gated Sprite lane** (provision → ready → test-invoke → retire, D-S). No local-Deployment claim; D-X stays deferred | Sprite lane restored |
| 2 | Serving the GEA frontend | `go:embed` + localhost; bytes bound via `tracker-release.json`. No change | None |
| 3 | Reusing contracts | Adapter imports `contract` (+ `registry`); core mirrors shape. No change | None |
| 4 | Repo paths/permissions | Explicit allowlist, read-only; guards. No change | None |
| 5 | Storage | Files under `plans/`; no database. No change | None |
| 6 | Database? | No. No change | None |
| 7 | Reuse CLIs? | No; own CLI, works with/without Studio. No change | None |
| 8 | Shared CLI/MCP auth | One service method per op. No change | None |
| 9 (C-1) | Sprite deployment artifact + data boundary | **Sprite profile in `miniapp.json` (8 frozen fields); one `PlacementSprite` tool with data-bundle-only input schema (repo paths rejected); deploy via existing sprite lifecycle; invocation payload is the sole Sprite input, response the sole output; credentials stay in Studio secret state; D-S gates every cloud step** | New lane |

GEA-vs-Miniapp boundary stands. Post-POC questions unchanged (graduation,
D-X) — the Sprite lane answers deployment *readiness*, not hosted operation.

## 10. Phased implementation plan (C-1/C-2 applied)

v3 sequencing kept; corrections only where a blocker lands.

**Phase 0 — Baseline (verify at kickoff).** Unchanged, plus record the
sandbox probe result (userns availability) in the baseline. Exit:
re-confirmed or amended with dated deltas.

**Phase 1 — Foundation.** v3 + **`tracker verify-release` scaffold** and
sandbox probe command (`tracker __sandbox-probe`, exercised by tests and
documented as the fail-closed gate). `miniapp.json` v0 keeps the 8 frozen
fields with `PlacementLocal` tools; Sprite profile lands in Phase 5 with
the tool it serves. Tests: v3 set (discovery, traversal refusal,
`contract.Validate()` pass, firewall). Exit: discover truthful; manifest
validates; probe result recorded.

**Phase 2 — Roadmap foundation.** Unchanged: generic types; harvest +
interpret; versioned baselines; UR (proposed) + G0 imports; self-roadmap =
§10 hereof. Tests: taxonomies; synthetic OKRs; traceability; banned-terms.
Exit: three projects, core concept-free.

**Phase 3 — Evidence collection (C-2: sandboxed executor).**
`internal/exec` = v3 controls (argv-exact authorization, pinned binaries, no
shell, disposable `--no-hardlinks` clone + detached SHA checkout, sanitized
env, bounds, provenance, 6-point proof) **executed inside a user+mount
namespace sandbox**: Go-native re-exec (`tracker __sandbox-init`) enters
`CLONE_NEWUSER|CLONE_NEWNS|CLONE_NEWPID` (+`CLONE_NEWNET` when available,
recorded in provenance), overmounts every allowlisted monitored root with an
empty dir (invisible), remounts the rest read-only, bind-mounts the clone
and designated scratch writable at fixed paths; launcher must be non-root
(refuse otherwise). Startup probe gates the executor: probe failure,
non-Linux, or missing namespace support disables command execution with a
typed `isolation-unavailable` error while read-only observers keep working.
Tests: v3 set (matrices, unauthorized-argv/discovered-command refusal,
timeout/truncation, env canary, 6-point proof) **plus denial proofs**: a
write attempt against a monitored worktree file fails; writes against
`.git/refs/`, `.git/index`, and `.git/objects/` fail; listing a monitored
root from inside the sandbox fails; disabling the provider yields the typed
refusal (fail-closed proof); the canary probe self-test passes. Exit:
`tracker evidence` with sandbox-attested provenance on all command items.

**Phase 4 — Policy and prompts.** Unchanged: versioned policy; assembler;
persisted prompts; stale detection. Tests: determinism; provenance;
stale-on-drift; injection quoting. Exit: traceable persisted prompt.

**Phase 5 — Agent protocol (C-1: Sprite artifact build, no cloud).** CLI,
credential auth, idempotency-keyed store, MCP adapter, HTTP contract; local
lifecycle demo (Validate → Register+envelope → `app.create`, status `none`);
**Sprite artifact**: `PlacementSprite` tool (e.g. `tracker.assess_bundle`)
with data-bundle-only input schema + Sprite deployment profile in
`miniapp.json` (still 8 frozen fields) + digest-pinned Sprite install
bundle. No provisioning in this phase by construction (no credentials, no
provision path invoked). Tests: v3 set (parity, edge cases, round-trip,
CLI-without-Studio, local transcript) **plus**: schema-rejection test (any
input containing repo paths/filesystem references is refused); profile test
(manifest validates with both placements; envelope binds the artifact).
Exit: bidirectional loop + local demo + buildable, validated Sprite
artifact with zero cloud calls.

**Phase 6 — Reconciliation.** Unchanged: mapping; evidence validation;
claim-vs-observed; six-state status; review queue; persisted assessments.
Tests: pos/neg matrices; necessary-work-not-creep; claim-alone-never-verified.
Exit: inspectable assessment of both real repos.

**Phase 7 — GEA dashboard.** Unchanged: scaffold; theme; seven views;
embed+serve; honesty badges; `dist/` into `tracker-release.json`;
`verify-release`. Tests: reproducible build; view↔API; no-mutation; binding.
Exit: real-data dashboard, zero fabricated content.

**Phase 8 — Dogfooding (C-1: gated Sprite demo).** v3 baselines, assessment,
real prompt, real agent task, one-level self-reconciliation, local demo
evidence — **plus work package 8-S (requires D-S authorization, paired
provision+retire): Studio `deploy.provision` (sprite) → poll `deploy.status`
→ ready (`https` URL) → single invocation of the Sprite tool with an
explicit size-capped test bundle → verify attested response → `retire` →
confirm destroy; full transcript (IDs, digests, timestamps, cost/region
labels) recorded as dogfood evidence.** If D-S is withheld, 8-S is skipped
and recorded as deferred — never simulated. Exit: full local lifecycle on
all three projects + (if authorized) a real Sprite provision/ready/invoke/
retire transcript, limitations documented.

**Phase 9 — Extensions (identify only).** v3 list kept (GitHub/CI metadata,
Box, adapters, collectors, scheduled assessments, history, durable
workflows, graduation, D-X) with two updates: container-enforcement
executor provider (Docker parity where daemons exist) and reference-clone
optimizations (each with its own integrity analysis). Not scheduled; each
needs its own owner decision. Exit: extension register, POC unmoved.

## 11. Acceptance matrix (C-1/C-2 rows added)

States P/I/V/A; no phase advances on code alone. v3 rows kept; new rows
marked.

| Req | Phase | Commanding evidence | Min |
|---|---|---|---|
| Workspace discovery | 1 | `tracker discover` vs §1 baseline | V |
| Roadmap import, generic | 2 | 3-taxonomy suite green | V |
| UR proposed-flagged | 2 | baseline PROPOSED + refs intact | V |
| Core/adapter firewall | 1–2 | core imports nothing Miniapp; scoped green | V |
| Manifest validates | 1 | `contract.Validate()` pass on 8-field manifest | V |
| Release binding | 1, 7 | `tracker-release.json` + `verify-release` green | V |
| Evidence read-only | 3 | sandbox denial proofs + `.git` identical after sweep | V |
| Sandboxed executor (C-2) | 3 | argv-auth + no-shell + clone + sanitized-env + bounds + provenance + namespace isolation + fail-closed + denial-proof suites | V |
| Policy versioned | 4 | history + hash chain | V |
| Prompt traceable | 4 | ID/time/hash/refs record before use | V |
| Bidirectional protocol | 5 | agent round-trip transcript, CLI↔MCP parity | V |
| CLI without Studio | 5 | full loop green, Studio unreachable | V |
| Local lifecycle demo | 5, 8 | validate/register/app-record(`none`) transcript; NO Deployment asserted | V |
| Sprite artifact (C-1) | 5 | `PlacementSprite` tool + profile validate; schema rejects repo paths; zero cloud calls in build | V |
| Sprite demo (C-1) | 8-S | D-S authorization + provision/ready/invoke/retire transcript + destroy confirm (or recorded deferral) | V |
| Failure handling | 5–6 | idempotency/stale/conflict/injection suites | V |
| Reconciliation 6-state | 6 | pos/neg matrices; claim-alone-never-verified | V |
| Dashboard read-only | 7 | reproducible build + view↔API + no-mutation + binding test | V |
| Self-monitoring | 8 | one-level rule honored | V |
| Full local demo | 8 | three-project assessment + agent task evidence | V |
| Owner acceptance | 8 | explicit sign-off per baseline | A |

## 12. Security and quality strategy (C-2 isolation specified)

v3 posture kept; executor gains an enforcement layer. Read-only observers;
allowlisted paths with symlink/traversal rejection; env-carried credentials
with redaction; untrusted-doc quoting + injection tests; local auth with
task-scoped identity; hash-chained records; no self-approval, autonomous
edits, commits/pushes, cloud mutations (outside gated 8-S), or production
credentials. Dashboard read-only.

**Sandboxed executor** (`internal/exec`):

1. **Explicit authorization.** Owner-authorized argv-exact records (purpose,
   scope, review/expiry); unknown argv refused.
2. **No shell, pinned binaries.** `exec.CommandContext`, argv only; binary
   SHA-256-pinned at startup.
3. **Disposable clone per run.** `git clone --no-hardlinks` + detached SHA
   checkout under Tracker-owned scratch; run; discard.
4. **Sanitized environment.** Allowlist-built, never inherited; secrets never
   passed (canary-tested); `GOCACHE`/`GOTMPDIR` to scratch;
   `-mod=readonly`, `GOPROXY=off`, `CGO_ENABLED=0`.
5. **Bounded execution.** Per-command timeout (default 10 min), stream caps
   with recorded truncation, fail-closed.
6. **Discovered commands never run.** Proposal only (refusal test pins this).
7. **Namespace isolation (C-2, the enforcement).** Re-exec into
   user+mount+pid namespaces (+net when available, recorded): monitored
   roots overmounted invisible, everything else read-only, clone + scratch
   writable at fixed paths. Non-root launcher required. Mounts via
   `golang.org/x/sys/unix`; no new third-party sandbox dependency.
8. **Fail-closed probe (C-2).** Startup canary (`tracker __sandbox-probe`)
   verifies the boundary holds (write attempt inside probe ns is denied);
   probe failure, non-Linux, or missing namespace support disables command
   execution with typed `isolation-unavailable` — read-only observers keep
   working, and no silent unisolated fallback exists.
9. **Provenance per run.** argv, binary hash, base SHA, clone path, env keys,
   namespace set applied, exit code, output hash, timestamps.
10. **Integrity proof as defense-in-depth.** The v3 6-point pre/post check is
    retained as a detection backstop and evidence-integrity record — it is
    explicitly NOT the enforcement claim.

Honest limitation: enforcement is Linux user+mount namespaces (verified on
this machine; kernel 6.14, unprivileged userns enabled); other platforms
disable command execution pending an equivalent provider (§15: container
parity). Threat model closed: repo-controlled code writing back to monitored
sources or escaping the execution copy via the filesystem. Out of scope:
kernel exploits, side channels, malicious authorized binaries (pins +
owner review cover intent, not compiler-level supply chain).

Quality: v3 suites kept plus schema-rejection, profile, denial-proof,
fail-closed, probe self-test, and (gated) Sprite transcript suites.
Conventions mirrored (`gofmt`/`go vet`, race `go test`, Taskfile commands,
evidence gate docs). Every gate records PASS with evidence.

## 13. Dogfooding strategy

v3 strategy kept; Sprite demo appended per C-1. Framework v0 vs `f5525f7`;
Studio v0 PROPOSED vs `19cdea3`; Tracker baseline = §10 hereof from Phase 8.
Local demo = `tracker assess` × 3 + agent task + validate/register/app-record
transcript + release binding + `verify-release`. Gated demo 8-S (D-S only) =
provision/ready/invoke/retire transcript with destroy confirm, or a recorded
deferral. Gaps render as gaps; withheld gates render as withheld, never as
silent skips.

## 14. Risks and unresolved decisions

v3 R-1–R-9 kept; R-10/R-11 added; D-A3 superseded by D-A4; D-S added.

| ID | Risk / question | Mitigation / recommendation | Owner gate? |
|---|---|---|---|
| R-1 | UR PROPOSAL; baseline floats | v0 flagged + hashed; re-harvest on amendment | Acknowledge |
| R-2 | HEADs move daily | Re-verification; SHA pins; stale detection | No |
| R-3 | First GEA app; API churn | Pin 1.5.1; conventional UI; isolate `webui/` | No |
| R-4 | Interpretation needs judgment | Human-approved baselines; harvest raw truth | Per-project approval |
| R-5 | Reconciliation false positives | Review-queue semantics; tune in Phase 8 | No |
| R-6 | Scope creep into platform | §9 firewall; graduation §15-gated | Yes if proposed |
| R-7 | Adapter creeps into core | One-way dependency + firewall test from Phase 1 | No (mechanical) |
| R-8 | Exec escape beyond namespace boundary | Executor §12 + honest limitation; container §15 | Accept threat model at D-A4 |
| R-9 | Two-spec confusion regression | Contract-evidence rule; NO-Deployment assertion test | No (mechanical) |
| R-10 (C-1) | Sprite orphan/cost on failed demo | Paired provision+retire authorization; deterministic labels for orphan reconcile; single short-lived demo; cost/region labels recorded | Covered by D-S |
| R-11 (C-2) | Namespace sandbox unavailable (non-Linux, locked-down kernel, root launcher refused) | Fail closed with typed error; read-only observers unaffected; container provider §15 | No (mechanical) |
| D-A4 | Approve this v4 roadmap + POC boundary (§3) | Recommend approve; resolves both v3 blockers per review terms | **Yes — this review** |
| D-B | Project manifests (allowlisted paths) | Approve at Phase 1 with exact paths | Yes at Phase 1 |
| D-C | Baseline v0 approvals | Approve each at Phase 8 dogfood start | Yes at Phase 8 |
| D-D | Studio-hosted graduation | Defer; decide on POC evidence | Later |
| D-X | Studio local deployment target | Deferred different issue; not in POC | Separate decision |
| D-S (C-1) | Authorize Sprite demo 8-S (paired provision+retire, test-data-only invocation) | Recommend authorize at Phase 8 with explicit region/cost bounds shown | Yes at Phase 8 |

## 15. Post-POC roadmap

v3 line kept: local core authoritative; Sprite lane proves readiness without
hosted operation. Ordered extensions: (1) GitHub API/CI metadata
(corroborating only); (2) Studio-hosted graduation; (3) Box/document
connectors; (4) scheduled assessments + history; (5) richer collectors;
(6) more agent adapters; (7) durable governance workflows (workload
decisions each); (8) container/namespace executor providers (Docker parity,
reference-clone optimizations with integrity analyses, Landlock evaluation);
(9) D-X local deployment target (cross-repo, separately authorized). §3
non-goals stay non-goals until individually approved.

## 16. Final quality test (prompt §16, v4-confirmed)

All twelve answers stand; C-1/C-2 deltas noted:

1. **Alien taxonomy? Yes** — §5 unchanged; firewall test proves independence.
2. **Complex roadmap preserved? Yes** — §5 preservation rules unchanged.
3. **All artifacts under `plans/`? Yes** — planning records under `plans/`;
   `miniapp.json` + `tracker-release.json` are root product artifacts.
4. **Dynamic versioned traceable prompt? Yes** — §6 unchanged.
5. **Agent reports back? Yes** — §6 protocol unchanged.
6. **Independent verification? Yes** — OS-enforced sandbox with denial
   proofs, not detection alone (C-2).
7. **Deviations without false creep? Yes** — §7 step 8 unchanged.
8. **User inspection without chat? Yes** — §8 behavior unchanged.
9. **GEA carries Studio visuals? Yes** — binding unchanged; dashboard stays
   local, out of the Sprite artifact (C-1 scoping).
10. **Self-monitoring without infinite loop? Yes** — one-level rule unchanged.
11. **Local-first POC? Yes** — core fully local; Sprite lane is a separately
    gated readiness proof using test data only (C-1).
12. **First slice without waiting? Yes** — Phases 1–3 precede baseline
    approval; Sprite artifact builds with zero cloud calls in Phase 5.

## 17. Sources

No new external claims in v4; v1 §17 (GEA repo, GEA `package.json`, jsdelivr
`@geajs/core` 1.5.1) still covers every external name. C-1/C-2 claims trace
to local files and the machine probe in §1 (findings 16–17), 2026-11-29:
`fly/sprites.go` (SpriteAdapter, sprites-go v0.2.2), `fly/lifecycle.go`
(surface), `tools/build_provision.go` (provision pattern),
`server/deploy.go` (provision/status flow), `contract/tasks.go`
(SpritePolicy/TaskAuthority/TaskRecord), `deploy/targets.go` (TaskRequest),
`apps/lifecycle.go` (ready = https URL), kernel `6.14.0-37-generic`,
`unshare -Urm` success, `user.max_user_namespaces=50809`, Docker absent.

---
*Review handoff: this file narrowly addresses both `plan3_review.md`
blockers and supersedes `plan3.md`. Nothing outside `plans/plan4.md` was
created or modified; both monitored repos untouched; no code, commits, or
cloud actions taken. Awaiting owner review and next instruction.*
