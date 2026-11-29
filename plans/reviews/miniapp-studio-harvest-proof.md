# Harvest / import proof — miniapp-studio roadmap v2 candidate

Scratch: mktemp root, hand-written scratch manifest pointing at a
scratch dir holding ONLY `plans/reviews/miniapp-studio-roadmap-v2.md`
(no live state touched; nothing approved/resolved/adopted/assessed).

## Commands (verbatim)

```
$ ./tracker --root $SCRATCH/root harvest --project lab
project lab: 1 sources, 71 items (unsaved draft)
  src r:roadmap-v2.md sha256:ca8cef7363

$ ./tracker --root $SCRATCH/root import-roadmap --project lab
imported lab v1 (proposed): 71 items from 1 sources
```

(Source sha `sha256:4dd461e452fa75776249a1567d7457d4308e677b8b835506d2c11adff927b571`
as recorded in the scratch baseline.)

## Structural assertions (scripted against the imported JSON)

NOTE: this proof was re-run after the G0-D3 demotion, full
`- Role: task` classification, and the prompt7 role/edge
implementation landed. All counts below are executed outputs.

- Total items: 71 (1 root + 16 section parents + 54 leaves).
- Roles: 54 task / 17 section (explicit markers; `kind` stays
  `section` everywhere by design).
- Leaves with non-`Requires` acceptance criteria: 54 of 54.
- G0-D3: demoted to G0 section prose; absent from the import.
- Parents with children: 17 of 17.
- Dependency edges: 25, every target resolving to the intended
  item (incl. R1→{R0 gate, G0-D1}, R-chain per PII.5,
  P0-4→{P0-1,P0-2,P0-3}, U1-B3→P6-1, U1-B5→P8-1, P8-1→P6-1,
  P9-1→P8-1, F0-1→G0-D1, P2-2→F0-4, P7-3→P7-1, R5→{R2,P8-1},
  R6→{R1,R5}, R0→P1-1, G0-D1→P1-2).
- Importer warnings: none. Duplicate/ambiguous aliases: none
  (3 collisions found during authoring — `B0-B5`, `v0`, `R0`,
  one a real misroute — fixed and re-verified).
- Cycles: none (explicit DFS over the imported graph).
- Phase 0–9 order preserved; R0–R8 attach without renumbering;
  B-series vs R-series never confused; Roadmap A vs B items
  disjoint; G0-D2/D-4/D-5/G0-W1 have zero dependents;
  G0-D1's only dependents are F0-1 and R1.

## Handoff (deliverable D)

The candidate is REVIEW-READY as a document. The former
§11.2 blocker is REMOVED by the prompt7 `update-sources`
implementation (owner-gated, audited, recovery-tested).
Exact human path: (1) review this package; (2) decide W1 +
D-1/D-2/D-4/D-5 dispositions as explicit recorded decisions;
(3) as an explicit owner file operation, copy the reviewed
source into the checkout where the project's allowlist
permits (sources must resolve inside an allowlisted repo),
then run checkpointed `update-sources` followed by
`import-roadmap` for proposed v2; (4) review and approve
v2 before any assessment against it. No other human
command is required by this assignment.
