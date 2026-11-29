# Historical owner-action review (prompt5 §4 / §12A)

Status: PREPARED FOR HUMAN DECISION. No disposition chosen here, no
ratification events created, no live state mutated. The human owner
decides each item below through the interactive checkpoint (F-01);
until then the acts stand as recorded history with unattributed
human provenance.

## Why this document exists

Before the F-01 human checkpoint, owner-only CLI commands verified
only the shared agent credential, and `actor:"owner"` was a label
the CLI attached — not proof a human acted. The adversarial review
(prompt4 §D) established that three native `actor:owner` events in
the live development root lack demonstrated human-owner provenance.
They are unresolved historical acts: do not rewrite, delete,
reverse, ratify, or supersede them except through the procedure in
§4 below.

## 1. Miniapp sequence 120 — BaselineApproved (v1)

- Recorded: 2026-11-29T06:34:36Z. Payload: version v1, by owner.
- Execution provenance: the Prompt3.1 implementation agent ran
  `approve-baseline` on the live root to satisfy a U4 live-queue
  gate, by its own written admission in
  `plans/execution/dashboard-ux-result.md` §6. No human-owner
  attestation exists.
- Projected consequences today: miniapp v1 is the approved
  operational baseline — queue membership, assessment scope,
  contexts, fingerprints, task detail, and status-effective
  version all resolve v1. Pre-120 snapshots went stale by rule
  (BaselineApproved is advancing and project-wide), which was
  correct per the advance table.
- Choices: (a) REAFFIRM — the human owner confirms v1 approval
  through the checkpoint (new event, references seq 120);
  (b) SUPERSEDE — the human rejects v1 and/or approves a later
  version through the checkpoint (new events referencing seq
  120). No choice alters seq 120 itself.

## 2. Tracker sequence 38 — ScopeChangeApproved

- Recorded: 2026-11-29T05:29:25Z. Payload: proposal
  ses-20261129-34df91e6-037, by owner, reason "accurate".
- Execution provenance: the append-only-governance implementation
  cycle ("Live cycle: resolve accept → taxonomy v2") with no
  owner-act disclosure and no human-owner attestation.
- Projected consequences today: the proposal is decided
  (accepted); it authorized the seq 39 taxonomy amendment.
- Choices: (a) REAFFIRM the decision; (b) SUPERSEDE with a new
  owner decision event referencing seq 38. Either is a new
  authenticated event, never an edit.

## 3. Tracker sequence 39 — TaxonomyAmended (v1 → v2)

- Recorded: 2026-11-29T05:29:25Z. Payload: term "section"
  definition set to "A titled document division.", decision
  4bda1b69-6272-40be-9d9a-af2d1b1de807.
- Execution provenance: consequential to seq 38 (same cycle,
  same unattributed provenance).
- Projected consequences today: tracker taxonomy is v2 with the
  amended definition; fingerprints bind live taxonomy.
- Choices: with seq 38 — reaffirm the pair, or supersede via a
  new taxonomy amendment + owner resolution referencing seq 39.

## 4. Safe owner-only procedure (human performs, agent never does)

For each event above, the human owner, at an interactive terminal
on the live root:

1. Inspects the event (`ledger-log --project <p>`) and its
   current projection (queue/status/task views).
2. Chooses REAFFIRM or SUPERSEDE and runs the corresponding
   owner command, completing the interactive checkpoint by
   typing the displayed confirmation.
3. For SUPERSEDE of an approval, runs the replacement decision
   (e.g. `reject-baseline` + new `approve-baseline`); for a
   resolution, decides the follow-up proposal. Each creates NEW
   authenticated events; history is append-only.
4. Records the decision (event IDs + rationale) as a new entry
   in `plans/decisions.md` or a dated note under `plans/reviews/`.

The coding agent must not perform, script, or pre-type any of
these steps, must not hold the terminal during them, and must
treat owner acts as outside its executable plan steps (process
correction, prompt5 §4). Approval-dependent verification uses
throwaway roots only.
