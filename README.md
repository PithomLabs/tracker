# Tracker — local-first engineering governance and observability (POC)

Tracker keeps software development aligned with an approved roadmap. Coding
agents work through Tracker's CLI (MCP/HTTP complementary); Tracker
independently observes repositories and evidence, reconciles both against the
roadmap, and shows a read-only dashboard. Generic core: no Miniapp, Studio,
Go, Fly, Neon, or roadmap-taxonomy assumptions in `internal/` outside the
thin `internal/miniapp/` adapter.

## Run it

```bash
go build -o tracker ./cmd/tracker
./tracker init                      # creates .tracker/credential (shown once)
export TRACKER_CREDENTIAL=<token>   # or pass --credential per command
./tracker discover
./tracker import-roadmap --project miniapp
./tracker register-session --agent me --project miniapp --task TRK-MINIAPP-0002
./tracker get-prompt --project miniapp --task TRK-MINIAPP-0002
./tracker put-progress --session <id> --body "half done"
./tracker evidence --project miniapp
./tracker assess --project miniapp
./tracker get-assessment --project miniapp
./tracker serve --addr 127.0.0.1:8099   # dashboard at http://127.0.0.1:8099/
./tracker mcp-serve                      # MCP tools over stdio
```

## Layout

- `cmd/tracker/` — CLI: 12 protocol subcommands in 9 operation rows
  (register-session, get-context, get-prompt, put-plan/progress/files/tests/
  blockers/findings, propose-scope, put-completion, get-assessment) plus
  discover, harvest, import-roadmap, approve-baseline, reject-baseline,
  evidence, assess, accept-item, resolve-proposal, release, verify-release,
  sprite-build/run/demo, probe, adopt-draft, ledger-verify/head/log,
  rebuild, migrate-ledger, serve, mcp-serve, version, init.
- Governance is append-only: every state change is a hash-chained event in
  `plans/ledger/<project>.jsonl` (verify with `ledger-verify`, which
  detects accidents and corruption but not same-UID truncation or
  recomputed-hash forgery — local files are trusted). Reports
  must reference the context snapshot from `get-context`; owner-only acts
  (approve/reject baselines, accept work, adopt drafts, resolve proposals)
  are CLI commands that append decision events, never rewrite.
- `internal/service/` — canonical operations; every adapter calls these.
- `internal/{domain,store,git,exec,policy,roadmaps,reconcile}/` — generic core.
- `internal/{mcp,http,web,miniapp,sprite}/` — adapters and integration lanes.
- `webui/` — GEA dashboard source (Vite build embeds into `internal/web/dist`).
- `plans/` — projects, baselines, policy, prompts, sessions, assessments,
  records, decisions, execution logs. `miniapp.json` + `tracker-release.json`
  are root product artifacts.

## Authorization boundaries (binding)

- Owner-only acts (`approve-baseline`/`reject-baseline`, `accept-item`,
  `resolve-proposal`, `adopt-draft`, `migrate-ledger --apply`, any cloud
  step) require an interactive human checkpoint and fail closed otherwise.
  POC scope: this stops agents/scripts, not a malicious same-UID process;
  local files are trusted (see DEV.md).
- Test/build commands run as ordinary local processes in disposable
  execution copies (clone at pinned HEAD + worktree overlay, or plain copy
  for non-git dirs) — never in the monitored checkout. Argv-exact
  authorization, no shell, timeouts, output caps, sanitized env, provenance,
  plus a pre/post source-integrity snapshot on every run. NOT sandboxed or
  security-isolated in general (see `plans/poc-scope.md`).
- Sprite cloud demo (`sprite-demo --backend fly`) requires `TRACKER_FLY_TOKEN`
  and `--ds-auth` (D-S). Without both it refuses; the cloud run is recorded
  as deferred, never simulated.
- No commits: the working tree is the deliverable; monitored repos stay
  read-only (Tracker never writes outside its own root).


## License

MIT