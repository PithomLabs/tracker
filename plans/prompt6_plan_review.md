**Not approved as written. One structural gap needs to be closed first.** The rest of the plan is sound, and I would not reopen its overall approach.

### **Required correction: prove that imported leaf items are actionable**

The existing baseline's central defect is that all 48 items were imported with `kind: section`. Prompt6's objective is to replace that heading inventory with a useful engineering work breakdown.

Prompt6's execution plan improves the Markdown structure and acceptance criteria, but it does not explicitly establish that the importer's supported syntax can produce actionable item kinds rather than importing the new leaf headings as more `section` entries.

More acceptance criteria do not, by themselves, fix that problem.

Add this requirement to WP2, WP4 and WP5:

### Mandatory importer actionability gate

The existing v1 baseline has 48 items, all classified as `section`. This is a primary defect being corrected, not an incidental observation.

Before authoring the corrected roadmap:

1. Inspect the actual Tracker importer implementation and identify its supported item-kind vocabulary and the exact Markdown syntax or rules that determine item kinds.
2. Establish whether the importer supports independently actionable leaf work items, distinct from structural section nodes.
3. Verify how acceptance criteria are extracted and whether `Requires <Alias>` dependency bullets are also incorrectly interpreted as acceptance criteria.
4. Establish whether aliases can collide and whether ambiguous aliases silently resolve to the first occurrence.

During scratch validation, report:

- Total imported items.
- Item counts by `kind`.
- Structural section count.
- Actionable leaf count.
- Number of actionable leaves with explicit acceptance criteria.
- Number of parent nodes with children.
- Dependency edge count and unresolved references.
- Duplicate or ambiguous aliases.

**Acceptance gate:** Every independently assessable engineering work package must import with the appropriate supported actionable kind. Structural headings must remain structural rather than becoming fake tasks.

Do not invent an unsupported Markdown marker or edit generated baseline JSON to force the desired result.

If the current importer cannot represent actionable work items, explicitly report this as a Tracker interface limitation. Do not declare the rebuilt baseline successful merely because the scratch import is warning-free. Identify the smallest necessary Tracker capability change and leave implementation outside this assignment.

### **Approval disposition**

Conditional approval

No other foundational blocker requires changing the execution plan.

The following decisions should remain untouched:

- No owner operations, including on scratch roots.
- No live assessment or live ledger writes.
- Preserve v1 and the existing assessment byte-for-byte.
- Use the corrected source plus scratch import proof when live v2 import is unavailable.
- Preserve the D-4 scope distinction and the W1 PILOT/ADOPT discrepancy.
- No Tracker redesign, monitored-repository changes, commits or pushes.

Once that actionability gate is incorporated into `plans/prompt6_plan.md`, **proceed with execution. Do not create another planning or review cycle.**