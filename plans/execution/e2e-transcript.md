# E2E Transcript — 2026-11-29 (E11 dogfood)

All commands ran against the real checkouts (miniapp `f5525f7`,
miniapp-studio `19cdea3`, tracker uncommitted scaffold). Credential via
`TRACKER_CREDENTIAL` from `.tracker/credential`.

## Baselines

- `import-roadmap --project miniapp` → v1 proposed, 102 items, 7 sources
- `import-roadmap --project miniapp-studio` → v1 proposed, 48 items, 2 sources
- `import-roadmap --project tracker` → v1 proposed, 19 items, 1 source

## Agent loops (all receipts persisted under plans/sessions/)

1. tracker / TRK-TRACKER-0008 (ses-20261129-5257b943): get-prompt
   (prm-d15d5cb5390a persisted), put-plan, put-progress, put-files (3 real
   adapter files), put-tests (`go test -count=1 ./...`, exit 0, full
   output attached), put-completion.
2. miniapp / TRK-MINIAPP-0002: put-plan + put-findings (102-item harvest
   note). No files/tests claimed.
3. miniapp-studio / TRK-MINIAPP-STUDIO-0001: put-blockers (D-4 open,
   baseline held proposed).

## Assessments

- `assess --project tracker` → 19 items: 1 verified (TRK-TRACKER-0008,
  8 evidence refs), 18 not-started, 95 unmapped (implementation files
  outside the 3 claimed — correctly flagged for review).
- `assess --project miniapp` → 102 items: 1 in-progress, 101 not-started.
- `assess --project miniapp-studio` → 48 items: 1 blocked, 47 not-started.
- All six project test commands (go vet + go test suites) exited 0;
  outputs recorded as evidence. No `accept-item` was called: owner
  acceptance is an owner act, and the agent does not self-accept.

## Adapters

- MCP stdio: initialize → tools/list (7 tools, typed schemas) →
  tools/call tracker_get_context returned real context JSON.
- HTTP: `/` 200 dashboard HTML; `/v1/*` 401 without credential, 200 with;
  discover/baselines/baseline/activity/prompts/assessment verified.
- Dashboard: GEA production build OK (12 modules); no POST/PUT/DELETE in
  the bundle (GET-only audit).

## Sprite lane

- `sprite-build` → 2-file digest-pinned artifact.
- `sprite-demo --backend local` → provision/transfer/invoke/retire all OK,
  real `sprite-run` verdict output, transcript in plans/records/.
- `sprite-demo --backend fly` (no token/auth) → refused naming D-S, exit 1.
- Cloud dispatch remains D-S-gated; recorded as deferred.
