# Tracker — Implementation Roadmap v3 (narrow A/B/C amendment)

| Field | Value |
|---|---|
| Status | DRAFT v3 for Project Owner review — no implementation authorized |
| Source prompt | `plans/prompt.md` (PROMPT 001, in-repo) |
| Supersedes | `plans/plan2.md` (v2, AMEND on three points) |
| Review addressed | `plans/plan2_review.md` (Blockers A, B, C only) |
| Module | `github.com/PithomLabs/tracker` |
| Inspection date | 2026-11-29 (baseline re-verified same-day; §1 findings added) |

## 0. Amendment record (review response)

Per the review instruction this is a narrowly scoped amendment, not a rewrite:
all accepted v2 decisions (generic architecture, prompt governance, agent
protocol, roadmap model, dashboard direction, hardened-execution principles,
dogfooding) are preserved. Only the three blockers change:

- **B-A — External GEA artifact binding (was: manifest property).**
  Verified: `MiniappManifest` carries exactly 8 fields (id, version,
  description, examples, tools, deployment, dependencies, compatibility) with
  no frontend/UI slot, and ADR-009 A4 binds only deployment profiles and
  policy inputs. v3 keeps MiniappSpec byte-untouched and defines a
  Tracker-owned external binding, `tracker-release.json`, that carries the
  framework `ReleaseEnvelope` (manifest/build/artifact digests) plus a
  `webDist` digest for the GEA `dist/`, verified by recomputation
  (`tracker verify-release`). No undocumented `miniapp.json` property, no
  assumed registry recognition. Resolved in §1 (finding 12), §4, §8, §9.2,
  §10 (Phases 1, 7), §11, §16 (Q3).
- **B-B — Three-way lifecycle split (was: "local deploy record").**
  Verified: `PlacementLocal` is per-tool placement accepted by
  `contract.Validate()`; Studio `apps.Deployment.Validate()` accepts only
  `sprite`/`fly-app` kinds and requires an `https` URL when serving, so no
  local Studio deployment record can validate; and Studio B1 `spec.validate`
  validates MiniappSpec UI docs (`miniappspec/v1`, strict unknown-field
  rejection), not framework `miniapp.json`. v3 distinguishes (1) local tool
  placement (manifest, supported), (2) local execution/serving (Tracker's own
  localhost process, recorded as Tracker evidence, never as a Studio
  Deployment), (3) Studio lifecycle (POC demo rescoped to demonstrably
  supported steps: framework `contract.Validate()` + `registry.Register`
  with release envelope + Studio `app.create` registration record, whose
  deployment status is honestly `none`). v2's "deploy record (local) →
  provision → retire" claim is withdrawn; a Studio local deployment target is
  identified as separate cross-repo decision D-X, explicitly NOT in the POC,
  with no fake resource IDs permitted. Resolved in §1 (findings 13–14), §3,
  §4, §9.1, §10 (Phases 1, 5, 7, 8), §11, §13–§16.
- **B-C — Disposable clone executor (was: worktree of monitored checkout).**
  Creating a git worktree writes the source checkout's `.git/worktrees/`
  metadata, violating the read-only guarantee. v3 materializes each run from
  a Tracker-owned disposable full clone (`git clone --no-hardlinks` +
  detached checkout of the pinned SHA, discarded after) and proves source
  integrity pre/post with a 6-point check (porcelain status, HEAD, all refs,
  index checksum, object counts, worktrees listing). Resolved in §1 (finding
  15), §7 (step 7), §10 (Phase 3), §11, §12.

## 1. Inspected baseline (what is true locally)

Re-verified this revision: Studio `main` @ `19cdea3`, clean; Framework `main` @
`f5525f7`, clean; tracker still not a git repo (plans only, no `go.mod`, no
code); no UR ratification (D-4 still OPEN). v1 findings 1–7 and v2 findings
8–11 stand, except v2's finding-9 GEA-packaging sentence and the "deploy
record (local)" demo step, which are superseded below. New findings:

12. **Manifest shape is frozen without a UI slot; envelope is the binding
    pattern.** `contract.MiniappManifest` = id, version, description,
    examples, tools, deployment, dependencies, compatibility
    (`contract/manifest.go:290-299`). `contract.ReleaseEnvelope` =
    manifest/artifact digests + implementation/build/sourceRevision
    (`contract/tasks.go:119`); `Digest` = `sha256:<64hex>`
    (`contract/validate.go:50`). No `DisallowUnknownFields` in
    contract/registry, but nothing binds or verifies an extra field either —
    hence an external binding record, not a manifest property.
13. **Two spec systems, not one.** Framework `miniapp.json` is validated by
    `contract.MiniappManifest.Validate()` and admitted by
    `registry.Register(manifest, impl, envelope)` (exact-version match).
    Studio B1 validates a different format, MiniappSpec `miniappspec/v1`
    (UI pages/components + workflows, `spec/types.go`), with strict decoding
    (`DisallowUnknownFields` in `spec/validate.go:131`, `spec/hash.go:41`).
    The `studio-runner` precedent (`runner/register.go`) shows the supported
    bridge: a framework miniapp registered with manifest + envelope,
    executed in-process. v2's "manifest validates against Studio `spec`"
    exit criterion was therefore wrong and is replaced in §10 Phase 1.
14. **Studio Deployment admits no local target; app registration stands
    alone.** `apps.Deployment` requires kind ∈ {sprite, fly-app}, resource
    name + ID, and an `https` URL when ready/stopped
    (`apps/lifecycle.go:100-128`). `app.create` takes only {slug, name,
    description} and returns `app_id` (`handlers_apps.go:166-169`);
    deployment status is a separate lookup that may be `none`
    (`handlers_apps.go:198-203`). So the demonstrably supported Studio-side
    POC steps are registration + `none` deployment status, honestly shown.
15. **Worktree creation mutates source `.git`.** `git worktree add` records
    the worktree under the source checkout's `.git/worktrees/` (plus lock
    files during the operation) — git administrative behavior, not a
    Tracker bug. A local `git clone` performs no writes to the source (it
    reads objects/packs; `--no-hardlinks` additionally avoids inode
    coupling). Hence B-C: clone, never worktree-off-monitored, with a
    pre/post integrity proof defined in §12.

Inspection boundary: v1/v2 boundaries plus `manifest.go` (full),
`valid-manifest.json`, `registry.go` register surface, `lifecycle.go` (full),
`handlers_apps.go` create/list hunks, `ReleaseEnvelope`/`Digest` types,
`spec/types.go` head, `runner/register.go` + `artifact_verify.go` heads.
Full `SKILLS.md`/ADR texts and `deploy/{machine,rest,sprite}/` remain sampled.

## 2. Product definition

Unchanged from v2 (approved, incl. I-1–I-6): generic, local-first
engineering-governance and observability service; POC demonstrates the
supported Miniapp lifecycle through a thin adapter; GEA is the UI framework,
Miniapp the application framework, never interchanged.

## 3. Scope and non-goals (B-B wording corrected)

In scope for the POC: local workspace discovery; generic roadmap import with
source traceability; versioned policy + dynamic persisted prompts; CLI-first
bidirectional agent protocol (+ MCP adapter, shared HTTP contract);
independent evidence collection; deterministic six-state reconciliation;
read-only GEA dashboard (7 views); thin Miniapp/Studio boundary —
manifest-validate + framework-register + Studio app-record, local tool
placement, external release binding (B-A/B-B); three-project dogfooding
including self-monitoring.

Out of scope (binding): v2 list kept (issue-tracker replacement, Box,
cloud indexing/SaaS, autonomous actions, workflow engine, Miniapp-specific
core entities, mandatory agent vendor, invented metrics, extra UI,
marketplace, GitHub API, Studio-hosted deployment) **plus**, per B-A/B-B:
any MiniappSpec change to accommodate Tracker's frontend; any Studio
Deployment record for Tracker's local runs (no fake `sprite`/`fly-app`
resource IDs); the Studio local-target cross-repo change itself (D-X, §14).

## 4. Architectural overview (B-A/B-B corrected)

Generic core + thin Miniapp adapter. One `internal/service` domain layer;
CLI/MCP/HTTP/UI-static adapters plus `internal/miniapp/` boundary package.
Filesystem persistence only. Read-only against monitored repos; Tracker
writes only inside its own repo.

```
coding agent ──CLI (canonical, standalone)──┐
coding agent ──MCP (tools)──────────────────┤──► tracker service (generic core,
coding agent ──HTTP (contract)──────────────┘     zero Miniapp imports)
                                                      │  policy │ prompts │
                                                      │  evidence │ reconcile │
user ──► GEA dashboard (read-only, embedded dist) ────┘  │ sessions │ store │
                                                         │ read-only observers
              miniapp/  miniapp-studio/  tracker/  (.git, worktree, docs)

Studio ◄── demo edge (supported steps only) ── miniapp.json + internal/miniapp/
  framework Validate → registry.Register+envelope → Studio app.create (status none)
```

Dependency firewall (unchanged): only `internal/miniapp/` imports framework
`contract` (+ `registry` for in-process registration); adapter depends on
core, never the reverse; banned-terms test scopes to core directories.

Module layout (new repo, stdlib-first + framework module):

```
tracker/
  cmd/tracker/        CLI (works with or without Studio)
  miniapp.json        manifest: ONLY the 8 frozen fields (B-A: no UI property)
  tracker-release.json  EXTERNAL binding (B-A): framework ReleaseEnvelope
                      (manifest/build/artifact digests) + webDist digest (§8)
  internal/
    service/ domain/ store/ git/ policy/   generic core (no Miniapp imports)
    mcp/ http/        adapters over service
    exec/             hardened executor: disposable-clone runs (B-C; §12)
    miniapp/          THIN boundary: tool bindings; sole framework importer
    web/              embedded GEA dist/ (build artifact, not source)
  webui/              GEA source (Vite) → dist/ digested into tracker-release.json
  plans/              canonical planning location
```

Lifecycle demo, corrected (B-B): author `miniapp.json` (8 frozen fields,
`PlacementLocal` tools) → `contract.MiniappManifest.Validate()` →
`registry.Register` with release envelope (framework side, in-process, per
the studio-runner precedent) → Studio `app.create` registration record
(deployment status honestly `none`) → local tracker binary serves GEA on
localhost as its own execution, recorded as Tracker evidence. No Studio
Deployment record, no provision/retire claim. A Studio local deployment
target would be a separate cross-repo change (new `local` ResourceKind +
URL-policy amendment in `apps/lifecycle.go` + provision path) — identified
as D-X, explicitly NOT in the POC.

## 5. Generic domain model

Unchanged from v2 (approved): Project, Repository, Roadmap, RoadmapItem,
Evidence, Assessment, Policy, Prompt, AgentSession/Report, Decision; stable
identity, hierarchy, cross-refs, source doc + location, original terminology,
approval/amendment history, evidence refs, four-timestamp lifecycle state;
byte-identical Markdown preservation; `TRK-<project>-<seq>` IDs with
source-native aliases; two-step harvest + interpret import with human-approved
baselines (`proposed` until approved). Firewall note stands: no Miniapp types
in core signatures; translation only in `internal/miniapp/`.

## 6. Agent interaction and prompt governance

Unchanged from v2 (approved): versioned permanent policy under
`plans/policy/`; dynamic prompt assembly persisted under `plans/prompts/`
with ID/time/SHA-256/project/repo-baseline/roadmap/policy refs before use;
stale-context detection on SHA/tree drift; the nine-op CLI-canonical protocol
(register-session, get-context, get-prompt, put-plan/progress/files/tests/
blockers/findings/completion, propose-scope, get-assessment); env-carried
local credential with service-side enforcement; idempotency-keyed reports
with side-by-side conflicts; untrusted-content quoting with secrets
redaction.

## 7. Repository and evidence workflow (B-C step 7 corrected)

v2 lifecycle with step 7 corrected per B-C (executor spec in §12):

1. **Workspace discovery** — configured manifests; git state; doc inventory.
   Read-only; never pull/checkout/reset.
2. **Roadmap discovery/import** — harvest + interpret; versioned baselines;
   proposed ≠ approved.
3. **Task selection/context** — `get-context` with criteria, deps, decisions,
   repo state, scope boundaries.
4. **Prompt generation** — assemble, persist, then serve.
5. **Agent execution** — agent works normally; Tracker not in the loop.
6. **Bidirectional reporting** — `put-*` correlated by session/task ID, never
   trusted as fact.
7. **Independent evidence (B-C)** — git metadata/diffs, file inventory, doc
   refs via read-only observers; test/build outputs ONLY via the hardened
   executor: owner-authorized argv-exact commands, no shell, **disposable
   full-clone execution copy per run** (monitored repo never the CWD, never
   written, never worktree-parented), sanitized env, bounded runtime with
   recorded truncation, full provenance, **6-point source-integrity proof**
   pre/post. Discovered commands never execute.
8. **Reconciliation** — six-state status; no weighted percentages; unmapped
   code flagged for review.
9. **Dashboard** — evidence, freshness, gaps, blockers, deviations (§8).
10. **Human continuation** — user + agent decide; Tracker never amends or
    authorizes scope.

## 8. GEA dashboard scope (B-A binding defined)

GEA `@geajs/core` pinned at `1.5.1` (re-verify at scaffold), Vite build via
`@geajs/vite-plugin`, embedded `dist/`, no CDN. Theme tokens and seven views
unchanged from v2 (Focus Console dark theme; Portfolio, Project, Roadmap
Explorer, Assessment, Deviations, Agent Activity, Plans & Prompts); honesty
rules unchanged (read-only, badged states, no fabricated content).

**External artifact binding (B-A, MiniappSpec untouched):** because the
manifest has no UI slot and ADR-009 A4 covers only profiles/policy inputs,
the GEA binding lives OUTSIDE `miniapp.json` in Tracker-owned
`tracker-release.json` (repo root; product artifact, hash-recorded under
`plans/records/` per release for audit):

```json
{
  "miniapp": "tracker@1.0.0",
  "envelope": {
    "manifest": "sha256:<miniapp.json digest>",
    "implementation": "<tool bindings id>",
    "build": "<tracker build id>",
    "sourceRevision": "<tracker commit SHA>",
    "artifact": "sha256:<binary digest>"
  },
  "webDist": "sha256:<GEA dist tree digest>"
}
```

The `envelope` object reuses the framework `ReleaseEnvelope` shape
(manifest/build/artifact digests, non-circular by construction); `webDist`
binds the exact served bytes. `tracker verify-release` recomputes all four
digests from local artifacts and compares — independently verifiable by any
party holding the release, with zero registry support assumed. Rejected:
undocumented `miniapp.json` property (unrecognized by the registry, and
rejected outright by Studio `spec` strict decoding if ever submitted there);
overloading `examples`/`compatibility` (semantic misuse); a Spec UI section
(reopens a frozen contract); a Studio scene fork (breaks genericity).

## 9. Integration boundaries (B-B corrected)

| # | Question (prompt §10) | Recommendation | Change vs v2 |
|---|---|---|---|
| 1 | Standalone vs Studio-integrated | **Generic core + thin adapter; POC demo = framework Validate → registry.Register+envelope → Studio `app.create` record (status `none`); local serve is Tracker's own process.** No Studio Deployment claim. Local target = separate cross-repo decision D-X, not in POC | Demo rescoped to supported steps; provision/retire withdrawn |
| 2 | Serving the GEA frontend | **`go:embed` + `net/http` on localhost by Tracker's own binary; bytes bound via external `tracker-release.json`** (§8) | Binding externalized; no manifest property |
| 3 | Reusing contracts | Adapter imports framework `contract` (+ `registry`); core mirrors CLI+MCP-over-one-service. No change | None (approved) |
| 4 | Repo paths/permissions | Explicit allowlist, read-only; symlink/traversal guards. No change | None (approved) |
| 5 | Planning/assessment storage | Files under `plans/`; no database. No change | None (approved) |
| 6 | Database for POC? | No. No change | None (approved) |
| 7 | Reuse Studio/Framework CLI? | No; own CLI usable with/without Studio. No change | None (approved) |
| 8 | Shared CLI/MCP auth | One service method per op; enforced once. No change | None (approved) |

GEA-vs-Miniapp boundary stands: GEA is the UI framework, Miniapp the
application framework. The post-POC question is unchanged (Studio-hosted
graduation, §15); D-X (local deployment target) is now identified beside it
rather than conflated with the POC demo.

## 10. Phased implementation plan (B-A/B-B/B-C corrections applied)

v2 sequencing kept; corrections only where a blocker lands.

**Phase 0 — Baseline (verify at kickoff).** Unchanged: confirm HEADs, no UR
ratification, GEA pin, build/test commands. Exit: re-confirmed or amended
with dated deltas.

**Phase 1 — Foundation (B-A/B-B corrected).** `git init` + `go.mod`
(`github.com/PithomLabs/tracker`, Go ≥1.26); canonical `plans/`; project
manifests with allowlisted paths; discovery + metadata capture; ID/provenance
conventions; **`miniapp.json` v0 with ONLY the 8 frozen fields**
(Class-A `PlacementLocal` tools, no UI property) + `tracker-release.json`
v0 scaffold + `internal/miniapp/` adapter importing framework `contract`.
Tests: discovery fixtures; traversal/symlink refusal; **`contract.
MiniappManifest.Validate()` pass** (replaces the wrong Studio-`spec` exit);
firewall test (core imports nothing Miniapp). Exit: `tracker discover`
truthful; manifest validates via the framework contract.

**Phase 2 — Roadmap foundation.** Unchanged: generic types; harvest +
interpret; versioned baselines; UR (proposed) + Framework G0 imports;
self-roadmap = §10 hereof. Tests: both taxonomies; synthetic OKRs with zero
core changes; traceability round-trip; core-scoped banned-terms. Exit: three
projects represented, core concept-free.

**Phase 3 — Evidence collection (B-C corrected).** Read-only git observer,
inventory, file/doc refs; **`internal/exec` disposable-clone executor**:
owner-authorized argv-exact records, binary hash-pinned at startup, no shell,
**per-run `git clone --no-hardlinks` + detached checkout of the pinned SHA
under Tracker-owned scratch, discarded after** (monitored repo never CWD,
never written, never worktree-parented), sanitized allowlist env (never
inherit; `GOCACHE`/`GOTMPDIR` redirected; `-mod=readonly`, `GOPROXY=off`),
bounds with recorded truncation, full provenance, **6-point source-integrity
proof pre/post** (porcelain status, HEAD, all refs, index checksum, object
counts, worktrees listing — any delta fails the run and quarantines the
evidence). Tests: dirty/clean matrices; byte-identical worktree AND `.git`
after every op; unauthorized-argv refusal; discovered-command refusal;
timeout/truncation; env canary. Exit: `tracker evidence` with
executor-provenance on all command-derived items.

**Phase 4 — Policy and prompts.** Unchanged: versioned policy; assembler;
persisted prompts with ID/time/hash/refs; stale detection. Tests:
determinism; provenance; stale-on-drift; injection quoting. Exit: traceable
persisted prompt.

**Phase 5 — Agent protocol (B-B demo rescoped).** CLI for all §6 ops; local
credential auth; idempotency-keyed session/report store; MCP adapter; shared
HTTP contract; **lifecycle demo = `contract.Validate()` +
`registry.Register` with release envelope + Studio `app.create` record
(deployment status `none`, shown honestly) + local serve as Tracker evidence
— no provision/retire claim**. Tests: CLI↔MCP parity; report edge cases;
invalid refs; real agent round-trip; CLI-without-Studio; recorded demo
transcript (validate/register/app-record digests). Exit: bidirectional loop
+ demonstrated supported lifecycle.

**Phase 6 — Reconciliation.** Unchanged: mapping; evidence validation;
claim-vs-observed; six-state status; review queue; persisted assessments.
Tests: pos/neg matrices; necessary-work-not-creep; claim-alone-never-verified.
Exit: inspectable assessment of both real repos.

**Phase 7 — GEA dashboard (B-A packaging).** `webui/` scaffold (pinned GEA);
token-faithful theme; seven read-only views; embed+serve; honesty badges;
**`dist/` digested into `tracker-release.json`; `tracker verify-release`
implemented**. Tests: reproducible clean build; view↔API consistency;
no-mutation audit; **binding test** (served bytes match `webDist`; envelope
digests recompute). Exit: real-data dashboard, zero fabricated content.

**Phase 8 — Dogfooding (demo evidence corrected).** Baselines (Framework v0,
Studio v0 PROPOSED, Tracker §10); first three-project assessment; real
Tracker-dev prompt; one real agent task; self-reconciliation under the
one-level rule; **lifecycle demo evidence = validate/register/app-record
transcript + `tracker-release.json` + `verify-release` output**. Exit: full
lifecycle on all three projects, limitations documented.

**Phase 9 — Extensions (identify only).** v2 list kept (GitHub/CI metadata,
Box, adapters, collectors, scheduled assessments, history, durable
workflows, Studio-hosted graduation, container enforcement) **plus D-X**
(local Studio deployment target) as identified, requiring separate
authorization with security analysis of the URL-policy change. Exit:
extension register, POC unmoved.

## 11. Acceptance matrix (corrected rows marked)

States P/I/V/A; no phase advances on code alone. v2 rows kept except as
corrected below.

| Req | Phase | Commanding evidence | Min |
|---|---|---|---|
| Workspace discovery | 1 | `tracker discover` vs §1 baseline | V |
| Roadmap import, generic | 2 | 3-taxonomy suite green | V |
| UR proposed-flagged | 2 | baseline PROPOSED + refs intact | V |
| Core/adapter firewall | 1–2 | core imports nothing Miniapp; scoped green | V |
| Manifest validates (B-B) | 1 | `contract.MiniappManifest.Validate()` pass on 8-field manifest | V |
| Release binding (B-A) | 1, 7 | `tracker-release.json` + `verify-release` recompute green | V |
| Evidence read-only (B-C) | 3 | worktree AND `.git` byte-identical after full sweep | V |
| Hardened executor (B-C) | 3 | argv-auth + no-shell + disposable-clone + sanitized-env + bounds + provenance + 6-point integrity proof; discovered-command refusal | V |
| Policy versioned | 4 | history + hash chain | V |
| Prompt traceable | 4 | ID/time/hash/refs record before use | V |
| Bidirectional protocol | 5 | agent round-trip transcript, CLI↔MCP parity | V |
| CLI without Studio | 5 | full loop green, Studio unreachable | V |
| Lifecycle demo (B-B) | 5, 8 | validate/register/app-record(`none`) transcript + digests; NO Deployment record asserted | V |
| Failure handling | 5–6 | idempotency/stale/conflict/injection suites | V |
| Reconciliation 6-state | 6 | pos/neg matrices; claim-alone-never-verified | V |
| Dashboard read-only | 7 | reproducible build + view↔API + no-mutation + binding test | V |
| Self-monitoring | 8 | one-level rule honored | V |
| Full lifecycle demo | 8 | three-project assessment + agent task evidence | V |
| Owner acceptance | 8 | explicit sign-off per baseline | A |

## 12. Security and quality strategy (B-C rule 3 replaced)

v2 posture kept; executor rule 3 replaced, integrity proof added. Read-only
observers; allowlisted paths with symlink/traversal rejection; env-carried
credentials with redaction; untrusted-doc quoting + injection tests; local
auth with task-scoped identity; hash-chained records; no self-approval,
autonomous edits, commits/pushes, cloud mutations, or production credentials.
Dashboard read-only.

**Hardened executor** (`internal/exec`):

1. **Explicit authorization.** Owner-authorized argv-exact records (purpose,
   scope, review/expiry); unknown argv refused.
2. **No shell, pinned binaries.** `exec.CommandContext`, argv only; binary
   SHA-256-pinned at startup.
3. **Disposable clone per run (B-C).** `git clone --no-hardlinks <monitored>
   <scratch>/<run-id>` + detached checkout of the pinned SHA; run; discard.
   The monitored repo is never the CWD, never written, and never a worktree
   parent — clone performs no source writes and shares no inodes.
4. **Sanitized environment.** Allowlist-built, never inherited; secrets never
   passed (canary-tested); `GOCACHE`/`GOTMPDIR` to scratch;
   `-mod=readonly`, `GOPROXY=off`, `CGO_ENABLED=0`.
5. **Bounded execution.** Per-command timeout (default 10 min), stream caps
   with recorded truncation, fail-closed.
6. **Discovered commands never run.** Proposal only; execution needs a
   manifest record (refusal test pins this).
7. **Provenance per run.** argv, binary hash, base SHA, clone path, env keys,
   exit code, output hash, timestamps.
8. **Source-integrity proof (B-C).** Pre/post comparison over the monitored
   checkout: (i) `git status --porcelain`, (ii) `git rev-parse HEAD`, (iii)
   `git for-each-ref` SHAs, (iv) `.git/index` checksum, (v) `git
   count-objects -v`, (vi) `.git/worktrees/` listing. Any delta fails the
   run and quarantines its evidence. Covers worktree, index, refs, objects,
   and admin dirs without hashing volatile lock files.

Honest limitation (unchanged in kind): process-level enforcement, no
container/namespace isolation (§15 extension); closes accidental and
opportunistic execution of untrusted repo code. Cost note: full clone per
run trades disk/time for the read-only proof; reference/shared clones are
deferred to §15 with their own integrity analysis.

Quality: v2 suites kept plus binding, rescoped-lifecycle, clone-integrity,
and firewall suites. Conventions mirrored (`gofmt`/`go vet`, race `go test`,
Taskfile commands, evidence gate docs). Every gate records PASS with evidence.

## 13. Dogfooding strategy

v2 strategy kept; demo evidence corrected per B-B. Framework baseline v0
(`docs/roadmap*.md` + ADRs + phase evidence) vs HEAD `f5525f7`; Studio
baseline v0 (UR + Part II + gates + cards, PROPOSED) vs HEAD `19cdea3`;
Tracker baseline = §10 hereof from Phase 8. First demo = `tracker assess`
× 3 + one agent task via Tracker prompt on Tracker + validate/register/
app-record transcript + `tracker-release.json` + `verify-release` output.
Real discovery and assessment outrank polish; gaps render as gaps.

## 14. Risks and unresolved decisions

v2 R-1–R-8 kept (R-6/R-7/R-8 unchanged in force); R-9 added; D-A2 superseded
by D-A3; D-X identified.

| ID | Risk / question | Mitigation / recommendation | Owner gate? |
|---|---|---|---|
| R-1 | UR still PROPOSAL; baseline floats | v0 flagged PROPOSED + source hashes; re-harvest on amendment | Acknowledge proposed-status reconciliation |
| R-2 | Monitored HEADs move daily | Phase 0 re-verification; SHA pins; stale detection | No |
| R-3 | First GEA app; API churn | Pin 1.5.1; conventional UI; isolate behind `webui/` | No |
| R-4 | Roadmap interpretation needs judgment | Human approves baselines; harvest keeps raw truth | Per-project baseline approval |
| R-5 | Reconciliation false positives | Review-queue semantics; tune in Phase 8 | No |
| R-6 | Scope creep into platform | §9 firewall; graduation stays §15-gated | Yes if proposed |
| R-7 | Adapter creeps into core | One-way dependency + firewall test in CI from Phase 1 | No (mechanical) |
| R-8 | Test-exec escape beyond process controls | Executor §12 + honest limitation; container §15 | Accept POC threat model at D-A3 |
| R-9 (B-B) | Two-spec confusion regression (claiming Studio-`spec` validates `miniapp.json`, or recording local runs as Deployments) | Contract-evidence rule: every lifecycle claim cites its validator (`contract` vs `spec` vs `apps`); lifecycle-demo test asserts NO Deployment record exists for local runs | No (mechanical) |
| D-A3 | Approve this v3 roadmap + POC boundary (§3) | Recommend approve; resolves Blockers A/B/C per review terms | **Yes — this review** |
| D-B | Project manifests (allowlisted paths) | Approve at Phase 1 with exact paths | Yes at Phase 1 |
| D-C | Baseline v0 approvals | Approve each at Phase 8 dogfood start | Yes at Phase 8 |
| D-D | Studio-hosted graduation | Defer; decide on POC evidence | Later |
| D-X (B-B) | Studio local deployment target (new `local` ResourceKind + URL-policy + provision path in Studio repo) | Identified only; needs separate authorization + security analysis; explicitly NOT in POC | Separate decision, not this review |

## 15. Post-POC roadmap

v2 line kept and extended: POC demonstrates the supported lifecycle at local
placement without any Studio Deployment claim. Ordered extensions: (1) GitHub
API/CI metadata (corroborating only); (2) Studio-hosted graduation; (3)
Box/document connectors; (4) scheduled assessments + history; (5) richer
collectors; (6) more agent adapters; (7) durable governance workflows
(workload decisions each); (8) container/namespace executor enforcement;
(9) D-X local deployment target (cross-repo, separately authorized). §3
non-goals stay non-goals until individually approved.

## 16. Final quality test (prompt §16, v3-confirmed)

All twelve answers stand; B-A/B-B/B-C deltas noted:

1. **Alien taxonomy? Yes** — §5 unchanged; firewall test proves independence.
2. **Complex roadmap preserved? Yes** — §5 preservation rules unchanged.
3. **All artifacts under `plans/`? Yes** — planning records stay under
   `plans/`; `miniapp.json` + `tracker-release.json` are root product
   artifacts (release hash-recorded under `plans/records/` per release).
4. **Dynamic versioned traceable prompt? Yes** — §6 unchanged.
5. **Agent reports back? Yes** — §6 protocol unchanged.
6. **Independent verification? Yes** — hardened by disposable-clone executor
   with integrity proof (B-C).
7. **Deviations without false creep? Yes** — §7 step 8 unchanged.
8. **User inspection without chat? Yes** — §8 behavior unchanged.
9. **GEA carries Studio visuals? Yes** — plus external release binding (B-A).
10. **Self-monitoring without infinite loop? Yes** — one-level rule unchanged.
11. **Local-only POC? Yes** — validate/register/app-record use local surfaces
    only; no provision, no Box, no GitHub API, no cloud execution.
12. **First slice without waiting? Yes** — Phases 1–3 precede baseline
    approval; demo needs only the framework contract API + `app.create`,
    both already present.

## 17. Sources

No new external claims in v3; v1 §17 (GEA repo, GEA `package.json`, jsdelivr
`@geajs/core` 1.5.1) still covers every external name. B-A/B-B/B-C claims
trace to local files cited in §1 (findings 12–15), inspected 2026-11-29:
`contract/manifest.go` (full), `contract/tasks.go` (envelope),
`contract/validate.go` (Digest), `contract/testdata/valid-manifest.json`,
`registry/registry.go` (register surface), `spec/types.go`,
`spec/validate.go:131`, `spec/hash.go:41`, `apps/lifecycle.go` (full),
`server/handlers_apps.go` (create/list), `runner/register.go`,
`tools/artifact_verify.go` head. B-C's git-semantics claim (worktree writes
source `.git/worktrees/`; clone performs no source writes) is verifiable by
the §12 rule-8 proof itself on any machine with git.

---
*Review handoff: this file narrowly addresses Blockers A, B, and C from
`plan2_review.md` and supersedes `plan2.md`. Nothing outside `plans/plan3.md`
was created or modified; both monitored repos untouched; no code, commits, or
cloud actions taken. Awaiting owner review and next instruction.*
