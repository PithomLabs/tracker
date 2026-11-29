Understood. We've been treating a POC as though it needed production-grade security and deployment guarantees. That has created unnecessary review cycles. **I'll stop holding up implementation for those requirements.**

Approved for POC implementation

**Decision D-A4: APPROVED.** Use `plans/plan4.md` as the implementation baseline. No plan5 review cycle is needed.

I am making three practical scope decisions:

### **1. Local agent workflow — simplify**

Drop the Linux namespace sandbox, mount isolation, denial proofs and platform-specific fail-closed requirements.

For this POC, ordinary local process execution is acceptable. Build and test commands can run locally, with ordinary timeout and output capture. Document that execution is not sandboxed; do not claim security isolation.

The objective is to see the coding agent work against real local repositories and Tracker independently collect evidence about that work.

### **2. Fly Sprites — prove the integration, don't build a deployment platform**

Keep the Sprite demonstration, but make it small:

- Miniapp Studio provisions an actual Fly Sprite.
- A small Tracker artifact or test workload is transferred to it.
- Execute one test invocation and capture its result.
- Retire the Sprite and record the outcome.

One technical distinction must remain honest: `PlacementSprite` declares placement, but does not by itself implement remote dispatch. Studio's existing `deploy.provision` provisions a Sprite; it does not automatically install and execute an arbitrary Miniapp artifact. Use a thin POC integration through the existing Sprite adapter rather than building a general execution platform.

### **3. Preserve the actual product objective**

Tracker remains local-first:

- Local repositories and agent workspaces.
- Local roadmaps, plans, prompts and evidence.
- All Tracker planning artifacts under `tracker/plans/`.
- CLI-first interaction with the coding agent.
- Read-only dashboard.
- Generic core, independent of Miniapp-specific concepts.

The Sprite demonstration must not become a dependency of Tracker's normal local operation.

**D-S remains a separate approval before actual Fly provisioning.** Approving the roadmap does not authorize cloud spending or provisioning.

Proceed with implementation from `plans/plan4.md`, applying these POC scope decisions directly. No more architectural review rounds unless implementation uncovers a genuine blocker that prevents the demonstrated workflow from working.


# PROMPT — Tracker POC: Autonomous End-to-End Implementation

You are authorized by the Project Owner to implement the Tracker POC **autonomously, end to end, in one execution**. Use `plans/plan4.md` as the approved baseline, incorporating the final owner decisions below.

**Do not ask clarification questions, request intermediate approvals, or stop for routine design decisions.** Investigate the existing code and contracts, make sound engineering decisions, implement the complete solution, run the tests, fix failures, and deliver the finished POC.

## Binding decisions

1. **Local-first is the primary objective.** Tracker must let a coding agent work against real local repositories while Tracker independently observes progress, evidence, roadmaps, plans, prompts, blockers and deviations.
2. Keep the core generic and independent of Miniapp-specific concepts. Preserve the approved architecture: Go service layer, CLI-canonical agent protocol, complementary MCP/HTTP adapters, read-only GEA dashboard, filesystem persistence, and project planning records under `plans/`.
3. **Do not build production-grade sandboxing for this POC.** Use ordinary local process execution with sensible timeouts and output capture. Remove the namespace/mount-sandbox implementation requirements. Document honestly that execution is not security-isolated.
4. Implement the thin Miniapp integration and a practical Fly Sprites demonstration using existing Framework and Studio capabilities. Build and verify the Sprite-compatible artifact locally. The demonstration must actually transfer and execute the Tracker workload in a Sprite with a test-data-only payload; provisioning a Sprite alone is not proof of successful deployment or execution.
5. Keep Tracker's authoritative data and local repository access on the local machine. Never assume the Sprite can access local repositories or Tracker storage. Do not introduce tunnels, mounts, synchronization or ambient credentials.
6. Actual Fly provisioning, invocation and retirement remain subject to the explicit D-S cloud authorization boundary. Do not incur cloud costs or perform cloud mutations without that authorization. Complete all implementation and local verification regardless; clearly identify any cloud-only demonstration step that remains gated.

## Execution instructions

Work directly in the Tracker repository. Inspect the current implementation and relevant Framework/Studio contracts before changing anything. Preserve accepted plan4 decisions unless superseded by the owner decisions above. Do not reorganize or modify monitored repositories unnecessarily.

Complete every practical phase: foundation, generic roadmap model/import, local evidence collection, prompt governance, agent protocol, reconciliation, GEA dashboard, Miniapp integration, Sprite artifact and integration path, tests, documentation and dogfooding setup.

Do not leave TODO-driven scaffolding where working functionality is feasible. Do not claim features work without tests or execution evidence. Fix root causes rather than applying superficial workarounds.

Keep plans, implementation prompts, execution records, decisions and final reports under `plans/`. Update the roadmap to reflect the final POC scope and record any genuine limitations or gated operations.

## Final deliverable

Deliver one coherent, runnable POC—not a series of partial handoffs. Run formatting, build, vet and relevant test suites; exercise the local agent workflow end to end; verify the dashboard and CLI; validate the Miniapp artifact and Sprite execution path as far as the authorization boundary permits.

At completion, provide `plans/execution/final_result.md` containing:
- What was implemented and how to run it.
- Architecture and important implementation decisions.
- Exact commands executed and test results.
- Evidence of the local agent workflow working end to end.
- Sprite integration evidence, distinguishing verified execution from any D-S-gated cloud steps.
- Known limitations and remaining work, without overstating completion.

**You have authority to make implementation decisions and complete this work without further clarification. Deliver the finished result in this run.**