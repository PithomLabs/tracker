# Tracker operations runbook: agent-directed governance with human-only state changes

Who does what: a **director agent** drives Tracker (onboard code,
establish taxonomy, report accomplishment); **implementation agents**
do task work and report it; **adversarial review agents** inspect and
file findings; the **human owner** (you) performs every governance
decision at an interactive checkpoint. Agents and Tracker never
approve, accept, resolve, or adopt — those commands fail closed
without a human typing the confirmation.

Conventions: `./tracker` is the repo-root binary; every command below
needs the credential (`export TRACKER_CREDENTIAL="$(cat
<root>/.tracker/credential)"` or `--credential`). All commands take
`--root <dir>` (defaults to the current checkout). Replace `demo`
with your project name.

## A. Onboard a codebase (director agent + one human act)

1. Inspect the folder (read-only, no writes to the codebase):
   `./tracker probe --folder <code-dir> --name demo`
2. Persist the survey as a draft manifest: `probe` prints the
   `WriteDraft` path (`plans/projects/demo.draft.json`). Add the
   roadmap source, test commands, and policy version to the draft
   (edit the JSON: `roadmap_sources`, `test_commands`, `policy_version`).
3. HUMAN: ` ./tracker adopt-draft --project demo` (type the
   confirmation). The draft becomes the live manifest; the draft
   file stays as the review artifact.

## B. Establish the common taxonomy (director agent + human acts)

1. Preview: `./tracker harvest --project demo` (unsaved draft of
   items/aliases/dependencies from the roadmap).
2. Import: `./tracker import-roadmap --project demo` → baseline
   `v1` (proposed). This fixes task IDs, titles, criteria, and
   dependency edges — the shared vocabulary every agent uses.
3. HUMAN: `./tracker approve-baseline --project demo --version v1`.
   Only approved scope is actionable: queue, assessment, contexts,
   and fingerprints all resolve it.
4. Validation coverage (what proves each task) is governed the
   same way. The director proposes it; the HUMAN resolves and
   approves the resulting version:
   `./tracker propose-scope --session <SID> --project demo --context <CTX> \
     --body "..." --amendment '{"kind":"coverage","command":"<cmd>","tasks":["<ID>",...]}'`
   HUMAN: `./tracker resolve-proposal --project demo --proposal <RID> --decision accept --reason "..."`
   HUMAN: `./tracker approve-baseline --project demo --version v2`
   (`"tasks":["*"]` = explicit project-wide opt-in, owner-approved only.)

## C. Director agent: read the codebase, report accomplishment

For each task (or the whole roadmap at once), the director works
through the agent loop — always under a pinned context snapshot:

```bash
./tracker register-session --agent director --project demo --task <ITEM-ID> --key <unique>
CTX=$(./tracker get-context --project demo --task <ITEM-ID> --format json | python3 -c "import json,sys;print(json.load(sys.stdin)['snapshot']['id'])")
./tracker get-prompt --project demo --task <ITEM-ID> --context $CTX
# ... read the code, compare against the task criteria ...
./tracker put-findings --session <SID> --project demo --context $CTX --body "..."   # or put-files/put-tests/put-progress
```

Then reconcile (anyone may run it; it derives verdicts, it decides nothing):
`./tracker assess --project demo`
And display per-roadmap accomplishment:
`./tracker queue --project demo` (eligible/blocked/accepted buckets)
`./tracker get-assessment --project demo` (per-task verdicts + gaps)
Serve the read-only dashboard: `./tracker serve --addr 127.0.0.1:8099`
(open `http://127.0.0.1:8099/`, paste the credential).

## D. Implementation agents work from shared state

Same loop as §C with `--agent <name>` and unique `--key` values:
register → context → prompt → implement in the codebase → report
(`put-plan`, `put-files`, `put-tests --exit <n>`, `put-completion`
for the final claim). Reports are timestamped claims bound to the
context they were made under; after any governance amendment they
show as stale (visible, never counted) until re-reported fresh.

## E. Adversarial review agents file findings, not verdicts

Reviewers get their own sessions (`--agent review-<name>`), read
the same contexts, assessments, and queue, and append
`put-findings` / `put-blockers` reports (or `propose-scope` for
scope challenges, which puts the task in `deviation-review` until
you resolve it). They can dispute implementation claims with
evidence, but they cannot change verdicts directly: verdicts
recompute from reports + Tracker's own validation runs at the
next `assess`.

## F. Human-only state changes (you, at your terminal)

These are the ONLY operations that move governance state, and
each refuses non-interactive invocation. Run them yourself;
never paste the confirmation for an agent, and never let an
agent hold your terminal while you type it.

- `./tracker approve-baseline --project demo --version <vN>`
  (adopt a proposed baseline, incl. amended coverage/taxonomy)
- `./tracker reject-baseline --project demo --version <vN> --reason "..."`
- `./tracker accept-item --project demo --task <ITEM-ID> --note "..."`
  (this is "closing" a task; dependents additionally need the
  task independently `verified` before they unblock)
- `./tracker resolve-proposal --project demo --proposal <RID> --decision accept|reject|defer --reason "..."`
- `./tracker adopt-draft --project demo`, `migrate-ledger --apply`

## G. Reading state (anyone, anytime, read-only)

- `./tracker queue --project demo [--format json]` — eligible
  work, exact waiting reasons, accepted set.
- `./tracker get-assessment --project demo [--task <ID>]` —
  per-task status, gaps, stale reports, unmapped files.
- `./tracker get-context --project demo --task <ID>` — pinned
  snapshot (baseline/taxonomy/policy/coverage versions).
- `./tracker ledger-verify --project demo`,
  `ledger-log --project demo --n 20`, `ledger-head` — history
  integrity and heads.
- Dashboard (`serve`) — same data, read-only, GET-only.

## Rules that keep the loop honest

1. Agents propose and report; Tracker executes validation and
   derives verdicts; you decide. No agent command below §F can
   approve, accept, or resolve — the checkpoint fails closed.
2. Agent test reports are claims. Only a passing
   Tracker-executed run on owner-approved coverage, digest-matched
   to the current worktree, yields `verified`.
3. Every submission cites its context snapshot; stale reports
   never advance a verdict.
4. One `--key` per logical action (idempotency); never reuse a
   key across operation types.
5. POC trust boundary: the checkpoint stops normal agent
   processes, not a malicious program running as your user;
   local files are trusted. Production owner presence is
   specified in `plans/prompt5.1_plan.md` D1 and deferred.
