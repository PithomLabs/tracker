# Prompt7 execution plan — import semantics + governed source updates

Scope: prompt7's two Tracker blockers (structural/actionable
distinction; owner-gated source update) plus the G0-D3
correction. Priority ranking explicitly out. No live owner ops,
imports, approvals, or writes of any kind during implementation;
all verification on throwaway roots.

## 0A. Conditional-GO amendments (owner-ordered, incorporated pre-implementation)

1. **WP4 classifies every leaf.** All 54 genuine work headings get
   explicit `- Role: task` bullets; structural headings stay
   unmarked sections; G0-D3 is demoted to prose. Expected
   post-import counts (71 total / 54 actionable / 25 edges /
   zero warnings) must be PROVEN by actual harvest/import
   runs, never reported from expectation.
2. **Recovery is serialized and fail-closed.** D5 keeps
   event-first + atomic manifest write, and adds: per-project
   serialization of update attempts (in-process mutex +
   dedicated flock, separate inode from the ledger lock so
   appends inside can never self-deadlock); a consistency
   gate making harvest/import refuse against a stale
   manifest with the recovery action named; idempotent
   retry (same desired sources complete without duplicating
   the event). Crash tests: after event append, after
   manifest rename (torn manifest), and the fsync path.
3. **Verification boundary.** Live-ledger verify + head
   comparison are permitted read-only checks. All mutations
   and functional integration tests stay on throwaway roots.

## 0. Recon verdicts (verified against source, not assumed)

- `RoadmapItem.Kind` is written exactly once
  (`internal/roadmaps/roadmaps.go:136`, always `"section"`)
  and read only for display/evidence (`queue.go`
  Classification badge, `TaskDefined` payload copy). It has
  zero behavioral meaning — safe to leave byte-identical
  while behavior keys off a NEW field.
- `Store.WriteJSON` is plain `os.WriteFile` (no temp+rename,
  no fsync). The source-update op must implement its own
  atomic manifest write; changing `WriteJSON` globally is
  out of scope.
- No manifest-update operation exists anywhere (CLI, HTTP,
  MCP, service). Roadmap sources resolve strictly inside
  allowlisted repos (`repo:path`, escape refused).
- Assessment iterates `base.Items` (`assess.go:138`,
  `reconcile`), queue builds entries per item
  (`queue.go:114`), and task-existence checks live in
  `session.go:55`, `context.go:50,190`, `views.go:116`,
  `assess.go:312`. These are the filter points.
- RoadmapSource `Kind` is `"markdown"` everywhere; the new
  op takes paths only.

## D. Binding design decisions

**D1 — Schema: new `role` field, compat by default.** Add
`Role string json:"role,omitempty"` to `RoadmapItem` with
values `"task"` | `"section"`. Compatibility rule (the
critical invariant): ABSENT/EMPTY role means ACTIONABLE —
every historical record keeps exactly its current
assessment/queue behavior. `kind` is never read for
behavior and never rewritten. Unknown non-empty values
fail loudly at load/use boundaries, never default.

**D2 — Authoring syntax: `- Role: task|section` bullet.**
Exact case-insensitive `task`/`section`, anything else
(incl. duplicates) is an import error naming file:line.
Rationale over heading markers: no title surgery (titles
feed aliases), no bracket ambiguity, automatic exclusion
from criteria (no `criteriaRe` match), smallest parser
diff. Default: unmarked headings import as `section`;
unmarked leaves CARRYING acceptance criteria emit a
harvest/import warning ("looks actionable; add `- Role:
task`") so work never vanishes silently. Bullets beyond
the 20-criteria cap keep existing behavior.

**D3 — Service behavior: filter work, keep governance.**
Assess feeds reconcile only actionable items
(absent-role = actionable); queue skips structural
entries; `RegisterSession`/`GetContext`/`Task`/
`AcceptItem` reject structural IDs with
`not actionable` errors (prevents orphan reports and
acceptances that could never surface). Proposals may
still TARGET any item (governance needs D-items
decidable): decided-proposal logic is untouched, and a
proposal on a structural node simply yields no
deviation-review verdict (nothing assessed) while
remaining visible via open proposals/timeline. No other
verdict, staleness, coverage, or approval rule changes.

**D4 — Dependency targets must be actionable.** Import
rejects (hard error, source+target named) any edge
resolving to a structural node — this replaces the
silent-accept for that case only; all other import
warnings keep current semantics. `depends` amendments
and `coverage` task lists gain the same target check in
`applyAmendment` (unknown/absent-role counts actionable
per D1). `item` amendments stay allowed on any item
(content edits); `criteria` amendments require an
actionable task (structural nodes carry no criteria).

**D5 — Source update: harvest-validated, event-first,
atomic.** Service `UpdateSources(project, paths[],
auth)`: (1) verify exact-op grant; (2) GetProject (unknown
fails); (3) run the REAL harvest path against the proposed
sources (reuses repo/escape/readability/digest validation
verbatim — no parallel validator); (4) append
`RoadmapSourceUpdated` (new non-advancing EventType +
payload: previous/new refs+digests, op fingerprint;
vocabulary + exhaustive-table updates); (5) write the
manifest via temp-file + rename + dir fsync. Crash
recovery is deterministic: the event carries the full new
list, so a retry detects manifest≠event and completes the
write without duplicating the event (same-sources retry
returns the prior receipt). Attempts serialize per project
(service mutex + dedicated `<p>.update.lock` flock; never
the ledger lock itself, which appends take separately).
Until the manifest reflects the latest `RoadmapSourceUpdated`
event, harvest and import REFUSE against the stale manifest
with an explicit "retry update-sources" recovery error — no
consumer silently proceeds. Never touches baselines,
assessments, or history.

**D6 — CLI: `update-sources --project --sources
"r:a.md,r:b.md"`** (comma list; kind fixed markdown),
ownerCheckpoint + typed project-name confirmation (no
danger phrase — it changes no approved content). CLI-ONLY,
same as all owner ops: HTTP/MCP gain nothing (attempted-
call 404 tests).

**D7 — G0-D3: demote to section prose.** Delete the
`### G0-D3` leaf heading; fold its text as a closed-record
note into the `## G0` section body (non-heading prose is
never imported). Then re-run the WP5 scratch loop and
update the review-package counts (expect 71 items / 54
leaves / same 25 edges — G0-D3 had none and took none).

## WP1. Schema + parser + tests

`role` field; bullet parsing with error/warning rules;
structural-target edge rejection; `kind` untouched.
Tests: round-trip; old fixtures load + behave identically
(absent = actionable, asserted); unknown values fail;
fixture exercising every prompt7 §5 import case
(root/phases/leaves/closed-record/valid+invalid deps/
stable IDs/aliases/malformed markers/collisions).

## WP2. Service behavior + tests

Assess/queue filters; session/context/task/accept
rejections; amendment target checks; proposals-on-
structural visibility preserved. Tests per prompt7 §5
assessment table, all at service/domain level (no
UI-only assertions): structural absent from verdicts
and queue, children unaffected, deps block/unblock,
verify-before-accept intact, approved-baseline rules
intact, closed-record fixture never ready.

## WP3. Source-update op + tests

Vocabulary/payload/table; service op per D5 (incl.
atomic write + recovery path); CLI per D6; all prompt7
§5 persistence tests (auth, fingerprint binding,
allowlist/traversal/symlink/missing/malformed rejects,
exact-one-event audit content, hash integrity,
interrupted-update determinism (event-appended-manifest-stale
refusal + idempotent completion; torn-manifest refusal +
restore; concurrent attempts serialize without conflicting
state; fsync-path behavior verified), no baseline side
effects); HTTP/MCP 404 parity tests. Throwaway roots
only; never live.

## WP4. G0-D3 correction + full Role classification + revalidation

Apply D7 (G0-D3 to prose) AND add explicit `- Role: task`
to all 54 genuine work headings. Re-run full scratch
harvest/import and PROVE by execution (not expectation):
71 total items, 54 actionable leaves, 25 edges, zero
warnings, zero dup aliases, zero cycles. Update the
review-package numbers.

## WP5. Docs + implementation report

Markdown `Role:` syntax + source-update docs (DEV/
AGENTS surgical notes); `plans/` report per prompt7
§8 (root causes, files, schema/compat decisions,
exact future source-update command, test evidence +
skips, recovery behavior, G0-D3 status, limitations,
priority follow-up note). Decisions appendix entry.

## WP6. Gates and final response

`gofmt`, `go vet ./...`, full suite, race on
touched packages, GEA build untouched (no UI
changes). Live projects: `ledger-verify` + head
comparison as explicitly permitted READ-ONLY checks
(no live mutations of any kind anywhere in this
assignment) proving heads unchanged +
zero-new-owner-events, plus diff inspection. Final response in
prompt7's six-bullet format, stating plainly
whether the candidate is now technically importable
as a proposal (expected: yes on collisions-fixed
source, pending owner review + the source-update
op) and the remaining manual owner decision.

## R. Risks, non-goals, open questions

Risks: (1) Role-bullet vs criteria interplay —
mitigated by construction (no regex overlap) +
dedicated tests. (2) Old-baseline behavior drift —
mitigated by absent-means-actionable + fixture
tests. Non-goals: priority ranking (recorded
follow-up only); UI changes; kind repurposing;
production auth; any live mutation. Open questions:
none blocking — Task()-errors-on-structural and
CLI-only source updates are decided above with
rationale; proceed on approval.
