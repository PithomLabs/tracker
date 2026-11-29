Goal

  Implement the Tracker POC end to end in one execution, using plans/plan4.md as the approved baseline (D-A4) with the three POC scope
  decisions from plans/plan4_review.md: simplified local execution, thin Sprite integration proof, preserved local-first core.

  Success Criteria

  • A runnable tracker CLI on the local machine drives the full agent loop (register, context, prompt,
    plan/progress/files/tests/blockers/completion reports) against real local checkouts of miniapp (f5525f7) and miniapp-studio (19cdea3),
    with Tracker independently collecting git evidence and producing assessments that distinguish reported, observed, verified, and accepted
    states.
  • Read-only GEA dashboard serves the seven views from real service data with zero fabricated content and Studio's theme tokens.
  • miniapp.json (8 frozen fields) validates via contract.Validate(); tracker-release.json binds manifest, build, and GEA dist digests,
    verified by tracker verify-release.
  • Sprite artifact builds and validates with zero cloud calls; the thin provision, transfer, invoke, and retire path is implemented against
    Studio's existing Sprite machinery, with every cloud mutation behind D-S and any ungated step recorded as deferred, never simulated.
  • gofmt, go vet, go build, and the full test suite pass; plans/execution/final_result.md records commands, results, evidence, Sprite status,
    and limitations honestly.

  Approach

  Build strictly in plan4's phase order, applying the review's simplifications as recorded deltas (a plans/poc-scope.md note, not a plan5):
  ordinary local process execution replaces the namespace sandbox, with honest no-isolation documentation; the Sprite lane stays thin
  (transfer plus one invocation, no deployment platform). Grounded facts: Go 1.27.3, Node 26 with npm registry reachable, warm module cache
  including MCP SDK v1.8.0, both monitored repos clean at known HEADs, tracker not yet a git repo. Framework contract is consumed via a
  replace directive to the local checkout to avoid version churn; no Studio Go imports. No commits without a separate ask; the working tree is
  the deliverable.

  Steps

  1. Scaffold and baseline. git init, go.mod (github.com/PithomLabs/tracker, go 1.27, replace to local miniapp),
     plans/{policy,prompts,execution,records}/, re-verified baseline record, plans/poc-scope.md (sandbox removal, thin Sprite path, D-S
     boundary), save this execution plan under plans/execution/.
  2. Domain, store, discovery. Generic project/roadmap/evidence/prompt types, filesystem store, project manifests with allowlisted paths,
     read-only git observers, tracker discover output matching the baseline.
  3. Roadmap import. Harvest plus interpret pipeline, baseline versioning with approval states; import Studio UR as PROPOSED (plus Part II, W1
     PILOT, cards deltas) and Framework G0 roadmap untouched; self-roadmap from plan4 §10; synthetic-OKR genericity test and core-scoped
     banned-terms test.
  4. Evidence and local exec. Git/file/doc observers plus ordinary local command execution (argv-exact authorization records, no shell,
     timeouts, output caps with recorded truncation, full provenance); tests prove unauthorized and discovered-command refusal; docs state
     execution is not sandboxed.
  5. Policy and prompts. plans/policy/v1.0.0.md, context assembler, plans/prompts/ persistence with ID/time/hash/refs, stale detection;
     determinism, provenance, and injection-quoting tests.
  6. Agent protocol and adapters. CLI for all nine ops, local credential auth, idempotency-keyed store, MCP adapter, shared HTTP contract;
     CLI↔MCP parity tests, report edge cases, one real agent round-trip, CLI-without-Studio test.
  7. Miniapp boundary and release binding. internal/miniapp/ adapter (sole framework importer), miniapp.json, tracker-release.json,
     tracker verify-release, firewall test, served-bytes binding test.
  8. Reconciliation. Item mapping, evidence validation, claim-vs-observed split, six-state status, deviation review queue, persisted
     assessments; positive/negative matrices, necessary-work-not-creep, claim-alone-never-verified tests.
  9. GEA dashboard. Scaffold with re-verified pin, token-faithful theme, seven read-only views on real data, embed and serve, honesty badges;
     reproducible-build, view↔API-consistency, and no-mutation-audit checks.
  10. Sprite artifact and path. PlacementSprite tool with data-bundle-only schema (repo-path rejection test), Sprite profile, digest-pinned
      install bundle, thin transfer/invoke/retire integration following the existing Sprite adapter pattern; zero-cloud-calls build proof;
      D-S-gated steps explicitly listed.
  11. Dogfood, docs, and gates. Three-project baselines and first assessment, one real agent task on Tracker itself, user docs; then gofmt,
      go vet, go build ./..., full go test, GEA build, end-to-end local workflow exercise, and plans/execution/final_result.md with commands,
      results, evidence, Sprite status, and limitations.

  Validation Plan

  Each step's listed tests are the gate; the two highest-risk validations are the end-to-end local agent workflow in step 11 (real repos, real
  evidence, real assessment) and the Sprite path in step 10 (must prove transfer plus execution mechanics locally while cleanly stopping at
  the D-S cloud boundary). No phase is marked complete on code alone; every gate records PASS with its evidence reference.

  Risks / Open Questions

  • GEA API drift since inspection: mitigated by pin re-verification at scaffold and a small conventional app.
  • Invoking Studio's app.create and deploy.provision from Tracker's demo: mechanics confirmed against Studio's HTTP surface during step 8;
    any mismatch is recorded as a genuine blocker per the review, not worked around.
  • D-S gate: if withheld, work package 8-S is recorded as deferred with the artifact ready; the local POC is still fully delivered.
  • None of these block starting; no open questions require the owner before implementation.

  Reply go to start, or tell me what to adjust.
