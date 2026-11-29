# Dashboard UX implementation report (prompt3.1)

Backend track (P1–P4, P6) completed first with parity proven; this file
covers the dashboard track (U1–U4). All verification below was executed,
not asserted; probe scripts live in `/tmp` (throwaway), the lab runbook
is committed at `plans/execution/dashboard-e2e.sh`.

## 1. Existing interface inspected

The pre-work dashboard (`webui/src/`, GEA 1.5.1 + plugin 1.5.0, Vite
8.4.0) served Portfolio, Projects, Roadmap, Assessment, Deviations,
Activity, and Plans views from `GET /v1/discover|baselines|baseline|
assessment|activity|prompts|prompt` through a single `DashboardStore`
(`webui/src/store.js`). Navigation is nav-button clicks calling
`store.select()`; there is no hash routing. Auth is the
`X-Tracker-Credential` header with a sessionStorage-cached token. The
bundle contains exactly one `fetch` (headers-only GET). Favicon is the
inline empty `data:,` link, so no favicon 404 exists.

## 2. Information-architecture changes

- Portfolio stays the landing index (one card per project: baseline
  version/status + assessment counts).
- New per-project Overview landing: Governance, Execution health, Next
  available work, Needs attention, Blocked, Repositories, Recent
  history. Project picker (miniapp/miniapp-studio/tracker buttons).
- Projects view removed; its content folded into Overview's
  Repositories section (branch@head, clean/dirty, inspected-at).
- New Queue view: ready / in-progress / waiting / accepted buckets in
  roadmap order, waiting reasons, state badges, classification tags.
- New Task Detail view: not in nav; reached by clicking any linked ID
  (queue, roadmap, assessment, attention, deviations, activity). Shows
  criteria, direct + transitive dependencies, reports, evidence, gaps,
  blockers, proposals, deviations, stale reports, acceptance history.
- Decisions feed absorbed into the timeline endpoint; no separate feed.

## 3. Screens and components revised

`webui/src/views.jsx`: added `Overview`, `QueueView`, `TaskDetail`;
kept `Portfolio`, `Roadmap`, `Assessment`, `Deviations`, `Activity`,
`Plans` with binding fixes. `webui/src/store.js`: added queue/status/
task/timeline fetches plus derived fields (`projectRows`,
`deviationRows`, `queueReady/Progress/Waiting/Accepted/Top/Counts`,
`projectDeviations`, `attention`, `projStatus`, `taskDetail`,
`timeline`), all per D-impl-11 rule 4. `webui/src/app.jsx`: nav gains
Overview/Queue entries; error line wrapped. `webui/src/styles.css`: one
`@media (max-width: 700px)` block (rail becomes a top bar, tables and
sections scroll internally) — 390px viewport verified at 0px page-level
horizontal overflow.

GEA rules learned and now recorded in D-impl-11 (5)–(8): string-only
list keys, sole-child interpolations (each `{obj.prop}` wrapped in its
own element), atomic callback renames, and server field names verified
against live endpoints (`sequence`, `unmapped_changes`,
`stale_reports` were all caught wrong and fixed, then the full view
field list was audited against Go struct tags).

## 4. Data sources and service contracts consumed

New read endpoints (P2, unchanged by dashboard work): `GET
/v1/queue?project=`, `/v1/status?project=`, `/v1/task?project=&task=`,
`/v1/timeline?project=&limit=`. Reused: discover, baselines, baseline,
assessment, activity, prompts, prompt. Queue eligibility stays
approved-baseline-members-only; verified-unaccepted renders under
in-progress; waiting reasons come from the service verbatim
(prerequisite acceptance, unresolved blockers, open proposals).
Attention kinds derive from entry fields (`blockers`,
`has_proposal`, else waiting) plus setup state, stale reports, and
unmapped changes. No new endpoints were added for the dashboard.

## 5. Minimal read-only backend/API changes

No write paths changed; three read-path defects found by E2E (also
logged as D-impl-15):

- `ListBaselines` returned manifest import-time status; now overlays
  the ledger decision via `baselineDecision` (same source as
  `GetBaseline`). Regression assertion added to `TestImportApproveLatest`.
- Reconcile treated decided (rejected/deferred) proposals as open, so
  owner decisions never cleared deviation-review. `reconcile.Inputs`
  gains `Decided` from the existing `decidedProposals` helper; decided
  proposals remain evidence. Extended `TestResolveRejectDeferNoop`.
- Latest-assessment selection sorted filenames; same-second IDs order
  randomly. `GetAssessment`, `Status`, and context snapshots now share
  `latestAssessmentName` ordered by (`CreatedAt`, name). New
  `TestLatestAssessmentSameSecond` pins anti-chronological names.

## 6. Tests and validation evidence

Gates (all observed green in-session):
`gofmt -l` clean; `go vet ./...` clean; `go test -count=1 ./...` all
packages ok; `go test -race` on `internal/ledger` + `internal/service`
ok; `ledger-verify` OK for miniapp (120 events), miniapp-studio (59),
tracker (47); `TestQueueParity` ok; dogfood `./tracker assess -project
tracker` ok (19 items); GEA `npm run build` ok; bundle audit: the only
`fetch` is headers-only GET, no POST/PUT/DELETE, no XHR; DOM audit:
zero `input`/`textarea`/`contenteditable` nodes.

Nine §7 states via `./plans/execution/dashboard-e2e.sh` (throwaway
root, snapshots A–G) with per-stage headless-Chromium probes
(system Chrome + Playwright, credential via sessionStorage):

- A: imported-unapproved — gov `baseline v1 (proposed)`, health total
  0, attention "nothing is actionable". 3/3, 0 errors.
- B: ready + blocked chain + multi-repo — buckets 3/0/2/0 identical to
  `tracker queue` CLI; waiting reasons name TRK-LAB-0002/0003; repos
  show clean master@hash and dirty master@hash. 6/6, 0 errors.
- C: reported-complete + verified + failing tests — 0002 `verified`
  with completion report; 0004 `implemented-unverified` with gaps
  "completion claim not independently verified" and "failing tests
  reported". 6/6, 0 errors.
- D: accepted-unblocking — buckets 2/1/1/1 identical to CLI; 0002 in
  accepted; Task Detail Acceptance block shows owner note "looks
  good". 4/4, 0 errors.
- E: blocked + open proposal + unmapped — deviations rows for 0003
  (`blocked`, "open blockers reported") and 0004 (`deviation-review`);
  unmapped row `(unmapped)/review/dirty:newfile.txt`; queue 0004
  "open scope proposal under review". 5/5, 0 errors.
- F: rejected + deferred — timeline shows ScopeChangeRejected and
  ScopeChangeDeferred; buckets 1/1/2/1 identical to CLI; attention no
  longer claims unactionable. 3/3, 0 errors.
- G: amendment accepted — gov `baseline v2 (proposed)` + `setup:
  approved`; attention "baseline v2 proposed, awaiting owner review
  (queue runs on approved v1)"; timeline ScopeChangeApproved; task
  0004 shows Stale reports + "predate a governance amendment". 5/5,
  0 errors.

Dev-root regression sweep (all 9 views incl. click-through to Task
Detail): 15/15 content assertions, 0 console/page errors, at 1440px;
empty-project states (registered, no baseline/assessment/history)
verified 9/9 on a throwaway project (removed afterwards); narrow
390px layout inspected via screenshot.

## 7. Remaining limitations

- `/v1/status` reports the newest baseline version while `/v1/queue`
  runs on the approved one, so post-amendment the gov line reads e.g.
  `baseline v2 (proposed)` with `setup: approved` beside a queue
  labelled v1. Each endpoint is faithfully rendered; reconciling them
  is a service-contract decision, deliberately untouched here.
- `/v1/assessment` (and baseline/task) 400 on absent data by pinned
  contract (`internal/http/http_test.go`); the UI avoids the doomed
  requests via the status presence oracle instead.
- Repoless projects never appear in the UI picker (project list
  derives from discover rows); roadmap-only tracking without repos is
  CLI-visible only.
- Queue waiting on a task whose prerequisite sits in a proposed newer
  baseline is not modelled; eligibility follows the approved baseline.
- Screenshots and probe scripts from this run are throwaway (`/tmp`);
  the durable reproduction is the runbook plus the committed Go tests.
