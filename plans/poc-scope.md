# POC Scope (approved adjustments to plan4)

Baseline: `plans/plan4.md` (D-A4 APPROVED). Scope decisions: `plans/plan4_review.md`.
GO: `plans/plan4.1_review.md`. No plan5 — this note records the deltas.

## Delta 1 — Simplified local execution (replaces plan4 C-2 sandbox)

- Drop: Linux user/mount-namespace sandbox, mount isolation, denial proofs,
  platform fail-closed, probe command.
- Keep: argv-exact owner authorization, binary pinning, no shell, timeouts,
  output caps with recorded truncation, sanitized allowlist env, full
  provenance, disposable `--no-hardlinks` clone per run, 6-point
  source-integrity pre/post check (now honestly labeled detection, not
  enforcement).
- Docs and `final_result.md` state plainly: execution is NOT sandboxed or
  security-isolated. Threat model: accidental damage prevention + audit
  trail, not malicious-code containment.

## Delta 2 — Thin Sprite proof (narrows plan4 C-1 lane)

- Build the Sprite-compatible artifact + data-bundle-only tool locally;
  validate with zero cloud calls.
- Implement thin transfer/invoke/retire mechanics through Studio's existing
  Sprite machinery. `PlacementSprite` declares placement only — it does not
  implement remote dispatch; the POC integration performs explicit transfer
  and invocation steps, then retires.
- Provisioning a Sprite alone is not proof. Proof = transferred artifact +
  executed invocation with test-data-only payload + captured result + retire.
- All cloud mutations stay behind D-S. Without D-S: mechanics tested
  locally, cloud demo recorded as deferred. Never simulated.

## Delta 3 — Local-first core preserved

Authoritative state, observation, plans, prompts, evidence, CLI-first
operation, read-only dashboard, generic core: all local. The Sprite lane
never becomes a dependency of normal local operation. No tunnels, mounts,
sync, or ambient credentials.
