# Implementation Execution Plan (GO per plan4.1_review.md)

Baseline `plans/plan4.md` + scope `plans/poc-scope.md`. Canonical numbering
is plan4's Phases 0–9; exec steps E1–E11 map to phases below. Sprite work is
split as **5-S** (artifact build, zero cloud, Phase 5 exit) and **8-S**
(gated provision/invoke/retire demo, Phase 8 exit).

| Exec step | Plan4 phase | Content |
|---|---|---|
| E1 | Ph0+Ph1 | Scaffold, baseline record, this plan, CLI definition |
| E2 | Ph1 | Domain, store, discovery |
| E3 | Ph2 | Roadmap harvest/interpret/import, baselines |
| E4 | Ph3 | Evidence, ordinary local exec |
| E5 | Ph4 | Policy, dynamic prompts |
| E6 | Ph5 | CLI all ops, HTTP, MCP |
| E7 | Ph5 | Miniapp adapter, miniapp.json, release binding |
| E8 | Ph6 | Reconciliation, assessments |
| E9 | Ph7 | GEA dashboard, embed, serve |
| E10 | 5-S + 8-S prep | Sprite artifact + thin path, D-S-gated steps listed |
| E11 | Ph8 + Ph9 + gates | Dogfood E2E, docs, full gates, final_result.md |

## Nine protocol operations → CLI (explicit)

Global flags: `--root DIR` (default `.`), `--format json|text` (default text
where applicable). `@file`/stdin convention: `--body TEXT`, `--file PATH`,
or `-` for stdin.

| # | Operation (§6 row) | Subcommand(s) | Key args | Output |
|---|---|---|---|---|
| 1 | register-session | `register-session` | `--agent ID --task ITEM [--key K]` | session JSON |
| 2 | get-context | `get-context` | `--task ITEM [--project P]` | context JSON/Markdown |
| 3 | get-prompt | `get-prompt` | `--task ITEM [--session S] [--id ID]` | prompt record; assembles+persists when new |
| 4 | plan/progress | `put-plan`, `put-progress` | `--session S (--body T \| --file F \| -)` | report receipt |
| 5 | files/tests | `put-files --files a,b [--note T]`; `put-tests --command C --exit N [--output @F] [--suite S]` | per command | receipt |
| 6 | blockers/findings | `put-blockers`, `put-findings` | `--session S` + body | receipt |
| 7 | propose-scope | `propose-scope` | `--session S` + body | proposal receipt (never auto-approved) |
| 8 | put-completion | `put-completion` | `--session S` + body | claim receipt (hypothesis until verified) |
| 9 | get-assessment | `get-assessment` | `--project P [--task ITEM]` | assessment JSON/Markdown |

Utility subcommands: `discover`, `harvest`, `import-roadmap`,
`approve-baseline`, `evidence`, `assess`, `verify-release`, `serve`,
`version`. Auth: `--credential` flag or `TRACKER_CREDENTIAL` env (env
preferred); single local credential stored outside the repo, owner-managed.

## Gates (every step)

`gofmt -l` clean, `go vet ./...`, `go build ./...`, affected `go test`
packages green. Final: full suite + GEA build + E2E exercise + final_result.md.
No commits (working tree is the deliverable); monitored repos read-only.
