# Tracker — Implementation Roadmap (PROMPT 001)

| Field | Value |
|---|---|
| Status | DRAFT for Project Owner review — no implementation authorized |
| Source prompt | `plans/prompt.md` (PROMPT 001, in-repo; serves as §14F) |
| This document | Canonical roadmap; plays the role of §14A with §14B–E folded in for single-file review |
| Module | `github.com/PithomLabs/tracker` |
| Inspection date | 2026-11-29 |

## 1. Inspected baseline (what is true locally)

All values observed this session from the local checkouts. Nothing below comes from
public GitHub snapshots.

| Project | Absolute path | Remote | Branch | HEAD | Tree |
|---|---|---|---|---|---|
| miniapp-studio | `/home/chaschel/Documents/go/miniapp-studio` | `https://github.com/PithomLabs/miniapp-studio` | `main` | `19cdea3` (2026-11-29) | clean |
| miniapp | `/home/chaschel/Documents/go/miniapp` | `https://github.com/PithomLabs/miniapp` | `main` | `f5525f7` (2026-11-25) | clean |
| tracker | `/home/chaschel/Documents/go/tracker` | none — **not a git repo** | n/a | n/a | `plans/{plan.md,prompt.md,tracker.png}` only, no `go.mod`, no code |

Key local facts shaping this roadmap:

1. **Studio roadmap is a PROPOSAL.** `plans/miniapp-studio-ultimate-roadmap.md`
   (523 lines, 2026-11-27) declares `Status: PROPOSAL for Project Owner
   ratification`; decision D-4 (umbrella approval) is OPEN and no later
   ratification was found. Owner-approved Prompt31.1 reconciliation is already
   merged as Part II. Later owner material exists (`plans/owner-gate-results.md`
   W1 DBOS PILOT 2026-11-28; `plans/cards/` Card 001 CLOSED, Card 002 in prep).
   Tracker must baseline the UR as *proposed, partially amended* — never approved.
2. **The two roadmap taxonomies differ completely.** Studio: RT/T/S/E/H/O tracks,
   Phase 0–9, B0–B5, R0–R8, Roadmaps A/B, F0 contracts. Framework: G0-gated
   phases (`docs/roadmap.md`, `roadmap3/classd/dx/observability/security.md`,
   `docs/architecture/foundational-roadmap.md`). This validates the generic-model
   requirement (§5): no shared taxonomy exists to hardcode.
3. **Planning lives in different places.** Studio uses `plans/` (+ `docs/`,
   `docs/architecture/decisions/`). Framework has **no** `plans/` directory;
   planning lives under `docs/` (prompts, plans, ADRs 001–017, `phase0/1/2`
   evidence). Tracker discovery must be per-project configurable, never
   path-hardcoded, and must not reorganize either repo.
4. **Studio UI is Go templates, not GEA.** `server/templates/focus/` (26 scenes + layout)
   + `server/static/focus/console.js`. No GEA import exists in any Studio or
   Framework Go file (only plans/docs mentions). Tracker ships the first GEA UI;
   the Studio *design language* is extracted as static tokens, not shared code.
5. **The four-interface pattern is proven locally.** Studio `AGENTS.md` (AMDP-001
   §2) already mandates CLI + MCP + HTTP + UI over one service layer, and
   framework `transport/{cli,mcp,rest}` implements CLI/MCP over one canonical
   `runtime.Service` (MCP via `modelcontextprotocol/go-sdk`; CLI credential via
   `MINIAPP_CREDENTIAL` env). Tracker mirrors this; it does not invent it.
6. **GEA is real and versioned.** `@geajs/core` latest `1.5.1` on npm (verified
   2026-11-29); monorepo ships `@geajs/core`, `@geajs/vite-plugin`, `@geajs/ui`,
   `@geajs/mobile` with Vite dev/build and dashboard/kanban/jira-clone examples.
   Pin `1.5.1` at scaffold time, re-verify (npm moves fast).
7. **Prior art preserved.** `plans/plan.md` (three-workstream strategy + 24h
   execution sketch) is kept untouched. Its one conflict with PROMPT 001 —
   GitHub-first evidence vs local-first — resolves in favor of PROMPT 001 (§2.7);
   GitHub API moves to post-POC extensions.

Inspection boundary: full reads of `prompt.md`, the UR, `plan.md` (majority),
`AGENTS.md` §1–4; sampled reads of transports, templates, ADRs, gate/card docs.
`SKILLS.md`, full ADR texts, and per-scene CSS were sampled, not exhaustively read;
Phase 0 re-verifies any detail this roadmap cites from a sample.

## 2. Product definition

Tracker is a generic, local-first engineering-governance and observability service.
It keeps software development aligned with an approved roadmap by (1) serving
coding agents dynamically assembled, versioned engineering instructions, (2)
independently reconciling repository activity and verification evidence against
the approved roadmap, and (3) showing the user an honest consolidated dashboard.

Product invariants (non-negotiable):

- **I-1.** Every project has a user-defined, sufficiently structured roadmap;
  Tracker interprets the project's own hierarchy and terminology.
- **I-2.** All Tracker planning artifacts live under the Tracker repo root
  `plans/`; monitored repos keep their existing structures untouched.
- **I-3.** No Tracker conversational interface. The user talks to their coding
  agent; Tracker serves agents and shows a read-only dashboard.
- **I-4.** Agent-reported status is never proof. Only independently observed
  evidence advances an item toward verified; only the human owner accepts.
- **I-5.** Tracker core contains zero Miniapp/Studio/Go/Fly/Neon/Class-A–D/
  RT-B-R/track assumptions. Those appear only as imported project data.

## 3. Scope and non-goals

In scope for the POC: local workspace discovery; generic roadmap import with
source traceability; versioned engineering policy + dynamic prompt generation
with persisted prompts; CLI-first bidirectional agent protocol (+ MCP adapter,
shared HTTP contract); independent git/filesystem/test evidence collection;
deterministic reconciliation with the six-state status model; read-only GEA
dashboard (7 views); three-project dogfooding including self-monitoring.

Out of scope (§13, binding): issue-tracker replacement; Box connector; cloud
indexing/SaaS; autonomous code/roadmap/deploy actions; workflow engine;
Miniapp-specific entities or Class A–D policy in core; mandatory agent/LLM
vendor; predictive estimates or unevidenced percentages; UI beyond the dashboard;
marketplace/connectors; GitHub API (local git only for POC).

## 4. Architectural overview

Standalone local Go service. One `internal/service` domain layer; four thin
adapters (CLI, MCP, HTTP, UI-static). Filesystem persistence only. Read-only
against monitored repos; Tracker writes only inside its own repo.

```
coding agent ──CLI (canonical)──┐
coding agent ──MCP (tools)───────┤──► tracker service (one Go domain layer)
coding agent ──HTTP (contract)───┘         │  policy │ prompts │ evidence │
                                           │  reconcile │ sessions │ store │
user ──► GEA dashboard (read-only, static via Go embed + HTTP) ──┘
                                           │ read-only observers
              miniapp/  miniapp-studio/  tracker/  (.git, worktree, docs)
```

Request flow: adapter → auth/validation → service → store/observers → typed
result. No business logic in adapters; CLI and MCP share identical
authorization and validation by calling the same service methods (same rule as
AMDP-001 §2 and framework `transport/*` over `runtime.Service`).

Module layout (new repo, stdlib-first):

```
tracker/
  cmd/tracker/        CLI entrypoint (subcommands per §7.3 op)
  internal/
    service/          canonical operations (discover, context, prompt, report, assess)
    domain/           generic project/roadmap/evidence/prompt types
    store/            filesystem persistence (JSON records + Markdown preservation)
    git/              read-only git/worktree inspection
    policy/           permanent policy versions + prompt assembler + hashing
    mcp/              MCP adapter over service (modelcontextprotocol/go-sdk)
    http/             HTTP contract handlers + auth
    web/              embedded GEA dist/ (build artifact, not source)
  webui/              GEA source (Vite) → builds into internal/web/dist
  plans/              canonical planning location (this roadmap, prompts, results)
```

UI serving: `go:embed internal/web/dist` + `net/http` static handler on
localhost; no separate frontend server in POC. Studio integration (if ever) is a
post-POC deployment question, not a code dependency.

## 5. Generic domain model

Small generic core; project specifics live in data, never in types.

Core entities: `Project` (identity, local repos, discovery manifest, contacts);
`Repository` (path, remote URL, branch, HEAD SHA, tree state, evidence policy);
`Roadmap` (source docs, baseline version, approval status, item graph);
`RoadmapItem` (stable ID, title, kind label *from source*, parent/children,
depends-on links, acceptance criteria, scope text, source ref, status);
`Evidence` (kind, repo ref, commit/path/test ref, content hash, observed-at,
provenance); `Assessment` (item → status + evidence links + gaps + confidence
notes); `Policy` (versioned permanent text, semantic version + hash);
`Prompt` (stable ID, timestamp, SHA-256, project/repo-baseline/roadmap/policy
refs, full text); `AgentSession`/`Report` (session, task, plan/progress/files/
tests/blockers/completion, idempotency key); `Decision` (context, options,
recommendation, owner-approval flag).

Preservation rules (§5): every normalized record keeps stable identity,
hierarchy position, cross-refs, source document + location, original
terminology, approval/amendment history, evidence refs, and lifecycle state
(planned / implemented / verified / accepted — four distinct timestamps, never
one boolean). Original Markdown is preserved byte-identical; normalization only
adds links. Identity: `TRK-<project>-<seq>` for Tracker-minted IDs;
source-native IDs (B3, R2, G0-4, FW-...) kept verbatim as aliases.

Roadmap import is two-step: (1) *harvest* — copy source doc refs + hashes into a
harvest record; (2) *interpret* — agent-assisted mapping into the generic graph
with every item carrying its source ref. A human approves the baseline version;
until then status is `proposed`, and nothing downstream treats it as approved.

## 6. Agent interaction and prompt governance

**Permanent policy** (`plans/policy/v<semver>.md`, hash-pinned): root-cause
investigation; architecture preservation; least privilege; scope discipline;
testing/regression evidence; documentation; honest reporting; change control; no
self-approval; no silent workarounds; no gratuitous dependencies. Policy changes
are versioned amendments with rationale — never silent rewrites from task context.

**Dynamic prompt assembly** per task: policy version + roadmap item (exact
requirement, acceptance criteria, scope/non-goals) + relevant plans/ADRs +
repo context (path, branch, HEAD SHA, tree state) + relevant files + known
failures/risks + required tests/verification. Assembled prompt is persisted
under `plans/prompts/<id>.md` with stable ID, timestamp, SHA-256, project,
repo-baseline, roadmap, and policy refs *before* the agent receives it.
Stale-context detection: prompt records baseline SHA; if HEAD/tree moved beyond
tolerance when the agent starts, Tracker marks it stale and regenerates.

**Agent protocol** (minimum useful; CLI canonical, MCP mirrors, HTTP contracts):

| Op | Direction | Purpose |
|---|---|---|
| `register-session` | agent → tracker | session + task identity, idempotency key |
| `get-context` | agent → tracker | roadmap item + criteria + deps + decisions + repo state |
| `get-prompt` | agent → tracker | persisted dynamic prompt by ID |
| `put-plan` / `put-progress` | agent → tracker | implementation plan, progress notes |
| `put-files` / `put-tests` | agent → tracker | changed files, test commands + results |
| `put-blockers` / `put-findings` | agent → tracker | blockers, unexpected findings |
| `propose-scope` | agent → tracker | scope-deviation proposal (never self-approved) |
| `put-completion` | agent → tracker | completion claim (hypothesis until verified) |
| `get-assessment` | agent → tracker | Tracker's independent verdict + gaps |

Auth: local credential (env-carried, never in argv — same convention as
framework `MINIAPP_CREDENTIAL`); agent identity + task scoping enforced in the
service, not the adapter. No vendor-specific dependency: any agent that can run
a CLI or speak MCP/HTTP works; Tracker never launches or manages agent processes.

**Failure handling:** duplicate reports collapse on idempotency keys;
interrupted sessions resume by session ID with explicit gap records; missing
completion reports block verification; branch/HEAD drift triggers stale-prompt
flow; conflicting reports are kept side-by-side and flagged, never auto-merged;
invalid evidence refs fail validation with typed errors; failed/inconclusive
tests cap status at implemented-unverified. Prompt-injection: repo/doc content
is untrusted data — quoted, never executed; allowlisted repo paths only; no
shell execution derived from repo content; secrets redacted from prompts/reports.
Prompts guide; deterministic service checks enforce scope and data access.

## 7. Repository and evidence workflow

The ten-step lifecycle (§6) maps to service operations:

1. **Workspace discovery** — read configured project manifests; capture git
   state; inventory planning docs. Read-only; never pull/checkout/reset.
2. **Roadmap discovery/import** — harvest + interpret (§5); baseline versioned,
   approval explicit. Proposed ≠ approved, always.
3. **Task selection/context** — `get-context` returns item + criteria + deps +
   decisions + repo state + scope boundaries.
4. **Prompt generation** — assemble, persist, then serve (§6).
5. **Agent execution** — agent works normally; Tracker is not in the loop.
6. **Bidirectional reporting** — `put-*` ops; reports correlated with observed
   changes by session/task ID, never trusted as fact.
7. **Independent evidence** — git metadata/diffs, file inventory, test/build
   outputs via configured commands, doc refs; every item hash- + time-stamped.
8. **Reconciliation** — approved intent ↔ observed implementation ↔ reported
   work ↔ verification evidence → status per item: not-started / in-progress /
   implemented-unverified / verified / blocked / deviation-review. No weighted
   percentages; unmapped code is flagged for review, not auto-labeled creep.
9. **Dashboard** — portfolio/project health with evidence links, freshness,
   gaps, blockers, deviations (§8).
10. **Human continuation** — user + agent discuss; agent may propose remediation;
    Tracker never amends roadmaps or authorizes scope.

## 8. GEA dashboard scope

GEA `@geajs/core` pinned at `1.5.1` (re-verify at scaffold), Vite build via
`@geajs/vite-plugin`, served embedded from the Go binary (§4). Reproducible
commands live in `webui/` (`npm ci`, `npm run build`, `go build ./...` embeds
`dist/`); no CDN at runtime. First GEA UI in the portfolio — no migration, but
also no local GEA precedent to copy; keep the app small and conventional.

Visual language reproduced exactly from Studio Focus Console
(`server/templates/focus/layout.html`): dark theme `--bg #0e1113`, `--panel
#14171a`, `--line #252b31`, `--txt #e7ebee`, `--mut #98a2ad`, `--dim #6c7681`,
`--ok #4cc38a`, `--warn #e0a63f`, `--bad #e5484d`, `--acc #7aa2f7`,
ui-monospace stack; left-rail navigation with one scene at a time (same IA
shape as the 26 existing scenes). IA is Tracker's seven views, not Studio's
scenes: Portfolio Overview; Project Overview; Roadmap Explorer (renders the
project's native hierarchy/terms); Assessment (item → status + evidence +
limits); Deviations; Agent Activity (sessions/tasks/reports/blockers/prompts);
Plans & Prompts (inspect `plans/` records).

Honesty rules (same as UR PII.4): read-only, no chat bar, no mutation controls;
every non-verified state badged explicitly; no fake history, no invented
percentages, no control implying an unsupported operation; a planned item must
never render as operational.

## 9. Integration boundaries (decisions)

| # | Question (§10) | Recommendation | Tradeoff | Owner approval? |
|---|---|---|---|---|
| 1 | Standalone vs Studio-integrated | **Standalone local Go service** reusing Studio *patterns* (AMDP-001, design tokens), zero Studio/Framework Go imports in POC | Duplicates a thin HTTP/CLI shell; avoids Neon/Fly/tenant coupling and Go-version skew (studio 1.27.3 vs framework 1.26.0) | No — reversible; integration is the post-POC decision |
| 2 | Serving the GEA frontend | **`go:embed` + `net/http` static on localhost** | Rebuild binary for UI changes; simplest reproducible path, no second server | No |
| 3 | Reusing Framework/Studio contracts | **Mirror, don't import**: same CLI+MCP-over-one-service shape, same env-credential convention; evaluate `modelcontextprotocol/go-sdk` (already used by framework) as Tracker's only external Go dep besides stdlib | Small conceptual duplication; hard dependency firewall keeps Tracker generic | No |
| 4 | Repo paths/permissions | **Explicit allowlist in project manifest** (absolute paths, read-only); symlink + traversal guards; refuse anything outside | Manual config per project; airtight scoping, no ambient filesystem access | Manifest itself is owner-approved per project |
| 5 | Planning/assessment storage | **Files under `plans/`** (Markdown preserved + JSON records); no database | Grep-able, git-auditable, zero ops; weak concurrency (fine for single-user POC) | No |
| 6 | Database for POC? | **No.** Filesystem only; SQLite/file-lock only if concurrent writers force it | Query power deferred; keeps POC local-first and trivially backup-able | No |
| 7 | Reuse Studio/Framework CLI? | **No.** Tracker ships its own `tracker` CLI (its operational interface is a product surface); reuse the *conventions*, not the binaries | One more binary; no coupling to Studio release cycle | No |
| 8 | Shared CLI/MCP auth | **One service method per op**; adapters pass through identity + credential; policy enforced once in service (prove with a test that calls both adapters) | Discipline required per new op; single enforcement point | No |

GEA-vs-Miniapp boundary: GEA is Tracker's *UI framework* (replaces what Go
templates do for Studio); Miniapp is an *application runtime* Tracker does not
embed. No conflict with Studio's "Miniapp exclusive" rule because Tracker is a
standalone local tool, not a Studio-hosted miniapp; if Tracker is later hosted
as a Studio miniapp, the GEA frontend stays and only the service host changes —
that is the post-POC D-decision, not POC work.

## 10. Phased implementation plan

Sequencing follows the PROMPT 001 hypothesis, validated against local state;
adjustments noted per phase. Dependencies are linear 0→8 unless stated.

**Phase 0 — Repository discovery and baseline (done by this roadmap; verify at kickoff).**
Re-verify §1 table (HEADs move fast: Studio HEAD is 2026-11-29); confirm no UR
ratification landed; confirm GEA pin; enumerate exact local build/test commands
(`go` toolchain version, Taskfile tasks, `ci.yml` verify job). Tests: baseline
script asserting recorded SHAs/paths. Exit: baseline re-confirmed or amended
with dated deltas. (PROMPT 001's "freeze MVP" = §3 above.)

**Phase 1 — Tracker foundation and planning discipline.**
`git init` + `go.mod` (`github.com/PithomLabs/tracker`; Go floor = local
toolchain, ≥1.26 to match framework); canonical `plans/` (this roadmap,
`policy/`, `prompts/`, `execution/`, per-project baselines); project manifests
for the three repos with allowlisted paths; safe workspace discovery + repo
metadata capture (remote/branch/SHA/tree); ID/provenance conventions (§5).
Tests: discovery on dirty/clean fixtures; traversal/symlink refusal; manifest
validation. Exit: `tracker discover` describes all three repos truthfully.

**Phase 2 — Generic project and roadmap foundation.**
Generic types (§5); Markdown harvest + interpret pipeline; baseline versioning
with approval states; import Studio UR (proposed status + Part II + W1 PILOT +
cards deltas) and Framework G0-roadmap without touching either repo; Tracker
self-roadmap = this document's §10. Tests: both taxonomies import with
hierarchy/refs/terms intact; a synthetic third taxonomy (e.g. quarterly OKRs)
imports with zero core changes — the genericity proof; source-traceability
round-trip. Exit: three projects represented, core free of project concepts
(enforced by a test that greps core for banned terms: miniapp, fly, neon,
class-[a-d], B0–B5, R0–R8, RT/T/S/E/H/O as anything but data).

**Phase 3 — Local evidence collection.**
Read-only git observer (log/diff/status/show), worktree inventory, file refs,
configured test/build command capture with output+exit-code records, provenance
stamping. Tests: dirty/clean repos; large diffs bounded; monitored repo
byte-identical after every op (the read-only proof); command-allowlist refusal.
Exit: `tracker evidence <project>` shows real local implementation evidence.

**Phase 4 — Engineering policy and dynamic prompts.**
`plans/policy/v1.0.0.md` + versioning; context assembler (§6 inputs); prompt
persistence with ID/time/hash/refs; stale-context detection. Tests:
determinism (same inputs → same prompt bytes); provenance completeness; stale
detection on SHA/tree drift; injection-content quoting (malicious doc text
cannot escape its quote block or alter instructions). Exit: `get-context` +
`get-prompt` return a traceable, persisted, evidence-grounded prompt.

**Phase 5 — Coding-agent communication protocol.**
`tracker` CLI for all §6 ops; local credential auth; session/report store with
idempotency keys; MCP adapter (same tools, same service); HTTP contract shared
by both. Tests: CLI↔MCP parity (same op, same result, same auth refusal);
duplicate/interrupted/conflicting reports; invalid refs typed errors; one real
agent round-trip (register → context → prompt → plan/progress/files/tests →
completion) with zero vendor-specific code. Exit: a real coding agent completes
a bidirectional loop.

**Phase 6 — Deterministic roadmap reconciliation.**
Item↔implementation mapping; evidence-ref validation; claim-vs-observed split;
six-state status computation; missing-evidence, unexplained-change, and
deviation detection with review-queue semantics; assessment records persisted.
Tests: positive/negative matrices (each state reachable and correctly gated);
unmapped-necessary-work (refactor/infra fixture) flagged review, not creep;
agent completion claim alone never yields verified. Exit: `tracker assess`
produces an inspectable assessment of both real repos.

**Phase 7 — GEA dashboard.**
`webui/` scaffold (pinned GEA, Vite), token-faithful theme, seven read-only
views on real service data, embed+serve, honesty badges. Tests: reproducible
build (`npm ci` + build + `go build` from clean); view-vs-API consistency
(every rendered status traceable to an assessment record); no-mutation audit
(no POST/PUT/DELETE from UI bundle). Exit: user inspects real portfolio,
roadmap, evidence, agent, and deviation data with zero fabricated content.

**Phase 8 — Dogfooding and self-monitoring.**
Import Framework + Studio baselines (owner-acknowledged as proposed where true);
establish Tracker baseline (§10 of this doc); first three-project assessment;
generate a real Tracker-dev prompt; execute one real agent task through it;
capture evidence; reconcile Tracker against itself. Anti-loop rule: self-assessment
assesses the *previous* commit's artifacts with the *current* binary, one level
only — Tracker never assesses its own live assessment run. Exit: full lifecycle
demonstrated on all three projects, limitations documented.

**Phase 9 — Hardening and extension points (identify only).**
Record designs-not-builds: GitHub API/CI metadata, Box/documents connector,
more agent adapters, richer collectors, scheduled assessments, durable
workflows, history/comparison reporting, Studio-hosted deployment. Explicitly
not scheduled; each needs its own owner decision. Exit: extension register
written, POC boundary unmoved.

## 11. Acceptance matrix (condensed)

States: P=planned, I=implemented, V=verified (evidence-observed), A=owner-accepted.
No phase advances on code alone; each exit lists its commanding evidence.

| Req (§) | Phase | Commanding evidence | Min state at phase exit |
|---|---|---|---|
| Workspace discovery (6.1) | 1 | `tracker discover` output vs §1 table | V |
| Roadmap import, generic (5/6.2) | 2 | 3-taxonomy import suite green (incl. synthetic OKRs) | V |
| UR preserved, proposed-flagged (3.1) | 2 | baseline record shows PROPOSED + source refs intact | V |
| Evidence collection, read-only (6.7) | 3 | byte-identical monitored repos after full sweep | V |
| Policy versioned (7.1) | 4 | `plans/policy/` history + hash chain | V |
| Prompt persisted+traceable (2.4) | 4 | prompt record with ID/time/hash/refs before use | V |
| Bidirectional protocol (7.3) | 5 | real agent round-trip transcript, CLI↔MCP parity | V |
| Failure handling (7.4) | 5–6 | idempotency/stale/conflict/injection suites green | V |
| Reconciliation 6-state (6.8) | 6 | pos/neg matrices; claim-alone-never-verified proof | V |
| Dashboard 7 views, read-only (2.6/8) | 7 | reproducible build + view↔API consistency + no-mutation audit | V |
| Self-monitoring (8) | 8 | Tracker-assesses-Tracker record, one-level rule honored | V |
| Full lifecycle demo (6.1–10) | 8 | three-project assessment + agent task evidence | V |
| A = owner acceptance | 8 | explicit owner sign-off per project baseline | A (separate act) |

## 12. Security and quality strategy

Security (§11): read-only observers (no fetch/pull/checkout/reset/write syscalls
against monitored paths — enforce by code review + the byte-identical test);
allowlisted absolute paths with symlink/traversal rejection; configured
test-command allowlist only (no repo-content-derived shell); env-carried
credentials, redaction of secrets from prompts/reports/evidence; untrusted-doc
quoting + injection tests; local auth on CLI/MCP/HTTP with task-scoped agent
identity; hash-chained prompt/policy/assessment records; no self-approval, no
autonomous roadmap edits, no commits/pushes, no cloud mutations, no production
credentials in POC scope. Dashboard read-only (§8 audit).

Quality (§12): unit suites for parsing/identity/traceability/genericity;
filesystem-security + read-only proofs; git dirty/clean matrices; prompt
determinism/provenance/stale suites; report edge-case suites; reconciliation
pos/neg matrices; GEA build + UI consistency checks; three-repo dogfood E2E.
Conventions mirrored from the monitored repos: `gofmt`/`go vet`, race-enabled
`go test`, Taskfile-declared commands, evidence-style docs for gates (same
culture as `docs/*-evidence.md` and `plans/cards/`). Every gate records PASS
with its evidence ref; PROMPT 001's rule stands: never mark complete on code
alone.

## 13. Dogfooding strategy

Project 1 (Framework): harvest `docs/roadmap*.md` + ADRs + phase evidence as
baseline v0 (status: whatever the docs claim, flagged where ambiguous);
reconcile against framework HEAD `f5525f7`. Project 2 (Studio): harvest UR +
Part II + `owner-gate-results.md` + `cards/` as baseline v0 with global status
PROPOSED (D-4 open); reconcile against HEAD `19cdea3`. Project 3 (Tracker):
this roadmap's §10 is the baseline; assessment starts at Phase 8. First demo =
`tracker assess` across all three + one agent task executed via a Tracker
prompt on Tracker itself. Real discovery and real assessment outrank visual
polish for the first demo; the dashboard must show gaps as gaps.

## 14. Risks and unresolved decisions

| ID | Risk / question | Mitigation / recommendation | Owner gate? |
|---|---|---|---|
| R-1 | UR still PROPOSAL (D-4 open); Studio baseline floats under Tracker | Baseline v0 flagged PROPOSED with source hashes; re-harvest on any UR amendment | Owner acknowledges proposed-status reconciliation |
| R-2 | Monitored HEADs move daily (Studio HEAD is today) | Phase 0 re-verification ritual; prompts pin SHAs; stale detection | No |
| R-3 | First GEA app in portfolio; API churn possible | Pin 1.5.1, keep UI conventional, isolate GEA behind `webui/` | No |
| R-4 | Roadmap interpretation needs judgment (agent-assisted mapping) | Human approves every baseline version; harvest record keeps raw truth | Baseline approval per project |
| R-5 | Reconciliation false positives (necessary work flagged) | Review-queue semantics, never auto-verdicts; tune on real repos in Phase 8 | No |
| R-6 | Tracker scope creep into platform (identity/tenancy/DB) | §9 decisions 1/3/6 firewall; any breach needs a new decision record | Yes if ever proposed |
| D-A | Approve this roadmap + POC boundary (§3) | Recommend approve (possibly with amendments) | **Yes — this review** |
| D-B | Project manifests (allowlisted paths per repo) | Recommend approve at Phase 1 with exact paths shown | Yes at Phase 1 |
| D-C | Baseline v0 approvals (Framework, Studio-proposed, Tracker) | Recommend approve each at Phase 8 dogfood start | Yes at Phase 8 |
| D-D | Post-POC Studio-hosted Tracker | Defer; decide on POC evidence | Later, not now |

## 15. Post-POC roadmap

Ordered by expected value after the POC demonstrates the loop: (1) GitHub
API/CI metadata as corroborating (never primary) evidence; (2) Studio-hosted
deployment reusing Studio identity/tenancy/evidence services; (3) Box/document
connectors; (4) scheduled assessments + history/comparison; (5) richer
collectors (coverage, lint, SBOM); (6) additional agent adapters; (7) durable
Class-D-style governance workflows — each its own workload decision, none
inherited. Non-goals in §3 stay non-goals until individually approved.

## 16. Final quality test (§16 answers)

1. **Alien taxonomy? Yes** — §5 keeps kind labels in data; proven by the
   synthetic-OKR import test with zero core changes.
2. **Complex roadmap preserved? Yes** — hierarchy, deps, cross-refs, terms, and
   source refs are first-class (§5); UR Part II structures map 1:1.
3. **All artifacts under `plans/`? Yes** — policy, prompts, baselines,
   assessments, execution records all defined under `plans/` (§4–6).
4. **Dynamic versioned traceable prompt? Yes** — §6: assembled, persisted with
   ID/time/hash/refs before use, stale-detected.
5. **Agent reports back? Yes** — §6 protocol: plan/progress/files/tests/
   blockers/completion over CLI/MCP/HTTP.
6. **Independent verification? Yes** — §7 steps 7–8: git/filesystem/test
   evidence observed directly; claims never suffice.
7. **Deviations without false creep? Yes** — review-queue semantics + the
   unmapped-necessary-work test (§10 Phase 6).
8. **User inspection without chat? Yes** — read-only 7-view GEA dashboard (§8).
9. **GEA carries Studio visuals? Yes** — exact token reproduction (§8); GEA
   verified real, versioned, Vite-built. Residual risk R-3 only.
10. **Self-monitoring without infinite loop? Yes** — one-level rule: current
    binary assesses previous commit's artifacts (§10 Phase 8).
11. **Local-only POC? Yes** — filesystem + git only; no Box, no GitHub API, no
    cloud (§3, §9.6).
12. **First slice without waiting for full roadmaps? Yes** — Phase 1–3 deliver
    discovery + evidence before any baseline is approved; vertical slice =
    discover → harvest → evidence → assess on whatever baseline exists.

## 17. Sources (externally inspected this run)

- `https://github.com/dashersw/gea` — GEA repo (reactive JS UI framework, no
  VDOM, compile-time JSX, proxy stores); verified reachable with content.
- `https://raw.githubusercontent.com/dashersw/gea/main/package.json` —
  monorepo layout (`@geajs/core`, `@geajs/vite-plugin`, `@geajs/ui`,
  `@geajs/mobile`), Vite scripts, dashboard/kanban/jira-clone examples.
- `https://data.jsdelivr.com/v1/packages/npm/@geajs/core` — `@geajs/core`
  `latest: 1.5.1`, published 1.0.x→1.5.1 version history.

All other claims trace to local files cited inline (§1), inspected 2026-11-29.
Provenance gaps: none material; per-sample citations flagged in §1 for Phase 0
re-verification.

---
*Review handoff: this file is the deliverable. Nothing outside
`plans/prompt_plan.md` was created or modified; both monitored repos untouched;
no code, commits, or cloud actions taken. Awaiting owner review and next
instruction.*
