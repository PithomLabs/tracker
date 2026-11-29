# Prompt7 implementation report — import semantics + governed source updates

## Root causes found

1. `interpretMarkdown` hardcoded `Kind: "section"` per heading
   (`internal/roadmaps/roadmaps.go`); no syntax or field could
   express actionable work, so assessment (`assess.go`) and queue
   (`queue.go`) iterated every heading as work.
2. No operation updated a live manifest's `roadmap_sources`
   (`adopt-draft` refuses overwrites); the only paths were
   destructive reset or hand-editing.
3. G0-D3 was authored as a criteria-bearing `###` leaf, so the
   importer could only ever treat it as work.

## Files and components changed

- `internal/domain/types.go`: `RoadmapItem.Role`
  (`task`/`section`, omitempty) + `RoleTask`/`RoleSection`
  consts + `Actionable()` (absent = actionable) +
  `ValidateRole()`.
- `internal/roadmaps/roadmaps.go`: `- Role:` bullet parsing
  (exact/duplicate-checked, excluded from criteria),
  unmarked-with-criteria warnings, structural-target edge
  rejection (hard error); signature updates + test caller
  updates.
- `internal/service/baseline.go`: role validation on
  `baselineFile` load + `actionableItems` helper.
- `internal/service/assess.go`, `queue.go`: assess and queue
  actionable-only. `session.go`, `context.go` (×2),
  `views.go`, `assess.go` AcceptItem: structural IDs refused
  with `not actionable` errors. `resolve.go`: depends/
  coverage/criteria targets must be actionable.
- `internal/ledger/{vocabulary,payloads}.go`: non-advancing
  `RoadmapSourceUpdated` + payload + AllTypes entry;
  `Ledger.MaintenanceLock` (dedicated flock inode).
- `internal/service/maintenance.go`: `UpdateSources`,
  `checkSourcesConsistent`, `atomicWriteJSON`,
  per-project serialization, symlink containment.
- `internal/service/baseline.go`: consistency gates at the
  top of `HarvestDraft`/`ImportRoadmap`.
- `cmd/tracker/maintenance.go` + `main.go`: `update-sources`
  CLI (checkpoint + typed project name); `forbidden_test.go`
  allowlist.
- `plans/execution/pty-confirm.py`: non-positional prompt
  answering + source-update prompt pattern (test-only).
- `plans/reviews/miniapp-studio-roadmap-v2.md`: G0-D3
  demoted to G0 prose; all 54 leaves carry `- Role: task`.
- Review package numbers + `DEV.md`/`AGENTS.md` syntax notes.

## Schema and compatibility decisions

- New `role` field; `kind` untouched everywhere (still
  `section`, still display/evidence only).
- Absent role = actionable: every historical record keeps
  exact behavior (proven by the unchanged legacy suites
  plus explicit absent-role tests).
- Unknown non-empty roles fail loudly at baseline load;
  malformed/duplicate Role markers fail the import with
  file:line diagnostics; unmarked criteria-bearing heads
  warn (never silently task, never silently dropped).
- `Requires` remains the only edge verb (bare Depends on /
  Blocked by / Needs bullets never become criteria —
  pre-existing importer fact, now documented); it still
  dual-lands as criteria + edge, counted separately.

## Exact command and interface for a future authorized source update

```
./tracker update-sources --project <p> --sources "repo:doc.md[,repo:other.md]"
```

Interactive only: owner checkpoint (typed fingerprint),
then typed project name. Validates through the real
harvest path (allowlist, escape, readability, symlink
containment), appends exactly one `RoadmapSourceUpdated`
event (previous/new refs+digests, op fingerprint), writes
the manifest atomically (temp+rename+fsync). Retry is
idempotent (same desired sources complete without a
duplicate event); harvest/import refuse against a stale
manifest naming the retry. CLI-only by design (HTTP/MCP
return 404, tested).

## Test commands and actual results

- `gofmt -l` (excl. webui): clean. `go vet ./...`: clean.
- `go test -count=1 ./...`: 16 packages ok, 2 no-test-files.
- `go test -race` on service/ledger/roadmaps: ok.
- New: roadmaps role/import battery (classification,
  malformed, unmarked-warn, structural-target reject,
  collision pinning, round-trip); service role behavior
  (assess/queue exclusion, op rejections, amendment
  targets, unknown-role load); update-sources battery
  (happy path + idempotency, auth binding ×3, validation
  incl. traversal/symlink/missing, incomplete-op
  recovery, torn-manifest restore, 4-way concurrency);
  CLI (non-TTY refusals, pty full runs incl. typed
  project name, HTTP 404s).
- Scratch roadmap proof: 71 items, 54 task / 17 section,
  55→54 leaves all with non-`Requires` criteria, 25
  edges, zero warnings, zero dup aliases, zero cycles.
- No tests skipped or blocked. GEA build untouched (no UI
  changes in this task).

## Persistence and recovery behavior

Event-first ordering (audit before manifest write),
atomic manifest writes, manifest backup preceding
mutation, per-project serialization (mutex + dedicated
flock; ledger appends inside cannot self-deadlock),
fail-closed consistency gate on harvest/import with
named recovery, idempotent same-sources retry,
conflict error on divergent pending updates. Torn
manifests refuse with restore-from-backup guidance.
Power-loss mid-rename reduces to the incomplete case
by atomicity (simulated via torn-file tests, not real
power faults — stated honestly).

## G0-D3 correction status

Done: demoted to G0 section prose in the review-area
source (never imported), verified absent from the
scratch baseline; package counts updated (71/54/25).

## Remaining limitations and priority follow-up

- UI still badges queue rows with roadmap `kind`
  (`[section]`); a role-aware badge is follow-up polish.
- Comma-separated `--sources` cannot express paths
  containing commas.
- Priority ranking: NOT implemented, per scope. Follow-up
  note: owner-controlled priority metadata could be a
  future enhancement; agents may recommend priority but
  must not assign authoritative priority; dependency
  readiness and priority are separate concepts; introduce
  any future priority model as a separately scoped change.
