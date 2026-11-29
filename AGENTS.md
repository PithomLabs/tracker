# AGENTS.md — Tracker internals and mechanism spec

Audience: coding agents that drive Tracker, report into it, or review
work against it. This file is normative about HOW Tracker works; the
code is the final authority where they differ.

## 1. Background: what Tracker is

Tracker is a local-first engineering-governance and observability
service. It serves versioned task context to coding agents,
independently reconciles repositories against an approved roadmap,
and keeps the score and the record. Generic Go core: no project
taxonomy is hardcoded — every project brings its own roadmap
markdown, and Tracker derives task IDs, titles, criteria, and
dependency edges from it.

Three roles, strictly separated:

- **Agents** (implementation, review, director) propose and report.
  Reports are timestamped claims bound to a context snapshot. Agents
  can never approve, accept, resolve, adopt, or migrate — the owner
  commands fail closed without an interactive human checkpoint.
- **Tracker** observes (read-only repo inspection), executes the
  project's authorized test commands itself in disposable copies,
  and derives per-task verdicts by reconciling claims against
  independent evidence. It decides nothing; verdicts are pure
  functions of evidence.
- **The human owner** makes every governance decision (approve /
  reject baselines, accept work, resolve proposals, adopt drafts,
  apply migrations) at an interactive terminal, typing the
  confirmation for the displayed operation fingerprint.

Core data flow: roadmap → versioned baseline (proposed, then
owner-approved) → agent sessions + pinned contexts → reports →
independent evidence → assessment verdicts → dependency-aware
queue → read-only dashboard. History is a per-project append-only
hash-chained JSONL ledger; corrections are new events, never edits.

Trust boundary (POC, stated honestly): the checkpoint stops normal
agent processes and scripts. It does not stop a malicious program
running as the same OS user (pty driving, in-process calls, file
edits), and local files are trusted — hash verification detects
accidents and byte corruption, not same-UID truncation or
recomputed-hash forgery. No sandbox isolation is claimed; test
commands run as ordinary local processes in disposable copies.

## 2. Repository and runtime layout

- Go module `github.com/PithomLabs/tracker`, binary `./tracker`
  (`go build -o tracker ./cmd/tracker`). CLI is canonical;
  `internal/service/` is the shared logic all adapters call.
- Adapters: CLI (`cmd/tracker/`), MCP over stdio (`mcp-serve`,
  8 agent tools, no owner routes), HTTP+dashboard (`serve`).
- Dashboard: `webui/` (GEA) builds into the embedded bundle; it
  is read-only (one headers-only GET `fetch`, zero inputs) and
  owns no start path beyond `serve`.
- Tracker root = the checkout (override with `--root DIR`).
  State lives under `plans/`: `projects/`, `baselines/`,
  `assessments/`, `sessions/`, `contexts/`, `prompts/`,
  `policy/`, `ledger/<project>.jsonl`, `projections/`,
  `records/`, plus planning docs. Credential:
  `.tracker/credential`, presented as `--credential` or
  `TRACKER_CREDENTIAL` (uniform auth for all commands except
  `version`/`init`).
- Monitored repositories are read-only by construction: git
  observers use read-only verbs; harvest/probe only read; test
  commands run in disposable copies (clone at pinned HEAD +
  worktree overlay incl. untracked/deleted/renamed, plain-copy
  fallback) with pre/post snapshots recorded per run.

## 3. Identity, sessions, and idempotency

- A **session** (`register-session --agent --project --task --key`)
  binds one agent to one task. IDs look like
  `ses-YYYYMMDD-<hex>`; reports under it are `<session>-<NNN>`.
- Every mutating submission takes `--context` (a snapshot ID)
  and an optional `--key` idempotency key. Same key + same
  operation returns the original receipt (`ErrDuplicate`
  semantics from deterministic event IDs); reusing a key
  across operation types is an explicit conflict error.
- Reports (`put-plan|progress|files|tests|blockers|findings|
  completion`, `propose-scope`) append ledger events
  (`Agent*Submitted`, `ScopeChangeProposed`,
  `CompletionClaimSubmitted`) AND report files under
  `plans/sessions/`. Reports validate session project/task
  match and snapshot existence.

## 4. Roadmaps, baselines, taxonomy, dependencies

- `harvest` parses roadmap markdown (sections → items) without
  saving; `import-roadmap` persists version `vN` as PROPOSED.
  Item IDs are `TRK-<PROJ>-<NNNN>`; aliases are digit-bearing
  title tokens used for dependency resolution.
- Item role is explicit: a `- Role: task` bullet marks actionable
  work; unmarked headings import as `section` (organizational,
  never assessed/queued/statused). Unknown or duplicate Role
  markers fail the import; unmarked criteria-bearing headings
  warn. Absent role on historical records means actionable.
- Dependency edges come ONLY from `Requires X` criteria bullets
  (bare `Depends on`/`Blocked by`/`Needs` bullets never become
  criteria and resolve nothing), matched against digit-bearing
  aliases (first-wins, silent on collision — keep depended-upon
  aliases unique); unresolvable mentions warn, never invent.
  Edges targeting structural nodes are import errors.
  `internal/depgraph` validates (self/dup/unknown/cycle) and
  computes deterministic transitive closures.
- A baseline pins items, criteria, dependency edges, repo
  states, sources, and the validation-coverage map. Import
  seeds empty coverage. Baselines are immutable files;
  approval/rejection lives in ledger projections
  (`baselineDecision`, latest decision wins).
- Amendments (`propose-scope --amendment`, kinds: `item`,
  `criteria`, `depends`, `taxonomy-term`, `taxonomy-mapping`,
  `scope-note`, `coverage`) validate structurally at submit
  time. Owner `resolve-proposal accept` applies events and
  materializes a NEW PROPOSED version (never mutates);
  reject/defer record the decision with no application.
  Structured amendments are CLI-only by explicit pinned
  contract; HTTP/MCP accept note-only proposals.
- Taxonomy (`TaxonomyDefined` v1 + `TaxonomyAmended` new
  terms) and policy are live-read governance inputs, not
  baseline-gated; their changes take effect (and stale)
  immediately.

## 5. The approved baseline is the operational baseline (F-04)

Assessment, contexts, fingerprints, staleness, task detail,
queue, evidence diff-bases, and session registration ALL
resolve the approved baseline. With no approved baseline,
`queue` returns a reason with empty entries while `assess`,
`get-context`, registration, and task detail fail closed.
`status` reports both concepts explicitly: `baseline_version`
/ `baseline_status` (approved effective, empty if none),
`approved_baseline`, `newest_baseline` / `newest_status`
(visible proposal, never effective). Approving a newer
version flips every consumer together (its approval event
stales prior contexts, by rule).

## 6. Contexts, fingerprints, and staleness

- `get-context` issues an immutable snapshot (UUID file +
  `ContextIssued` event) pinning project, task, ledger seq,
  gov revision, fingerprint, taxonomy/policy/roadmap/baseline
  versions, and repo states. `get-prompt` assembles (and
  persists idempotently) the task prompt for that snapshot.
- The fingerprint hashes task content (title/scope/kind/
  criteria), TRANSITIVE dependency ID/title/criteria, live
  taxonomy version+SHA, policy version, the task-relevant
  approved-coverage digest, and in-scope governance decision
  IDs. Repo states and version labels are deliberately
  excluded.
- A report is stale when its snapshot fingerprint mismatches
  the recomputation, or when a staleness-signaling event
  newer than the snapshot applies (project-wide, the task, or
  its transitive closure). Signaling events are advancing
  types EXCEPT establishment/observation
  (`TaskDefined`, `RoadmapImported`, `TaxonomyDefined`) — a
  bare proposal never invalidates; decisions, amendments,
  approvals, and live policy/taxonomy changes do.
- Stale reports stay visible as evidence but never advance a
  verdict. Empty snapshot IDs (pre-context history) are
  grandfathered as valid; a deleted snapshot file currently
  also reads as valid (known F-14 limitation, deferred).
  Vanished tasks stale their
  reports instead of failing assessment.

## 7. Independent verification (F-02): claims never verify

- Agent `put-tests` exit codes are claims and supporting
  information only. A task becomes `verified` ONLY when: (a)
  required files/completion evidence exists, (b) at least one
  Tracker-executed validation covering the task passed, (c) no
  covering independent validation failed, (d) the passing run's
  worktree digest matches the assessed state, (e) scope/context
  constraints hold. Otherwise `implemented-unverified` with
  the exact gap (no covering validation / failure named /
  digest mismatch / claims-are-not-evidence).
- `RunTestCommands` executes the project's authorized
  `test_commands` (first repo only; suggested commands require
  prior owner confirmation) in the disposable copy and records
  `ExecRecord`s: name, argv, workdir, exit code, output hashes,
  isolation/source flags, executor (`tracker-assess`), repo
  HEADs, and the `worktree_digest` — a deterministic content
  hash over the effective copy (.git excluded, symlinks hashed
  as readlink text, never followed, 50k-file bound).
- Coverage (`validation_coverage` in the baseline: command
  name → task IDs, `"*"` = explicit owner-approved
  project-wide opt-in) maps runs to tasks. Absent entry =
  run verifies nothing. Coverage changes flow through
  `coverage` amendments + owner resolution + baseline
  approval, bind into fingerprints, and emit scoped
  `CoverageAmended` events.
- Remote/bundled assessment (Sprite lane) carries no
  independent runs and therefore can never yield `verified` —
  conservative by construction.

## 8. Reconciliation verdict ladder

Per item, first match wins (`internal/reconcile`): open
(undecided) scope proposal → `deviation-review`; open
blockers → `blocked`; independent pass + (files|completion)
+ no independent failure → `verified` (with `verified_at`);
files|completion → `implemented-unverified` (+ gaps);
plan|progress|findings → `in-progress`; else `not-started`
("no implementation demonstrated"). Decided
(accept/reject/defer) proposals remain evidence but never
force `deviation-review`. `accepted_at` is set ONLY by owner
`accept-item` (repeat acceptances are separate records,
latest wins). Observed-but-unclaimed files list as `unmapped`
review items, never as scope creep. `assess` persists the
assessment JSON, emits observation/test/deviation/assessment
events, and runs against the approved baseline.

## 9. Queue derivation and buckets

`queue` is a pure derivation (approved baseline + latest
assessment + sessions/reports + acceptances + ledger
decisions), deterministic in roadmap order, no stored flags:

- `accepted`: owner-accepted tasks.
- `waiting`: unaccepted prerequisites (exact `blocking` IDs;
  reason distinguishes "acceptance" vs "verification"
  pending), OR unresolved blockers, OR open proposals, OR
  dependency cycles. A prerequisite satisfies dependents
  ONLY when independently `verified` AND explicitly
  accepted.
- `in-progress`: verified-but-unaccepted, or tasks with
  session activity.
- `ready`: everything else actionable; unmapped changes and
  proposed-baseline members are excluded, never queued.
- Entries carry classification (roadmap kind), state, blockers,
  `has_proposal`, and per-prereq accepted/verified flags. The
  dashboard renders buckets verbatim — readiness is never
  reimplemented in the UI.

## 10. Ledger, revisions, and integrity model

- One JSONL file per project (`plans/ledger/<p>.jsonl`).
  Envelopes carry UUID event IDs (deterministic for
  idempotent establishment), dense sequence, governance
  revision (bumps only on advancing types per the exhaustive
  table), schema version, actor (`tracker`/`agent`/`owner`),
  origin (`native` vs `imported` backfill), nanosecond
  timestamps, typed JSON payloads, and SHA-256 hash chain
  links over canonical bytes (golden-tested).
- Appends serialize cross-process (`flock` + in-process
  mutex); duplicate IDs/keys collapse to `ErrDuplicate` with
  the original receipt. Readers are strict (no silent repair);
  projections rebuild deterministically from the log.
- `ledger-verify` checks envelopes, dense sequencing, and the
  full chain, failing on the first defect. Honest scope: it
  detects accidents and byte corruption, NOT same-UID
  truncation or recomputed-hash forgery. `ledger-head`
  shows sequence/governance heads; `ledger-log` tails events.
- `actor:owner` on pre-checkpoint native events proves only
  "via the owner CLI command," not human provenance; three
  such live events await owner disposition (see
  `plans/reviews/historical-owner-actions.md`).

## 11. Owner checkpoint mechanics (F-01, POC scope)

Privileged service methods (`ApproveBaseline`,
`RejectBaseline`, `AcceptItem`, `AdoptDraft`,
`ResolveProposal`, `MigrateLedger` apply) take an
`ownerauth.Grant` and verify it against a fingerprint THEY
compute (`root/op/project/target/params` domain); zero,
foreign-op, foreign-target, or foreign-root grants fail.
The CLI mints grants ONLY via an interactive ceremony
(`ConfirmInteractive`): stdin must be a terminal, the exact
operation + fingerprint prefix is displayed, and the
operator must type `confirm <12-hex>`. MCP/HTTP expose no
owner routes (tested by attempted call). Test-only minting
(`TestGrant`, pty helpers) is confined to throwaway roots
by convention, and root-binding makes cross-root replay
fail. This stops non-interactive agents/scripts — the
demonstrated failure — not malicious same-UID processes.

## 12. Dashboard and read contracts

`serve` exposes the JSON API + static UI (credential via
header or query). Views: Portfolio index, per-project
Overview (governance incl. approved+newest baselines,
health, next work, attention, blocked, repos, timeline),
Work queue (4 buckets), linked Task Detail (criteria,
dependencies, reports, Tracker-validation runs, evidence,
gaps, stale, acceptance), plus Roadmap/Assessment/
Deviations/Activity/Plans audit views. Key endpoints:
`/v1/{discover,baselines,baseline,assessment,activity,
prompts,prompt,queue,status,task,timeline}` (GET-only
bundle; absent data 400s by pinned contract, and the UI
skips assessment fetches the status oracle says don't
exist). GEA implementation constraints are binding on UI
edits (see `plans/decisions.md` D-impl-11: no
destructuring in render paths, string list keys, sole-child
interpolations, no `d`/`e`/`val` map params).

## 13. Probing, migration, releases, Sprite lane

- `probe --folder --name` surveys a directory read-only
  (git state, language signals, ranked roadmap-doc
  candidates) and writes a reviewable
  `plans/projects/<name>.draft.json`; owner `adopt-draft`
  promotes it (refuses to overwrite live manifests).
- `migrate-ledger` imports legacy `plans/` records as
  genesis events (deterministic, idempotent, dry-run
  default; `--apply` is owner-gated).
- `release`/`verify-release` bind a built binary's digests;
  `rebuild` regenerates derived projections from the log.
- Sprite lane (`sprite-build|run|demo`) ships a
  digest-pinned artifact for remote bundled assessment;
  actual Fly provisioning/invocation stays double-gated
  (`TRACKER_FLY_TOKEN` + `--ds-auth`, D-S owner approval)
  and is never required for local operation.

## 14. Command reference (agent daily use)

Setup/observe: `init`, `discover`, `probe`, `harvest`,
`import-roadmap`, `evidence`, `ledger-verify|head|log`.
Agent loop: `register-session`, `get-context`, `get-prompt`,
`put-plan|progress|files|tests|blockers|findings`,
`propose-scope` (+`--amendment JSON|@file`),
`put-completion` (claim only), `get-assessment`,
`queue`, `assess` (reconcile; appends assessment events).
Owner-only (interactive checkpoint, human only):
`approve-baseline`, `reject-baseline`, `accept-item`,
`resolve-proposal`, `adopt-draft`, `migrate-ledger
--apply`, `reset` (backup-mandatory, typed project name,
danger phrase on owner history), `update-sources`
(checkpoint + typed project name; audited, idempotent). Maintenance:
`backup --project --out` (read-only archive + manifest).
Serve: `serve`, `mcp-serve`. Every submission
needs `--context` (and usually `--session`/`--project`);
use a fresh `--key` per logical action. Full flag shapes:
`<cmd> --help`; full procedures: `plans/run.md`.
