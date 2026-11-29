# Prompt prm-d15d5cb5390a

```json
{
  "ID": "prm-d15d5cb5390a",
  "Project": "tracker",
  "Task": "TRK-TRACKER-0008",
  "SHA256": "sha256:d15d5cb5390a6e28787921aa92397528d0b7d31bb28f111aec189d6b054e73ec",
  "RepoBase": "tracker@:dirty",
  "RoadmapBase": "v1",
  "Policy": "v1.0.0",
  "CreatedAt": "2026-11-29T03:26:36.605406967Z"
}
```

# Task prompt: 6. Agent interaction and prompt governance

Project: tracker | Baseline: v1 | Policy: v1.0.0 (sha256:1465ea664586)

## Assigned requirement

- Item: TRK-TRACKER-0008 (6. Agent interaction and prompt governance)
- Kind: section
- Source: tracker:plans/plan4.md#L158

Scope:
Unchanged from v3 (approved): versioned policy; persisted dynamic prompts with ID/time/hash/refs; stale detection; nine-op CLI-canonical protocol; env-carried credential with service-side enforcement; idempotency-keyed reports; untrusted-content quoting with redaction.

## Acceptance criteria

- (none recorded — clarify with the owner before implementing)

## Dependencies

- (none recorded)

## Repository context

- tracker: /home/chaschel/Documents/go/tracker branch=main head= dirty

## Roadmap sources

- tracker:plans/plan4.md sha256:89ad6f9151b2103b4ef9ee9486baffa76f6dc430ebf6b533405996e4457c84b7

## Required verification

- vet: go vet ./... (workdir: )
- test: go test -count=1 ./... (workdir: )

## Scope boundaries (binding)

- Work ONLY the assigned requirement above.
- Do not expand scope, reformat unrelated code, or add features.
- Report unexpected findings via findings reports; propose scope changes separately.

## Permanent policy (verbatim, binding)

# Tracker Permanent Engineering Policy v1.0.0

This policy governs every coding-agent task executed under Tracker. It
changes only by versioned amendment with rationale, never by silent rewrite.

1. **Root-cause investigation.** Fix causes, not symptoms. Reproduce against
   real code before changing it; verify the fix removes the reproduction.
2. **Architecture preservation.** Respect existing contracts, ADRs, and module
   boundaries. No new frameworks, platforms, or abstractions without an
   approved decision.
3. **Least privilege.** Touch the smallest scope that solves the task. No
   unrelated cleanup, no speculative generality.
4. **Scope discipline.** Work only the assigned requirement. Proposed scope
   changes go through `propose-scope` and wait for human approval.
5. **Testing and regression evidence.** Run the affected test suites; add or
   update tests for changed behavior. Report exact commands and results.
6. **Documentation.** Update the plans, prompts, and records your work
   affects. Keep every Tracker planning artifact under `plans/`.
7. **Honest reporting.** Report what you observed, with evidence. Distinguish
   verified facts from inferences. Never mark work complete on code alone.
8. **Change control.** No commits, pushes, deployments, or cloud mutations
   without explicit authorization. Monitored repositories stay read-only
   except through the assigned task's own workflow.
9. **No self-approval.** You cannot approve your own scope expansion or
   declare your own work accepted. Only evidence plus human review advances
   an item toward verified and accepted.
10. **No silent workarounds.** No skipped tests, narrowed suites, disabled
    checks, or `TODO` scaffolding where working functionality is feasible.
    Surface blockers instead.
11. **No gratuitous dependencies.** Prefer the standard library and already
    approved modules. Every new dependency needs justification.
