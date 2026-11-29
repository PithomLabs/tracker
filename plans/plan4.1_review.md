# FINAL GO — Tracker POC Autonomous Implementation

**GO. You are explicitly authorized by the Project Owner to begin and complete the Tracker POC implementation autonomously, end to end, in one execution.**

Use `plans/plan4.md` as the approved baseline (D-A4), incorporating the three scope decisions in `plans/plan4_review.md` and the exact implementation scope and success criteria in this instruction.

## Non-negotiable decisions

1. **Local-first:** Tracker's authoritative state, roadmaps, plans, prompts, evidence, assessments and repository observations remain local. The primary objective is a working coding-agent governance and observability loop against the real local Miniapp and Miniapp Studio checkouts.
2. **Simplified execution:** Use ordinary local process execution. Do not implement the namespace sandbox or production-grade isolation. Retain argv-exact authorization, no shell, timeouts, output caps and provenance. Document honestly that execution is not sandboxed.
3. **Thin Sprite proof:** Implement the Sprite-compatible artifact and the thin transfer/invoke/retire integration using existing Studio and Framework capabilities. Do not build a deployment platform. Every cloud mutation requires explicit D-S authorization. Without it, test the integration mechanics locally and record the real cloud demonstration as deferred. Never simulate a successful deployment.
4. **Generic architecture:** Preserve the generic Tracker core, Miniapp adapter boundary, CLI-canonical agent protocol, MCP/HTTP adapters, read-only GEA dashboard and filesystem persistence. No Studio Go imports in Tracker.
5. **Planning discipline:** Keep all plans, prompts, execution records, policies, decisions and final reports under Tracker's `plans/` directory. Record the approved scope adjustments in `plans/poc-scope.md`; do not create a plan5.
6. **No commits:** The working tree is the deliverable. Do not commit, push or modify the monitored repositories.

## Execution mandate

Follow the eleven implementation steps and success criteria in the Project Owner's supplied execution plan, in order. Use the verified local checkouts and pinned HEADs (`miniapp` at `f5525f7`, `miniapp-studio` at `19cdea3`). Use the local Framework checkout through a Go `replace` directive to avoid dependency/version churn.

Do not ask clarification questions, request intermediate approvals, or stop for routine implementation decisions. Investigate contracts and existing code, resolve ordinary issues yourself, fix root causes, implement all feasible work, and run the complete validation suite.

A genuine external dependency or authorization boundary is not permission to abandon the remaining work. Complete everything possible locally, record exactly what remains gated, and continue.

## Required final acceptance

The POC must provide:

- A working local Tracker CLI and complete agent interaction/reporting loop against both real repositories.
- Independent repository evidence and assessments distinguishing reported, observed, verified and accepted states.
- A working seven-view, read-only GEA dashboard backed by real service data.
- A valid eight-field `miniapp.json`, external `tracker-release.json` binding and functioning `tracker verify-release`.
- A built and validated Sprite artifact, plus implemented and locally tested transfer/invoke/retire mechanics, with all real cloud actions strictly D-S-gated.
- Passing `gofmt`, `go vet`, `go build ./...`, the full Go test suite, GEA build and end-to-end local workflow exercise.

## Final deliverable

Create `plans/execution/final_result.md` with exact commands, test results, implementation evidence, run instructions, Sprite status, authorization-gated operations and honest limitations.

**Do not return another plan or a partial scaffold. Deliver the working, tested POC in this execution. No further owner input is required unless an explicitly gated cloud action needs authorization.**

Define the nine CLI operations explicitlyReconcile the Sprite work-package numbering