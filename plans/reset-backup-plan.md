# Reset + backup plan (per-project state lifecycle)

Goal: owner-operated `reset` (delete everything for one project, backup
first, always) and `backup` (snapshot one project's state to a
verifiable archive). No implementation until the owner approves this
plan. POC scope: stdlib only (`archive/tar`, `compress/gzip`), same
trust boundary as the rest of Tracker (local files trusted).

## 1. Canonical per-project file set (shared enumerator)

New `ProjectStateFiles(project) ([]string, error)` in a new
`internal/service/maintenance.go`, used by BOTH commands so backup
and reset can never disagree on what "everything" means:

- `plans/projects/<p>.json` + `<p>.draft.json` (draft included:
  reset means pristine; the draft is regenerable via `probe`).
- `plans/baselines/<p>/`, `plans/assessments/<p>/`,
  `plans/projections/<p>/` (whole dirs).
- `plans/ledger/<p>.jsonl` (NOT the `.lock`: the ledger package
  documents it as created-once/never-deleted with a stable
  inode; reset holds it during deletion and leaves the empty
  file in place. It carries no state).
- `plans/contexts/*.json` filtered by embedded `project` field
  (contexts are global files, not per-project dirs — never
  delete the directory).
- `plans/prompts/*.{json,md}` filtered by embedded `project`.
- Stale `plans/sessions/<id>.{json,reports.jsonl}` filtered by
  embedded `project` (live sessions project from the ledger,
  but reset removes the leftovers too).
- Explicitly OUT: `plans/records/` (release/sprite evidence,
  not project-scoped), `.tracker/credential` (never in any
  backup), planning docs/prompts/plans, other projects'
  files (a reset must prove by test it touches nothing else).

Unknown project (no manifest AND no ledger) fails closed; empty
selection otherwise is an error, never a silent no-op.

## 2. `backup` (read-only, agent credential suffices)

- CLI: `backup --project <p> --out <dir>` (default out:
  `plans/records/`). Service: `BackupProject(project, destDir)
  (manifestPath, error)`.
- Writes `<dest>/tracker-backup-<p>-<UTC-ts>.tar.gz` containing
  exactly the §1 set (relative paths) plus
  `<same>.manifest.json`: file list, per-file sha256,
  project ledger head (seq/gov) at backup time, tracker
  version, timestamp.
- No owner checkpoint (read-only; agents can already read every
  byte via get-* — no new capability). Credential file is
  never included, asserted by test.
- Restore is intentionally out of scope: extraction is manual
  (`tar -xzf` into the root) since files are plain JSON/JSONL;
  the manifest's hashes verify integrity. A `restore` command
  is explicit future work, not this plan.

## 3. `reset` (owner-only, backup-mandatory, two confirmations)

- CLI: `reset --project <p> [--backup-dir <dir>]`.
  Service: `ResetProject(project, backupDir string,
  acknowledgeOwnerHistory bool, auth ownerauth.Grant)`.
- Flow: (1) enumerate §1 set; (2) write a fresh backup exactly
  like §2 (mandatory — there is no `--no-backup`; recovery
  must always exist); (3) acquire the project's ledger lock
  and hold it for the whole deletion (serializes against
  concurrent CLI writers); (4) delete the enumerated set;
  (5) release the lock (the empty `.lock` stays, per §1).
- Confirmations (CLI layer, both typed, both fail closed
  non-interactive): the standard owner checkpoint (typed
  fingerprint), PLUS typing the project name. If the ledger
  contains native `actor:owner` events (the historical-review
  case: miniapp seq 120, tracker seq 38–39), a THIRD typed
  confirmation (`DELETE OWNER HISTORY`) is required, mapped
  to `acknowledgeOwnerHistory=true`; without it the service
  refuses. This protects the human-disposition procedure
  without forbidding legitimate resets (the backup preserves
  everything for later review).
- Documented prerequisite: stop any `serve` first (a running
  server holds the old lock inode; deletion under it is
  refused best-effort by lock acquisition, but stop-first is
  the supported path).

## 4. Tests (throwaway roots only)

- Enumerator: exact file set incl. global-dir filtering;
  other-project files untouched; unknown project fails.
- Backup: archive contents == enumerator set; manifest hashes
  verify; no credential bytes anywhere in the archive.
- Reset: post-state has zero project files; sibling projects
  byte-identical; backup artifact exists and extracts to the
  pre-state; zero grant fails; wrong-op grant fails;
  native-owner ledger without acknowledgment fails, with it
  succeeds; CLI non-TTY refuses (all three confirmations).
- Dashboard: project vanishes from discover on refresh (no UI
  code change — the picker is discover-driven).

## 5. Docs and sequencing

1. Enumerator + unit tests. 2. Backup + CLI + tests. 3. Reset
   + CLI + tests. 4. Full gates + runbook/DEV/AGENTS notes.
   5. Verify on a scratch project; never demo reset against a
   project with pending human disposition except by explicit
   owner order. Open questions: none blocking — defaults
   above (records-dir backups, lock left in place, manual
   restore) are the recommendations.
