**Verdict: Conditional GO.** The plan is well grounded, and its major architectural decisions are sound: leave `kind` untouched, use a new backward-compatible `role` field, reuse the existing harvest validation path, and keep source updates CLI-only behind the existing owner checkpoint.&#x20;

prompt7_plan.md

prompt7_plan.md

prompt7_plan.md



I found **two issues to resolve before implementation** and one small scope inconsistency.

1\. **The 54 actionable roadmap items are not explicitly classified.** The importer defaults unmarked headings to `section`; criteria-bearing unmarked leaves only generate warnings. WP4 demotes G0-D3 but does not explicitly require adding `- Role: task` to the other 54 genuine work items. Consequently, the expected result of 54 actionable leaves and zero warnings is not established by the plan.&#x20;

prompt7_plan.md

prompt7_plan.md



2\. **The event-first recovery sequence needs a fail-closed rule.** Appending the event before updating the manifest is reasonable, but a crash can temporarily leave the ledger and manifest disagreeing. A retry mechanism alone does not prevent another operation from consuming the old manifest in that interval. Require per-project serialization and detection of an incomplete source update; operations that depend on the registered source must not silently proceed against stale state.&#x20;

prompt7_plan.md



3\. **Clarify the verification boundary.** The scope says all verification happens on throwaway roots, while WP6 calls for read-only ledger verification and head checks on live projects. Explicitly classify those as permitted read-only checks, with no live mutations.&#x20;

prompt7_plan.md

prompt7_plan.md



### **Send this instruction to the coding agent**

Reviewed `plans/prompt7_plan.md`. The plan is conditionally approved. Make the following focused amendments, then proceed directly to implementation. Do not start another plan-review cycle.

1. **Roadmap classification:** WP4 must explicitly mark every genuine actionable work heading in the corrected candidate with `- Role: task`. The expected 54 actionable leaves must remain actionable after import. Structural headings must remain sections. Preserve G0-D3 as closed historical prose, not an actionable item. Re-run the actual harvest/import and prove the expected 71 total items, 54 actionable leaves, 25 dependency edges, and zero warnings. Do not merely report the expected counts.
2. **Source-update recovery:** Preserve the event-first, atomic-manifest-write design, but add per-project serialization and fail-closed detection of an incomplete update. Until the manifest reflects the latest `RoadmapSourceUpdated` event, operations that consume the registered roadmap source must refuse to proceed against stale state and identify the required recovery action. Make retries idempotent and prove that concurrent attempts cannot produce conflicting manifest/event state. Test crashes after event append, after manifest rename, and around directory fsync.
3. **Verification boundary:** Clarify that live-project ledger verification and head comparison are permitted only as read-only checks. All mutations and functional integration tests remain confined to throwaway roots.

Keep all other approved scope boundaries and design decisions unchanged. In particular, no priority-ranking implementation, no live owner operations, no live imports or approvals, no monitored-repository writes, and no commits or pushes.

After amending the plan, implement and test the complete scope in this execution cycle. Report actual evidence and any remaining blockers; do not claim success based on expected counts or tests that did not execute.

With those corrections, I would authorize implementation. **Do not reopen the roadmap architecture or expand this into priority ranking.**