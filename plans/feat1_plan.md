# Feat1 plan — back navigation for link-driven views

Request: after clicking any link, a back button returns to the
previous UI display. No implementation until approved.

## 0. Current state (verified)

- Location = `store.view` + `store.project` + `store.selectedTask`
  (`webui/src/store.js`). No history exists anywhere.
- `showTask(id)` (every task-ID link in Overview/Queue/Roadmap/
  Assessment/Deviations/Activity) sets `view='task'` — a
  dead end: only the nav rail escapes, losing context.
- `select(view, project?)` (rail, pickers, Portfolio cards)
  also changes location with no trail. Note: it clears
  `selectedTask` only on project change.
- `showPrompt(id)` renders inline (`<pre>`, same view) —
  no navigation, no back needed. No back affordance exists.

## D1. Design: location stack + contextual back button

- Store gains `history = []` of `{view, project,
  selectedTask}` (cap 20, oldest dropped). `select()` and
  `showTask()` push the CURRENT location before changing it,
  only when the new location differs (same-view re-clicks
  and project re-selects push nothing).
- `goBack()` pops: restores view + project (+ `selectedTask`
  and a `taskDetail` refetch when the restored location is
  a task); project restore reuses the existing
  `loadBaseline`/`loadProject` path. Empty stack = no-op.
- UI: a `← Back` button in the Task Detail header (label
  includes the previous display name, e.g. `← Back to
  Queue`), plus the same button on any view reached via
  `select()` with a non-empty history (Portfolio→Overview
  card jumps). Hidden when history is empty. No forward
  stack; new navigation after back simply pushes (standard
  linear history).
- Browser chrome back button stays out of scope (no hash
  routing; recorded follow-up, not this feature).

## WP1. Store history + button

`store.js`: `history` field, push-on-navigate in
`select`/`showTask`, `goBack()` with task refetch and
project reload. `views.jsx`/`app.jsx`: back button
component following D-impl-11 (sole-child spans,
string keys, no `d`/`e`/`val` params, store-path
binding). `styles.css`: one rule reusing the existing
button look. Exit: unit-shape review + GEA build green.

## WP2. Browser verification + gates

Headless-Chromium probes on a throwaway root, zero
console/page errors: queue→task→back lands on Queue
with identical buckets; roadmap→task→back; attention
link→back; portfolio→overview→back; task→task
(chained IDs) unwinds in order; back hidden on fresh
load; project-switch back restores prior project data.
Then `gofmt`/`go vet`/full suite/race (untouched, must
stay green), GEA build, GET-only + read-only DOM
re-audit. Exit: all probes pass with screenshots.

## R. Risks, non-goals, open questions

Risk: `select()`'s same-project task residue (it keeps
`selectedTask`) — back-restore sets all three fields
explicitly, sidestepping it. Non-goals: forward button,
browser-history integration, deep-linkable URLs,
persisted history. Open questions: none — scope is the
Task Detail + card-jump back button as specified.
