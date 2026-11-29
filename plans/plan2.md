# Tracker — Implementation Roadmap v2 (PROMPT 001, review amendments applied)

| Field | Value |
|---|---|
| Status | DRAFT v2 for Project Owner review — no implementation authorized |
| Source prompt | `plans/prompt.md` (PROMPT 001, in-repo) |
| Supersedes | `plans/prompt_plan.md` (v1, NOT APPROVED AS-IS) |
| Review addressed | `plans/prompt_plan_review.md` (both amendments) |
| Module | `github.com/PithomLabs/tracker` |
| Inspection date | 2026-11-29 (v1 baseline re-verified same-day; §1 findings added) |

## 0. Amendment record (review response)

The review approved product direction, generic domain architecture, and
sequencing, subject to two amendments. Both are resolved in this revision;
all other v1 decisions stand, with amendment deltas marked inline (§3–§8,
§13).

- **A1 — Thin Miniapp/Studio integration boundary (foundational blocker).**
  v1's pure-standalone posture conflicted with the Tracker-as-Studio-POC-demo
  requirement and the UR's binding Miniapp-exclusive architecture. v2 keeps the
  generic domain core dependency-free and adds a thin `internal/miniapp/`
  adapter: Tracker ships a `miniapp.json` manifest, exposes service ops as
  Miniapp tools, and its POC demonstrates the supported Studio lifecycle
  (spec-validate → register → deploy-record → provision/retire) at local
  placement. CLI stays standalone. GEA stays the UI framework. Genericity is
  enforced by a directory-scoped banned-terms test. Resolved in §1 (findings
  8–10), §2 (I-6), §4, §8, §9 (decisions 1–3), §10 (Phases 1, 5, 7, 8),
  §11 (new row), §14 (R-7), §15 (POC/post-POC line).
- **A2 — Hardened command execution (security requirement).**
  v1's command allowlist was insufficient for executing test/build commands
  against monitored repos. v2 requires owner-authorized argv-exact command
  records, no shell ever, isolated execution copies (monitored repos never the
  CWD and never written), sanitized allowlist-built environment, bounded
  execution with recorded truncation, full provenance, and a hard ban on
  executing commands discovered in repo content. Modeled on Studio's `hostexec`
  broker, `sandbox/runner.go`, and `server/gitworktree.go` bounds. Resolved in
  §1 (finding 11), §7 (step 7), §10 (Phase 3), §11 (new row), §12, §14 (R-8).

## 1. Inspected baseline (what is true locally)

Re-verified this revision: Studio `main` @ `19cdea3`, clean; Framework `main` @
`f5525f7`, clean; tracker still not a git repo (`plans/{plan.md,prompt.md,
prompt_plan.md,prompt_plan_review.md,tracker.png}`, no `go.mod`, no code); no
new UR ratification (same ratification-mention file set; D-4 still OPEN).

v1 findings 1–7 stand (UR is PROPOSAL; taxonomies differ; planning in different
places; Studio UI is Go templates; four-interface pattern proven; GEA 1.5.1
verified; `plan.md` preserved with local-first prevailing). New findings:

8. **Supported Miniapp lifecycle is concrete and B1-accepted.**
   Framework `contract/` is the frozen MiniappSpec (Go structs source of truth,
   generated JSON schemas, drift tests); `miniapp.json` manifest is the
   versioned artifact of record (ADR-009, Adopted); `registry/` does explicit
   static registration with exact-version match, no "latest". Studio `spec/`
   validates MiniappSpec + binds immutable versions by content hash, and the
   B1 apps/spec/deploy pages are live (`scene_app_new` Register·Validate·
   Preview, `scene_spec*`, `scene_deploy*`, `apps/lifecycle.go`
   provisioning→ready/failed/stopped/deleted). The POC-demonstrable lifecycle
   is: author manifest → Studio spec-validate → register → deploy record →
   provision/retire.
9. **MiniappSpec has no frontend slot; local placement is first-class.**
   No frontend/static/embed concept exists in `contract/`, `spec/`, or the
   `crm-read` example miniapp — miniapps are backend capability units, Studio
   renders UI. `contract.PlacementLocal` exists, and `deploy/` Phase-0 scope is
   profiles+interfaces only (Sprite/Machines/REST adapters land in Phases 4–6).
   So the smallest compatible GEA packaging is: GEA `dist/` carried as a
   versioned content-hashed artifact referenced by the manifest (ADR-009 A4
   pattern), served over localhost by the tracker binary as the miniapp's local
   execution — no Spec change, no Studio UI fork.
10. **Tracker tools fit Class A at local placement.** Tracker's POC ops are
    read-only assessments (one request, no resume) — Class A shape per the
    adopted category contracts — with `SubstrateGo`, `PlacementLocal`. No DBOS,
    River, or durable substrate is needed or claimed.
11. **Hardened-execution precedents exist in-repo.** `hostexec/` (owner-side
    broker: fixed argv constructed by the broker, no shell ever, untrusted
    queue, owner config outside the workspace, binary pins); `sandbox/runner.go`
    (non-root, pids/memory/cpu caps, 5-min timeout, stream caps with recorded
    truncation, env allowlist never inheriting host env, `GOPROXY=off`,
    `-mod=readonly`); `server/gitworktree.go` (bounded git inspection: 30s
    timeout, 8MB output cap, fail-closed). v2's §12 mirrors these proportionate
    to a local-first tool with no Docker dependency.

Inspection boundary: v1 boundary plus full reads of ADR-009, ADR-016 (customer
DB provisioning — context only, not POC scope), `spec/doc.go`,
`apps/lifecycle.go` head, `contract/doc.go` + manifest head, `registry/doc.go`,
`deploy/doc.go` + `targets.go`, `handlers_deploy.go` head, `hostexec` +
`sandbox/runner.go` + `gitworktree.go` heads. Empty `deploy/{machine,rest,
sprite}/` dirs and full `SKILLS.md`/ADR texts remain sampled, not exhaustive.

## 2. Product definition

Tracker is a generic, local-first engineering-governance and observability
service. It keeps software development aligned with an approved roadmap by (1)
serving coding agents dynamically assembled, versioned engineering instructions,
(2) independently reconciling repository activity and verification evidence
against the approved roadmap, and (3) showing the user an honest consolidated
dashboard. Its POC additionally demonstrates the supported Miniapp application
lifecycle through Studio (A1).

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
- **I-6 (A1).** Tracker core is a reusable generic Go product with no Miniapp
  dependency; its POC demonstrates the supported Miniapp lifecycle through a
  thin adapter. GEA is the UI framework, never an application runtime; Miniapp
  is the application framework, never a UI concern.

## 3. Scope and non-goals

Unchanged from v1 (review-approved). In scope for the POC: local workspace
discovery; generic roadmap import with source traceability; versioned
engineering policy + dynamic prompt generation with persisted prompts;
CLI-first bidirectional agent protocol (+ MCP adapter, shared HTTP contract);
independent git/filesystem/test evidence collection; deterministic
reconciliation with the six-state status model; read-only GEA dashboard
(7 views); thin Miniapp/Studio lifecycle boundary with local-placement demo
(A1); three-project dogfooding including self-monitoring.

Out of scope (binding): issue-tracker replacement; Box connector; cloud
indexing/SaaS; autonomous code/roadmap/deploy actions; workflow engine;
Miniapp-specific entities or Class A–D policy in core; mandatory agent/LLM
vendor; predictive estimates or unevidenced percentages; UI beyond the
dashboard; marketplace/connectors; GitHub API (local git only for POC);
Studio-hosted deployment with Studio identity/tenancy/Neon (post-POC, §15).

## 4. Architectural overview (A1 revised)

Generic core + thin Miniapp adapter. One `internal/service` domain layer; four
thin adapters (CLI, MCP, HTTP, UI-static) plus one `internal/miniapp/` boundary
package. Filesystem persistence only. Read-only against monitored repos;
Tracker writes only inside its own repo.

```
coding agent ──CLI (canonical, standalone)──┐
coding agent ──MCP (tools)──────────────────┤──► tracker service (generic core,
coding agent ──HTTP (contract)──────────────┘     zero Miniapp imports)
                                                      │  policy │ prompts │
                                                      │  evidence │ reconcile │
user ──► GEA dashboard (read-only, embedded dist) ────┘  │ sessions │ store │
                                                         │ read-only observers
              miniapp/  miniapp-studio/  tracker/  (.git, worktree, docs)

Studio control plane ◄── lifecycle demo edge ── miniapp.json + internal/miniapp/
  (external; B1 surface)   validate → register → deploy-record → provision/retire
```

Dependency firewall (the genericity guarantee): `internal/{domain,service,
store,git,policy,http,mcp}` import nothing from Miniapp or Studio. Only
`internal/miniapp/` imports framework `contract` (+ `registry` if registration
is exercised in-process), and the dependency points one way — adapter depends
on core, never the reverse. The banned-terms test (§10 Phase 2) scopes to core
directories; the adapter directory is exempt by path, not by content review.

Module layout (new repo, stdlib-first + one external Go module):

```
tracker/
  cmd/tracker/        CLI entrypoint (subcommands per §7.3 ops; works with or
                      without Studio — Studio absence must never break the CLI)
  miniapp.json        manifest: identity, tools (Class A, SubstrateGo,
                      PlacementLocal), content-hashed webui artifact ref
  internal/
    service/          canonical operations (discover, context, prompt, report, assess)
    domain/           generic project/roadmap/evidence/prompt types
    store/            filesystem persistence (JSON records + Markdown preservation)
    git/              read-only git/worktree inspection
    policy/           permanent policy versions + prompt assembler + hashing
    mcp/              MCP adapter over service (modelcontextprotocol/go-sdk)
    http/             HTTP contract handlers + auth
    exec/             hardened command executor (A2; §12)
    miniapp/          THIN boundary: manifest bindings mapping service ops to
                      Miniapp tools; the ONLY package importing framework contract
    web/              embedded GEA dist/ (build artifact, not source)
  webui/              GEA source (Vite) → dist/ hashed and referenced by manifest
  plans/              canonical planning location (this roadmap, prompts, results)
```

Lifecycle demo (POC, local placement): author `miniapp.json` → validate with
Studio `spec` validation (B1 surface) → register app in Studio → create deploy
record (local target) → provision starts local tracker service → retire stops
it → attested digest recorded. No Sprite/Machines/REST adapter needed (they
land in framework Phases 4–6); no Studio Go import (Studio is spoken to over
its HTTP/CLI surface, never linked). UI serving stays `go:embed` + `net/http`
on localhost — now framed as the miniapp's local execution serving its
declared web artifact, not as a second server.

## 5. Generic domain model

Unchanged from v1 (review-approved), plus the A1 firewall note. Small generic
core; project specifics live in data, never in types.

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

Preservation rules: every normalized record keeps stable identity, hierarchy
position, cross-refs, source document + location, original terminology,
approval/amendment history, evidence refs, and lifecycle state (planned /
implemented / verified / accepted — four distinct timestamps, never one
boolean). Original Markdown is preserved byte-identical; normalization only
adds links. Identity: `TRK-<project>-<seq>` for Tracker-minted IDs;
source-native IDs (B3, R2, G0-4, FW-...) kept verbatim as aliases.

Roadmap import is two-step: (1) *harvest* — copy source doc refs + hashes into
a harvest record; (2) *interpret* — agent-assisted mapping into the generic
graph with every item carrying its source ref. A human approves the baseline
version; until then status is `proposed`, and nothing downstream treats it as
approved.

A1 firewall note: none of the above types reference Miniapp concepts. Miniapp
tool bindings live only in `internal/miniapp/` and translate at the boundary;
core service signatures never take or return framework types.

## 6. Agent interaction and prompt governance

Unchanged from v1 (review-approved).

**Permanent policy** (`plans/policy/v<semver>.md`, hash-pinned): root-cause
investigation; architecture preservation; least privilege; scope discipline;
testing/regression evidence; documentation; honest reporting; change control;
no self-approval; no silent workarounds; no gratuitous dependencies. Policy
changes are versioned amendments with rationale — never silent rewrites.

**Dynamic prompt assembly** per task: policy version + roadmap item (exact
requirement, acceptance criteria, scope/non-goals) + relevant plans/ADRs +
repo context (path, branch, HEAD SHA, tree state) + relevant files + known
failures/risks + required tests/verification. Assembled prompt is persisted
under `plans/prompts/<id>.md` with stable ID, timestamp, SHA-256, project,
repo-baseline, roadmap, and policy refs *before* the agent receives it.
Stale-context detection: prompt records baseline SHA; if HEAD/tree moved
beyond tolerance when the agent starts, Tracker marks it stale and regenerates.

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
service, not the adapter. No vendor-specific dependency; Tracker never launches
or manages agent processes.

**Failure handling:** duplicate reports collapse on idempotency keys;
interrupted sessions resume by session ID with explicit gap records; missing
completion reports block verification; branch/HEAD drift triggers stale-prompt
flow; conflicting reports are kept side-by-side and flagged, never auto-merged;
invalid evidence refs fail validation with typed errors; failed/inconclusive
tests cap status at implemented-unverified. Prompt-injection: repo/doc content
is untrusted data — quoted, never executed; allowlisted repo paths only; no
shell execution derived from repo content; secrets redacted from prompts and
reports. Prompts guide; deterministic service checks enforce scope and access.

## 7. Repository and evidence workflow

v1 lifecycle with step 7 hardened per A2 (full executor spec in §12):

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
7. **Independent evidence (A2)** — git metadata/diffs, file inventory, doc
   refs via read-only observers; test/build outputs ONLY via the hardened
   executor: owner-authorized argv-exact commands, no shell, isolated execution
   copy (never the monitored repo), sanitized env, bounded runtime with
   recorded truncation, full provenance. Commands discovered in repo content
   are never executed — at most proposed for owner authorization.
8. **Reconciliation** — approved intent ↔ observed implementation ↔ reported
   work ↔ verification evidence → status per item: not-started / in-progress /
   implemented-unverified / verified / blocked / deviation-review. No weighted
   percentages; unmapped code is flagged for review, not auto-labeled creep.
9. **Dashboard** — portfolio/project health with evidence links, freshness,
   gaps, blockers, deviations (§8).
10. **Human continuation** — user + agent discuss; agent may propose
    remediation; Tracker never amends roadmaps or authorizes scope.

## 8. GEA dashboard scope (A1 packaging resolved)

GEA `@geajs/core` pinned at `1.5.1` (re-verify at scaffold), Vite build via
`@geajs/vite-plugin`, served embedded from the Go binary. Reproducible
commands live in `webui/` (`npm ci`, `npm run build`, `go build ./...` embeds
`dist/`); no CDN at runtime. First GEA UI in the portfolio — keep it small
and conventional.

**Smallest compatible packaging (review requirement):** MiniappSpec defines no
UI-bundle slot (§1 finding 9), so no Spec change is proposed. The GEA `dist/`
is carried as a versioned content-hashed artifact referenced from
`miniapp.json` (the ADR-009 A4 content-addressing pattern used for profiles and
policy inputs), and served over localhost by the tracker binary as the
miniapp's local-placement execution. GEA remains purely the UI framework; the
manifest entry is an artifact reference with digest, not a runtime role.
Alternatives rejected: a Studio scene fork (duplicates UI per host, breaks
genericity); a new Spec UI section (reopens a frozen contract for one POC).

Visual language reproduced exactly from Studio Focus Console
(`server/templates/focus/layout.html`): dark theme `--bg #0e1113`, `--panel
#14171a`, `--line #252b31`, `--txt #e7ebee`, `--mut #98a2ad`, `--dim #6c7681`,
`--ok #4cc38a`, `--warn #e0a63f`, `--bad #e5484d`, `--acc #7aa2f7`,
ui-monospace stack; left-rail navigation with one scene at a time (same IA
shape as the 26 existing scenes). IA is Tracker's seven views: Portfolio
Overview; Project Overview; Roadmap Explorer (native hierarchy/terms);
Assessment (item → status + evidence + limits); Deviations; Agent Activity
(sessions/tasks/reports/blockers/prompts); Plans & Prompts (`plans/` records).

Honesty rules (same as UR PII.4): read-only, no chat bar, no mutation controls;
every non-verified state badged explicitly; no fake history, no invented
percentages, no control implying an unsupported operation; a planned item must
never render as operational.

## 9. Integration boundaries (A1 revised)

| # | Question (prompt §10) | Recommendation | Tradeoff | Owner approval? |
|---|---|---|---|---|
| 1 | Standalone vs Studio-integrated | **Generic core + thin `internal/miniapp/` adapter; POC demonstrates the Studio lifecycle at local placement** (validate → register → deploy-record → provision/retire). Core imports nothing Miniapp; Studio spoken to over HTTP/CLI, never linked | One adapter package + manifest to maintain; satisfies the POC-demo requirement and UR binding architecture without genericity loss | This review (D-A2) |
| 2 | Serving the GEA frontend | **`go:embed` + `net/http` on localhost, as the miniapp's local execution** serving its manifest-referenced web artifact (§8) | Rebuild binary for UI changes; no Spec change, no second server | No |
| 3 | Reusing Framework/Studio contracts | **Adapter imports framework `contract` (+ `registry` if in-process); core mirrors the CLI+MCP-over-one-service shape.** Single external Go module besides stdlib (+ MCP SDK as evaluated) | Tracker `go.mod` floor follows framework (≥1.26); compile-time + drift-test Spec compatibility | No |
| 4 | Repo paths/permissions | **Explicit allowlist in project manifest** (absolute paths, read-only); symlink + traversal guards; refuse anything outside | Manual config per project; airtight scoping | Manifest owner-approved per project |
| 5 | Planning/assessment storage | **Files under `plans/`** (Markdown preserved + JSON records); no database | Grep-able, git-auditable, zero ops; weak concurrency (fine for POC) | No |
| 6 | Database for POC? | **No.** Filesystem only; SQLite/file-lock only if concurrent writers force it | Query power deferred; trivially backup-able | No |
| 7 | Reuse Studio/Framework CLI? | **No.** Own `tracker` CLI (product surface), usable with or without Studio; reuse conventions, not binaries | One more binary; no coupling to Studio release cycle | No |
| 8 | Shared CLI/MCP auth | **One service method per op**; adapters pass through identity + credential; policy enforced once in service (prove with a test calling both adapters) | Discipline per new op; single enforcement point | No |

GEA-vs-Miniapp boundary (unchanged in substance, A1-confirmed): GEA is
Tracker's UI framework (what Go templates are for Studio); Miniapp is the
application framework Tracker now participates in through its adapter. The
post-POC decision is no longer *whether* Tracker relates to Studio but whether
it graduates from local-placement demo to Studio-hosted deployment with Studio
identity/tenancy/Neon (§15).

## 10. Phased implementation plan

v1 sequencing (review-approved) with A1/A2 work packages woven in.
Dependencies linear 0→8 unless stated.

**Phase 0 — Repository discovery and baseline (done by v1; re-verified for
v2 §1; verify once more at kickoff).** Confirm HEADs, no UR ratification,
GEA pin, exact build/test commands. Tests: baseline script asserting recorded
SHAs/paths. Exit: baseline re-confirmed or amended with dated deltas.

**Phase 1 — Tracker foundation and planning discipline (A1: +manifest).**
`git init` + `go.mod` (`github.com/PithomLabs/tracker`, Go ≥1.26 following
the framework floor); canonical `plans/`; project manifests with allowlisted
paths; workspace discovery + repo metadata capture; ID/provenance conventions;
**`miniapp.json` v0** (identity, Class-A local tools, web artifact ref) +
`internal/miniapp/` adapter scaffold importing framework `contract`.
Tests: discovery on dirty/clean fixtures; traversal/symlink refusal; manifest
validation; **adapter firewall test** (core packages import nothing Miniapp).
Exit: `tracker discover` truthful; manifest validates against Studio `spec`.

**Phase 2 — Generic project and roadmap foundation (A1: scoped proof).**
Generic types (§5); harvest + interpret pipeline; baseline versioning; import
Studio UR (proposed + Part II + W1 PILOT + cards deltas) and Framework
G0-roadmap untouched; Tracker self-roadmap = §10 of this doc. Tests: both
taxonomies intact; synthetic third taxonomy (quarterly OKRs) with zero core
changes; source-traceability round-trip; **banned-terms test scoped to core
dirs** (adapter exempt by path). Exit: three projects represented, core free
of project concepts.

**Phase 3 — Local evidence collection (A2: hardened executor).**
Read-only git observer, worktree inventory, file refs, doc refs; **`internal/
exec` hardened executor**: owner-authorized argv-exact command records (binary
hash-pinned at startup), no shell, isolated execution copy per run (pinned-SHA
worktree under Tracker-owned scratch, discarded after; monitored repo never
the CWD), sanitized allowlist-built env (never inherit; secrets never passed;
`GOCACHE`/`GOTMPDIR` redirected; `-mod=readonly`, `GOPROXY=off`), bounds
(timeout, output caps with recorded truncation), full provenance per run.
Tests: dirty/clean matrices; monitored repo byte-identical after every op;
unauthorized-argv refusal; discovered-command refusal (doc-proposed command
never runs without an authorization record); timeout/truncation behavior;
env-sanitization (canary secret absent from child env). Exit: `tracker
evidence <project>` shows real local evidence, all command-derived evidence
carrying executor provenance.

**Phase 4 — Engineering policy and dynamic prompts.** Unchanged from v1:
`plans/policy/v1.0.0.md` + versioning; context assembler; prompt persistence
with ID/time/hash/refs; stale detection. Tests: determinism; provenance;
stale-on-drift; injection-content quoting. Exit: traceable persisted prompt.

**Phase 5 — Coding-agent communication protocol (A1: +lifecycle demo).**
`tracker` CLI for all §6 ops; local credential auth; session/report store with
idempotency keys; MCP adapter; shared HTTP contract; **Studio lifecycle demo**:
spec-validate manifest → register app → deploy record (local) → provision /
retire round-trip with attested digest, driven through Studio's B1 surface.
Tests: CLI↔MCP parity; duplicate/interrupted/conflicting reports; invalid refs;
real agent round-trip with zero vendor-specific code; **CLI-without-Studio test**
(full loop green with Studio unreachable); lifecycle demo transcript recorded.
Exit: bidirectional agent loop + demonstrated Miniapp lifecycle.

**Phase 6 — Deterministic roadmap reconciliation.** Unchanged from v1:
item↔implementation mapping; evidence validation; claim-vs-observed split;
six-state status; deviation review queue; persisted assessments. Tests: pos/neg
matrices; unmapped-necessary-work flagged review; claim-alone-never-verified.
Exit: inspectable assessment of both real repos.

**Phase 7 — GEA dashboard (A1: artifact packaging).** `webui/` scaffold (pinned
GEA, Vite), token-faithful theme, seven read-only views on real data,
embed+serve, honesty badges; **`dist/` hashed and referenced from
`miniapp.json`** per §8. Tests: reproducible build from clean; view↔API
consistency; no-mutation audit; **artifact-digest test** (served bytes match
manifest digest). Exit: real-data dashboard, zero fabricated content.

**Phase 8 — Dogfooding and self-monitoring (A1: demo evidence).** Import
Framework + Studio baselines (proposed-flagged where true); Tracker baseline =
§10 hereof; first three-project assessment; real Tracker-dev prompt; one real
agent task through it; evidence capture; self-reconciliation under the
one-level rule (current binary assesses previous commit's artifacts only).
**Lifecycle demo evidence** (validate/register/deploy/provision/retire
transcript) ships as dogfood artifact. Exit: full lifecycle on all three
projects, limitations documented.

**Phase 9 — Hardening and extension points (identify only).** Unchanged list
(§15): GitHub/CI metadata, Box connector, more adapters, richer collectors,
scheduled assessments, history/comparison, durable workflows, Studio-hosted
graduation, container/namespace enforcement for the executor. Not scheduled;
each needs its own owner decision. Exit: extension register, POC unmoved.

## 11. Acceptance matrix (condensed)

States: P=planned, I=implemented, V=verified (evidence-observed),
A=owner-accepted. No phase advances on code alone. v1 rows kept; A1/A2 rows
added.

| Req | Phase | Commanding evidence | Min state |
|---|---|---|---|
| Workspace discovery | 1 | `tracker discover` output vs §1 baseline | V |
| Roadmap import, generic | 2 | 3-taxonomy suite green (incl. synthetic OKRs) | V |
| UR preserved, proposed-flagged | 2 | baseline record PROPOSED + source refs intact | V |
| Core/adapter firewall (A1) | 1–2 | core imports nothing Miniapp; banned-terms scoped green | V |
| Manifest validates (A1) | 1 | Studio `spec` validation pass on `miniapp.json` | V |
| Evidence collection, read-only | 3 | monitored repos byte-identical after full sweep | V |
| Hardened executor (A2) | 3 | argv-auth + no-shell + isolated-copy + sanitized-env + bounds + provenance suites; discovered-command refusal | V |
| Policy versioned | 4 | `plans/policy/` history + hash chain | V |
| Prompt persisted+traceable | 4 | record with ID/time/hash/refs before use | V |
| Bidirectional protocol | 5 | real agent round-trip transcript, CLI↔MCP parity | V |
| CLI without Studio (A1) | 5 | full loop green with Studio unreachable | V |
| Lifecycle demo (A1) | 5, 8 | validate/register/deploy/provision/retire transcript + attested digest | V |
| Failure handling | 5–6 | idempotency/stale/conflict/injection suites green | V |
| Reconciliation 6-state | 6 | pos/neg matrices; claim-alone-never-verified proof | V |
| Dashboard 7 views, read-only | 7 | reproducible build + view↔API consistency + no-mutation audit + artifact-digest match | V |
| Self-monitoring | 8 | Tracker-assesses-Tracker record, one-level rule honored | V |
| Full lifecycle demo | 8 | three-project assessment + agent task evidence | V |
| A = owner acceptance | 8 | explicit sign-off per project baseline | A (separate act) |

## 12. Security and quality strategy (A2 executor specified)

v1 security posture kept, with command execution fully specified. Read-only
observers (no fetch/pull/checkout/reset/write against monitored paths — code
review + byte-identical test); allowlisted absolute paths with symlink/
traversal rejection; env-carried credentials with redaction from
prompts/reports/evidence; untrusted-doc quoting + injection tests; local auth
with task-scoped agent identity; hash-chained records; no self-approval, no
autonomous edits, no commits/pushes, no cloud mutations, no production
credentials. Dashboard read-only.

**Hardened executor** (`internal/exec`, modeled on `hostexec`,
`sandbox/runner.go`, `gitworktree.go` bounds):

1. **Explicit authorization, not matching.** Each runnable command is an
   owner-authorized record: exact argv vector, purpose, scope, review/expiry.
   Unknown argv is refused even when the binary alone is known.
2. **No shell, pinned binaries.** `exec.CommandContext` with argv only; binary
   path resolved + SHA-256-pinned at startup (refuse on mismatch); no shell
   metacharacters possible by construction.
3. **Isolated execution copy.** Every run materializes a pinned-SHA worktree
   under Tracker-owned scratch, runs there, discards after. The monitored repo
   is never the CWD and never written — tests cannot pollute evidence sources.
4. **Sanitized environment.** Child env is built from an allowlist, never
   inherited; secrets never passed (canary-tested); `GOCACHE`/`GOTMPDIR`
   redirected to scratch; `GOFLAGS=-mod=readonly`, `GOPROXY=off`,
   `CGO_ENABLED=0` (same closed set as `sandbox/runner.go`).
5. **Bounded execution.** Per-command timeout (default 10 min), stdout/stderr
   caps with recorded truncation (never silent), fail-closed on any breach.
6. **Discovered commands never run.** Commands found in repo docs, plans, or
   prompts may be *proposed* for authorization; execution requires a manifest
   record. The discovered-command refusal test pins this.
7. **Provenance per run.** argv, binary hash, base SHA, workdir, env keys (never
   values), exit code, output hash, timestamps — attached to every
   command-derived evidence item.

Honest limitation: POC enforcement is process-level (pins, argv, env, workdir,
bounds) with no container/namespace isolation and no network-namespaces claim;
container enforcement is a §15 extension. The threat model this closes is
accidental and opportunistic execution of untrusted repo code — not a hardened
sandbox escape — and the roadmap states that plainly.

Quality: v1 suites kept (parsing/identity/traceability/genericity, read-only
proofs, git matrices, prompt suites, report suites, reconciliation matrices,
GEA checks, dogfood E2E) plus firewall, executor, lifecycle, and
artifact-digest suites above. Conventions mirrored from monitored repos
(`gofmt`/`go vet`, race-enabled `go test`, Taskfile commands, evidence-style
gate docs). Every gate records PASS with its evidence ref.

## 13. Dogfooding strategy

v1 strategy kept (review-approved), plus lifecycle demo evidence. Project 1
(Framework): harvest `docs/roadmap*.md` + ADRs + phase evidence as baseline
v0; reconcile against HEAD `f5525f7`. Project 2 (Studio): harvest UR + Part II
+ `owner-gate-results.md` + `cards/` as baseline v0, global status PROPOSED
(D-4 open); reconcile against HEAD `19cdea3`. Project 3 (Tracker): §10 hereof
is the baseline; assessment starts at Phase 8. First demo = `tracker assess`
across all three + one agent task via a Tracker prompt on Tracker itself +
recorded Studio lifecycle transcript. Real discovery and real assessment
outrank visual polish; gaps render as gaps.

## 14. Risks and unresolved decisions

v1 R-1–R-5 kept; R-6 narrowed; R-7/R-8 added; D-A superseded by D-A2.

| ID | Risk / question | Mitigation / recommendation | Owner gate? |
|---|---|---|---|
| R-1 | UR still PROPOSAL (D-4 open); Studio baseline floats | Baseline v0 flagged PROPOSED with source hashes; re-harvest on amendment | Owner acknowledges proposed-status reconciliation |
| R-2 | Monitored HEADs move daily | Phase 0 re-verification ritual; prompts pin SHAs; stale detection | No |
| R-3 | First GEA app in portfolio; API churn possible | Pin 1.5.1, keep UI conventional, isolate GEA behind `webui/` | No |
| R-4 | Roadmap interpretation needs judgment | Human approves every baseline version; harvest record keeps raw truth | Baseline approval per project |
| R-5 | Reconciliation false positives | Review-queue semantics, never auto-verdicts; tune in Phase 8 | No |
| R-6 | Tracker scope creep into platform (identity/tenancy/DB) | §9 decisions 1/3/6 firewall; Studio-hosted graduation stays §15-gated | Yes if ever proposed |
| R-7 (A1) | Adapter creeps into core (Miniapp types leaking past boundary) | One-way dependency + firewall test in CI from Phase 1; any core→Miniapp import fails the build | No (mechanical) |
| R-8 (A2) | Test-exec escape beyond process-level controls | Executor §12 + honest-limitation statement; container enforcement is §15 | Owner accepts POC threat model at D-A2 |
| D-A2 | Approve this v2 roadmap + POC boundary (§3) | Recommend approve; this is the review's required resolution gate | **Yes — this review** |
| D-B | Project manifests (allowlisted paths per repo) | Approve at Phase 1 with exact paths shown | Yes at Phase 1 |
| D-C | Baseline v0 approvals (Framework, Studio-proposed, Tracker) | Approve each at Phase 8 dogfood start | Yes at Phase 8 |
| D-D | Post-POC Studio-hosted graduation | Defer; decide on POC evidence | Later, not now |

## 15. Post-POC roadmap

POC/post-POC line clarified per A1: the POC *demonstrates* the Miniapp
lifecycle at local placement; graduation to Studio-hosted operation stays
post-POC. Ordered extensions: (1) GitHub API/CI metadata as corroborating
(never primary) evidence; (2) Studio-hosted graduation (Studio identity,
tenancy, evidence services, Neon-backed state); (3) Box/document connectors;
(4) scheduled assessments + history/comparison; (5) richer collectors
(coverage, lint, SBOM); (6) additional agent adapters; (7) durable governance
workflows (each its own workload decision, none inherited); (8) container /
namespace enforcement for the executor. §3 non-goals stay non-goals until
individually approved.

## 16. Final quality test (prompt §16 answers, v2-confirmed)

All twelve v1 answers stand; A1/A2 strengthen rather than change them:

1. **Alien taxonomy? Yes** — §5 unchanged; firewall test proves core independence.
2. **Complex roadmap preserved? Yes** — §5 preservation rules unchanged.
3. **All artifacts under `plans/`? Yes** — plus `miniapp.json` at repo root
   (the manifest is a product artifact, not a planning artifact; planning
   records stay under `plans/`).
4. **Dynamic versioned traceable prompt? Yes** — §6 unchanged.
5. **Agent reports back? Yes** — §6 protocol unchanged.
6. **Independent verification? Yes** — hardened by A2 executor provenance.
7. **Deviations without false creep? Yes** — §7 step 8 unchanged.
8. **User inspection without chat? Yes** — §8 unchanged in behavior.
9. **GEA carries Studio visuals? Yes** — plus A1 artifact packaging (§8).
10. **Self-monitoring without infinite loop? Yes** — one-level rule unchanged.
11. **Local-only POC? Yes** — lifecycle demo uses local Studio surface; no Box,
    no GitHub API, no cloud execution.
12. **First slice without waiting? Yes** — Phases 1–3 deliver before any
    baseline approval; lifecycle demo needs only the B1 surface that already
    exists.

## 17. Sources

No new external claims in v2; §17 of v1 (GEA repo, GEA `package.json`,
jsdelivr `@geajs/core` 1.5.1) still covers every external name. All A1/A2
claims trace to local files cited in §1 (findings 8–11), inspected 2026-11-29:
`contract/{doc,manifest}.go`, `registry/doc.go`, `deploy/{doc,targets}.go`,
`docs/adr/009-manifest.md`, `spec/doc.go`, `apps/{doc,lifecycle}.go`,
`server/handlers_{apps,deploy}.go`, `server/gitworktree.go`,
`hostexec/{policy,exec}.go`, `sandbox/runner.go`, `miniapps/crm-read/`.

---
*Review handoff: this file addresses both `prompt_plan_review.md` amendments
and supersedes `prompt_plan.md`. Nothing outside `plans/plan2.md` was created
or modified; both monitored repos untouched; no code, commits, or cloud
actions taken. Awaiting owner review and next instruction.*
