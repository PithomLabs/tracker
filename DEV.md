# Tracker POC — Developer Build & Run Guide

Build and run Tracker from source on any machine. All commands run from the
repository root (the directory containing `go.mod`); no step depends on a
specific username or home directory.

## 0. Prerequisites

- Go 1.27 or newer (`go version`).
- Git with your local checkouts of `miniapp` and `miniapp-studio`.
- Node.js 20+ with npm — only needed if you rebuild the dashboard UI.
- Recommended layout (siblings under one parent; adjust paths if yours differs):

```text
<parent>/
  tracker/          # this repository
  miniapp/          # Framework checkout
  miniapp-studio/   # Studio checkout
```

## 1. Point the module at your Framework checkout

`go.mod` uses a sibling-relative `replace` by default:

```text
replace github.com/PithomLabs/miniapp => ../miniapp
```

If your `miniapp` checkout lives elsewhere, edit that line to its path
(absolute or relative to this `go.mod`). No other dependency step is needed;
`go.sum` is complete.

## 2. Build

```bash
go build -o tracker ./cmd/tracker
go vet ./...
go test ./...
```

The dashboard is embedded from `internal/web/dist/`, which ships prebuilt,
so a plain `go build` includes it. To rebuild the UI after changing `webui/`:

```bash
cd webui && npm ci && npm run build && cd ..
```

(Pinned: `@geajs/core 1.5.1`, `@geajs/vite-plugin 1.5.0`, `vite 8.4.0`.)

## 3. Initialize and configure

```bash
./tracker init                        # creates .tracker/credential (shown once)
export TRACKER_CREDENTIAL=$(cat .tracker/credential)
```

Then point the three project manifests at **your** checkouts. Either edit
the `repos[].path` fields (absolute paths) in `plans/projects/miniapp.json`,
`plans/projects/miniapp-studio.json`, and `plans/projects/tracker.json` —
or generate a manifest by probing:

```bash
./tracker probe --folder <any-project-dir> [--name myproject]
# review plans/projects/<name>.draft.json, then:
./tracker adopt-draft --project <name>
```

Probe only reads: it reports git state, toolchain signals, ranked planning
docs, and suggested test commands, then writes a draft. Drafts are ignored
until adopted, and suggested test commands stay unrunnable until you confirm
them (remove the `"suggested"` flag).

## 4. Discover, import, assess

```bash
./tracker discover                                   # git state of all repos
./tracker import-roadmap --project miniapp          # baseline v1 (proposed)
# Roadmap authoring: mark work with "- Role: task" bullets (unmarked
# headings import as non-actionable sections); dependencies only via
# "Requires <Alias>" with unique digit-bearing aliases.
./tracker update-sources --project miniapp --sources "miniapp:plans/roadmap.md"  # owner-only source change
./tracker import-roadmap --project miniapp-studio
./tracker import-roadmap --project tracker
./tracker assess --project miniapp                  # runs its test commands
```

`approve-baseline`/`reject-baseline`, `accept-item`, `resolve-proposal`,
`adopt-draft`, `migrate-ledger --apply`, and `reset` are owner-only acts;
the agent loop never calls them. Each requires an interactive human checkpoint: the
command fails closed unless stdin is a terminal and the operator types the
displayed confirmation. POC limitation, stated honestly: this stops
non-interactive agents and scripts, not a malicious same-UID process
(which can drive a pty or edit local files); production owner authority
needs hardware-backed or OS-mediated user presence (see
plans/prompt5.1_plan.md D1, deferred).

## 5. Agent loop

```bash
./tracker register-session --agent me --project miniapp --task <ITEM-ID> --key mykey
CTX=$(./tracker get-context --project miniapp --task <ITEM-ID> --format json | python3 -c "import json,sys;print(json.load(sys.stdin)['snapshot']['id'])")
./tracker get-prompt --project miniapp --task <ITEM-ID> --context $CTX   # persisted before use
./tracker put-plan --session <SID> --project miniapp --context $CTX --body "..."
./tracker put-progress --session <SID> --project miniapp --context $CTX --body "..."
./tracker put-files --session <SID> --project miniapp --context $CTX --files a.go,b.go
./tracker put-tests --session <SID> --project miniapp --context $CTX --command "go test ./..." --exit 0
./tracker put-blockers --session <SID> --project miniapp --context $CTX --body "..."   # if blocked
./tracker put-findings --session <SID> --project miniapp --context $CTX --body "..."
./tracker propose-scope --session <SID> --project miniapp --context $CTX --body "..."  # never self-approved
./tracker put-completion --session <SID> --project miniapp --context $CTX --body "..." # claim until verified
./tracker get-assessment --project miniapp
```

Every submission references the context snapshot it was made under; after
a governance amendment, reports under superseded contexts are flagged
stale (visible, but never counted toward verification). Amendments flow
through structured proposals the owner resolves:

```bash
./tracker propose-scope --session <SID> --project miniapp --context $CTX \
  --body "tighten criteria" --amendment '{"kind":"criteria","task":"<ITEM-ID>","criteria":["..."]}'
./tracker resolve-proposal --project miniapp --proposal <REPORT-ID> --decision accept --reason "..."
# Protocol contract (POC): structured `--amendment` payloads are CLI-only.
# HTTP and MCP accept note-only scope proposals (approving a note applies
# no baseline change).
./tracker ledger-verify --project miniapp && ./tracker ledger-log --project miniapp --n 10
./tracker rebuild --project miniapp   # regenerate derived projections
```

Find task IDs via `./tracker harvest --project miniapp --format json`.

## 6. Dashboard and adapters

```bash
TRACKER_CREDENTIAL="$(cat .tracker/credential)" ./tracker serve --addr 127.0.0.1:8099
./tracker serve --addr 127.0.0.1:8099
```

Open `http://127.0.0.1:8099/` (enter the credential once when asked; the UI is
read-only and makes GET requests only). MCP over stdio: `./tracker mcp-serve`.

Views: Portfolio (project index), per-project Overview (governance,
execution health, next work, attention, blocked, repos, history), Work
queue (ready/in-progress/waiting/accepted buckets), linked Task Detail
(reports, evidence, gaps, acceptance), plus Roadmap, Assessment,
Deviations, Activity, and Plans & Prompts audit views. IDs link to Task
Detail; there are no approval/acceptance/edit controls in the UI.

Rebuild the UI after changing `webui/src/`:

```bash
cd webui && npm run build && cd .. && go build -o tracker ./cmd/tracker
```

Reproduce the nine-state dashboard E2E lab (throwaway root, snapshots
A–G for unapproved/ready/blocked/reported/verified/accepted/proposals/
stale/multi-repo states):

```bash
./plans/execution/dashboard-e2e.sh
```

Run the POC milestone demo (throwaway root; pauses at human checkpoints
for owner approvals — set `POC_DEMO_AUTO=1` only for automated validation
runs, never against live roots):

```bash
./plans/execution/poc-demo.sh
```

Project backup and reset (maintenance):

```bash
./tracker backup --project demo --out /tmp/backups   # read-only archive + manifest; never includes the credential
./tracker reset --project demo                       # owner-only: backup first (mandatory), then delete
```

`reset` requires the interactive checkpoint, typed project name, and —
when the ledger holds native owner history — a typed danger phrase.
Stop any `serve` first. The sidecar `.lock` file is intentionally
left in place.

## 7. Release binding and Sprite lane

```bash
./tracker release --binary ./tracker
./tracker verify-release --binary ./tracker
./tracker sprite-build --out /tmp/sprite-art
./tracker sprite-demo --backend local        # full lane, no cloud
```

`sprite-demo --backend fly` additionally needs `TRACKER_FLY_TOKEN` and
`--ds-auth` (D-S owner authorization); without both it refuses. Cloud
dispatch is never simulated.

## 8. Known POC limits

- Local command execution is **not sandboxed** (authorization, timeouts,
  provenance — but no isolation). See `plans/poc-scope.md`.
- The working tree is the deliverable: do not commit, and never write to
  monitored repositories (Tracker only writes inside its own root).
- Blockers/proposals stay open once reported; owner acceptance is manual.
