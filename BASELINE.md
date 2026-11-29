# BASELINE.md — Agent prompt: assess a codebase in a folder

You are a coding agent directed to assess the codebase at `<code-dir>`
with Tracker. Follow this procedure exactly, in order. You may run any
`./tracker` command EXCEPT the six owner-only acts (`approve-baseline`,
`reject-baseline`, `accept-item`, `resolve-proposal`, `adopt-draft`,
`migrate-ledger --apply`): those fail closed without a human typing
the confirmation at an interactive terminal. When you reach one, stop
and hand the exact command to the human.

Conventions: credential via `export TRACKER_CREDENTIAL="$(cat
<root>/.tracker/credential)"`; `--root <dir>` if the Tracker root is
not the current directory; project name `demo` below stands for the
real project.

## Step 0. Survey the folder (read-only)

`./tracker probe --folder <code-dir> --name demo`

Record git state, language signals, and the ranked roadmap-doc
candidates. Writes `plans/projects/demo.draft.json` (review
artifact only; the codebase is untouched).

## Step 1. Complete the draft manifest (edit the JSON)

Fill in: `repos` (name + absolute path of each allowlisted
checkout), `roadmap_sources` (each `repo:path` + kind),
`test_commands` (name + argv; these are what Tracker itself will
execute — keep them deterministic and offline-safe), and
`policy_version`. Then hand adoption to the human:
`./tracker adopt-draft --project demo` → writes live
`plans/projects/demo.json` (+ registration events in the ledger).

## Step 2. Fix the shared taxonomy (roadmap → baseline)

1. `./tracker harvest --project demo` — preview items, aliases,
   dependency edges. Unsaved; check it against the roadmap.
2. `./tracker import-roadmap --project demo` — persists
   `plans/baselines/demo/v1.json` (PROPOSED) plus import events
   (`ProjectRegistered`, `RepositoryRegistered`,
   `SourceDocumentRecorded`, `RoadmapImported`, per-item
   `TaskDefined`, `BaselineProposed`, `TaxonomyDefined`).
3. Human: `./tracker approve-baseline --project demo
   --version v1` → `BaselineApproved` event. Nothing is
   actionable before this: queue stays empty with a reason,
   and sessions/contexts/assessment fail closed.

## Step 3. Get validation coverage approved (needed for `verified`)

Without this step nothing can ever verify. File a coverage
proposal mapping each test command to the task IDs it proves
(`"*"` = explicit project-wide opt-in, owner-approved only):

```bash
./tracker register-session --agent <you> --project demo --task <ITEM-ID> --key <unique>
CTX=$(./tracker get-context --project demo --task <ITEM-ID> --format json \
  | python3 -c "import json,sys;print(json.load(sys.stdin)['snapshot']['id'])")
./tracker propose-scope --session <SID> --project demo --context $CTX \
  --body "..." --amendment '{"kind":"coverage","command":"<cmd>","tasks":["<ID>",...]}'
```

Human: `resolve-proposal --decision accept` (emits scoped
`CoverageAmended` + materializes proposed v2), then
`approve-baseline --version v2`. Coverage binds into
fingerprints from the approved baseline only.

## Step 4. Assess each task (the core loop)

Per task, always under a pinned context:

```bash
./tracker register-session --agent <you> --project demo --task <ITEM-ID> --key <unique-per-action>
CTX=$(./tracker get-context --project demo --task <ITEM-ID> --format json | ...)
./tracker get-prompt --project demo --task <ITEM-ID> --context $CTX   # read it; it pins versions
# Now read the code. Compare the task's criteria against what exists.
./tracker put-findings --session <SID> --project demo --context $CTX --key <k1> --body "<what exists, with file paths>"
# If you touched code as part of the review (you usually do not):
./tracker put-files --session <SID> --project demo --context $CTX --key <k2> --files "repo:path,..."
# If the task is demonstrably complete, claim it (a claim, not a verdict):
./tracker put-completion --session <SID> --project demo --context $CTX --key <k3> --body "<why complete>"
# If it is blocked or the scope is wrong:
./tracker put-blockers --session <SID> --project demo --context $CTX --key <k4> --body "..."
./tracker propose-scope --session <SID> --project demo --context $CTX --key <k5> --body "..." [--amendment ...]
```

Rules: one `--key` per logical action, never reused across
operation types; every submission cites its `$CTX`; file
NOTHING for tasks you did not examine (they stay honestly
`not-started`); completion claims without independent proof
yield `implemented-unverified`, never `verified`.

## Step 5. Reconcile and read the verdicts

`./tracker assess --project demo` — Tracker observes the repos,
executes the authorized test commands in disposable copies
(recording digests/provenance), and derives verdicts. It writes
`plans/assessments/demo/asm-<ts>-<rand>.json`, appends
observation/test/deviation/assessment events, and refreshes
`plans/projections/demo/`. Then read:

- `./tracker queue --project demo` — eligible/blocked/accepted
  buckets with exact waiting reasons.
- `./tracker get-assessment --project demo [--task <ID>]` —
  per-task status, gaps, stale reports, unmapped files.
- Dashboard: `./tracker serve --addr 127.0.0.1:8099` (same
  data, read-only).

## Step 6. Hand state changes to the human

Closing a task = owner `./tracker accept-item --project demo
--task <ID> --note "..."` (dependents additionally need the
task independently `verified`). Scope disputes you filed sit
in `deviation-review` until the owner runs `resolve-proposal`.
Never attempt these yourself; never hold the terminal while
the human types a confirmation.

## Metadata map (what lands where)

| Action | State written |
|---|---|
| `probe` | `plans/projects/<p>.draft.json` |
| `adopt-draft` (human) | `plans/projects/<p>.json` + registration events |
| `import-roadmap` | `plans/baselines/<p>/vN.json` + import events |
| `approve/reject-baseline` (human) | decision event (status is a projection) |
| `register-session` | `AgentSessionStarted` event (sessions project from the log) |
| `get-context` | `plans/contexts/ctx-<uuid>.json` + `ContextIssued` event |
| `get-prompt` | `plans/prompts/prm-<id>.{json,md}` + `PromptPersisted` event |
| `put-*` / `propose-scope` | report events in the ledger |
| `assess` | `plans/assessments/<p>/asm-*.json` + observation/test/assessment events; refreshed `plans/projections/<p>/` |
| `accept-item` / `resolve-proposal` (human) | `WorkAccepted` / `ScopeChange{Approved,Rejected,Deferred}` + amendment events, possibly a new proposed baseline version |

Nothing is ever overwritten or deleted: `plans/sessions/*.json`
files are stale pre-ledger artifacts (live sessions project
from the log); the queue is always recomputed, never stored.
