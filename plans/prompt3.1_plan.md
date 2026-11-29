# Plan: Dashboard UX Consolidation (prompt3.1, merged with prompt3)

| Field | Value |
|---|---|
| Status | PLAN — no implementation authorized; awaiting owner go |
| Sources | `plans/prompt3.1.md` (overview/UX addendum) consolidated with `plans/prompt3_plan.md` (backend: deps, queue service, concurrency test) |
| Baseline | Append-only governance per `plans/execution/append-only-governance-result.md`; dashboard as built (428 lines across 6 files, 7 views, 7 GET endpoints, browser-verified) |
| Output doc | This file (`plans/prompt3.1_plan.md`), the single consolidated plan |

## 0. Consolidation map (what lives where)

prompt3.1 assumes prompt3's backend ("new or forthcoming dependency-aware
task queue") and partly overlaps prompt3_plan's P5 (minimal overview).
This plan merges them without duplication:

- **Backend track (prompt3 P1–P4 + P6) carries over unchanged** from
  `plans/prompt3_plan.md`: dependency validation (D1–D4), queue service +
  adapters (D2/D7), staleness proof, committed concurrency test. Not
  re-specified here; that file remains the backend authority.
- **Dashboard track (prompt3 P5) is superseded by §2 below**, which fully
  replaces it: project Overview landing, Queue view, Task Detail view,
  revised IA, timeline/history, repo health. No other file changes.
- **New backend deltas the dashboard needs** (minimal read-only additions,
  specified in §1): queue payload fields, `GET /v1/status`, `GET
  /v1/task`, `GET /v1/timeline` (this one endpoint absorbs prompt3 P5's
  proposed `/v1/decisions` via a kinds filter — one endpoint, not two).
- **Order is binding:** backend first (queue API must exist and pass
  parity), dashboard second. The dashboard consumes only finished,
  tested service contracts.

Verified in-tree during inspection: 7 views (Portfolio, Projects,
Roadmap, Assessment, Deviations, Activity, Plans), store-driven with
module-scope singleton, class root component, conditionals + direct
store-path `.map()` only; zero `queue|readiness|eligible` in Go source
(queue genuinely absent); GEA 1.5.x constraints from D-impl-11 hold, with
one refinement — destructuring works in pure-JS callbacks (Portfolio's
`Object.entries(c).map(([s, n]) => ...)` renders) and breaks only in
JSX-returning callbacks and component params; the safe rule stays
absolute (no destructuring in any render path).

## 1. Key decisions (dashboard track)

**D8 — Information architecture.** Landing becomes per-project
**Overview** (project picker, default first project). **Portfolio** stays
as the cross-project index with health rollups linking into Overview.
**Queue** is one new full view. **Task Detail** is reachable only via
links (no nav entry) to avoid nav bloat. **Projects is folded** into
Overview's repo-health section and removed as a view. Roadmap,
Assessment, Deviations, Activity, Plans stay as audit depth with
cross-links to Task Detail. Net nav: Portfolio, Overview, Queue,
Roadmap, Assessment, Deviations, Activity, Plans (8 items, was 7).

**D9 — Overview sections (all read-only, all from service data).**
Identity/governance (name, repos, approved baseline + taxonomy/policy
versions, ledger seq + gov rev, latest assessment, setup state, with
proposed-vs-approved badging); execution-health counts across the
derived states (never a lone completion percentage); next-work top-N
from the canonical queue op; blocked summary with prerequisite IDs;
evidence/verification summary (reported vs observed vs verified vs
accepted, stale reports, gaps, deviations); needs-attention list
(proposals, pending acceptances, blockers, failures, deviations, stale
contexts, unapproved baselines — each with reason + link); recent
timeline; repo health (branch/HEAD/freshness/drift, visually separated
from governance state).

**D10 — Task Detail (linked, not nav).** One route rendering: description
+ criteria + taxonomy classification; direct + transitive deps (from the
validated graph); derived lifecycle state with its explanation (evidence
refs, gaps); sessions + reports; observed files + test results; open
blockers/proposals/deviations; context snapshots + staleness flags;
acceptance history. All from a single aggregation endpoint (below).

**D11 — Minimal backend additions (read-only, composition only).**
(1) Queue entries carry: id, title, classification (native kind),
outcome (scope excerpt), prerequisite list with per-prerequisite state,
blockers, execution sub-state — extends prompt3 P2's payload, no new
logic. (2) `GET /v1/status?project=` — head seq/gov, baseline +
taxonomy + policy versions, latest assessment id/time, setup state.
(3) `GET /v1/task?project=&task=` — the Task Detail aggregate, composed
only from existing service reads. (4) `GET /v1/timeline?project=
[&kinds=][&limit=]` (default 30, max 200) projecting decision,
assessment, session, report, observation, deviation, and acceptance
events newest-first; full per-event history stays in `ledger-log` CLI.
No other endpoints; no writes; no frontend-owned state.

**D12 — GEA rules are binding on all new UI code.** D-impl-11 stands:
no destructuring in render paths, store-path-only template binding
(derived arrays/objects computed into store fields), descriptive
callback params (never single letters after the `d` compiler bug),
class root component. New views follow the proven Portfolio/Activity
shapes, not new patterns.

## 2. Work plan (consolidated)

**Backend track — prompt3 P1–P4 + P6, unchanged.** Execute
`plans/prompt3_plan.md` §2 (dependency validation, queue service +
adapters, staleness proof, committed concurrency test) verbatim, with
two deltas from §1 above: P2's queue payload carries the D11 field set,
and the new read endpoints land alongside P2 (`/v1/queue`,
`/v1/status`, `/v1/task`, `/v1/timeline`, each with content tests).
Exit: backend gates green plus queue parity proven.

**U1 — Overview landing + IA.** Restructure Portfolio into the
per-project Overview (§D9 sections, project picker), keep Portfolio as
index, fold Projects into repo health (view removed), add Queue view,
add linked Task Detail view, wire cross-links (IDs → task, blocked →
prerequisites, decisions → evidence). Store gains queue/status/task/
timeline fetches; all derived lists computed into store fields per D12.
Exit: builds clean; every section renders from live service data.

**U2 — Queue + Task Detail depth.** Full queue rendering (ready /
in-progress with sub-states / waiting-blocked with reasons / accepted,
roadmap order); Task Detail per D10 with dependency chains, evidence
breakdown (reported/observed/verified/accepted), staleness, and
acceptance history. Exit: scripted fixtures exercise every bucket and
every detail block.

**U3 — Polish + states.** Loading/empty/error/success states per new
surface (matching existing conventions); desktop + 390px-viewport
checks; no-mutation bundle audit (no POST/PUT/DELETE) and read-only DOM
check (no inputs writing state); favicon/console-error cleanliness.
Exit: zero console/page errors on every view in headless Chromium.

**U4 — E2E + docs + result.** The nine representative states from
prompt3.1 §7 built as fixtures/live flows (unapproved baseline, ready
tasks, blocked chains, reported-complete, verified-awaiting-acceptance,
accepted-unblocking, rejected/deferred proposals, stale/deviations,
multi-repo); agreement checks (counts, statuses, queue, blocking
reasons vs service truth); full gates (`gofmt`, `go vet ./...`,
`go test -count=1 ./...`, race on ledger/service, ledger-verify,
parity, dogfood assessment, dashboard smoke). Docs: README/DEV updates,
decisions entry, `plans/execution/dashboard-ux-result.md` per prompt3.1
§8 (7 sections). Exit: definition of done demonstrated, not asserted.

## 3. Validation plan (prompt3 §5 + prompt3.1 §7, merged)

Backend: prompt3_plan §3 unchanged (dependencies incl. authority and
byte-identical reject/defer; queue classification/exclusion/IDs/
reactivity/determinism/parity; staleness incl. downstream; committed
concurrency test; full suite). Dashboard: the nine §7 states built and
screenshotted; counts/statuses/queue/blocking-reasons diffed against
service results; reported/observed/verified/accepted visually distinct
(spot-checked in pixels); read-only proven by bundle audit + DOM check;
existing views regression-checked; loading/empty/error/success states
visited; 1280px + 390px layouts inspected. No check claimed without
execution.

## 4. Risks, non-goals, open questions

**Risks.** (1) New-endpoint creep — capped at the four in D11; anything
else reuses existing GETs. (2) GEA template pitfalls on new views —
mitigated by D12 plus per-view headless render checks during U1/U2, not
after. (3) Overview density vs compactness — the §D9 section list is a
ceiling; cut, don't add. (4) Backend-first discipline — dashboard work
starts only on a green, parity-proven queue API.

**Non-goals.** prompt3 §6 stands in full (no database, second store,
sprints/Kanban, estimates, assignment, autonomous decisions, push/chat,
Miniapp/Studio concepts in core, monitored-repo writes, commits), plus
prompt3.1's: no new views beyond Queue/Task-Detail, no charts beyond
counts, no approval/acceptance/edit controls anywhere in the UI, no
framework or component-library changes. No WP0–WP8 redesign; no
adversarial review in this task.

**Open questions.** None — inspection plus the two prompts settle every
material choice; sequencing and IA conflicts are resolved in §0/D8. This
consolidated plan needs only the owner's go.
