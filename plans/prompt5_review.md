**Not approved yet.** The overall WP0–WP10 sequencing is sound, the findings are mapped comprehensively, and I agree with the decision to keep all live owner operations outside agent execution. However, I see **three foundational issues that must be resolved in the plan before implementation**.

### **1. D1 — The proposed owner authorization is not a sufficiently strong boundary**

The plan proposes an interactive TTY ceremony, MAC grants, and `$HOME/.tracker/owner.key` protected by mode `0600`.&#x20;

prompt5_plan.md



The problem: `0600` does not prevent another process running under the same OS identity from reading the key. Nor does checking for a TTY prove that a human is confirming the operation. An agent capable of spawning or controlling a pseudo-terminal may be able to automate the confirmation.

This risks repeating F-01 with a more sophisticated-looking mechanism.

**Required amendment:** establish an actual owner-presence boundary. Prefer a hardware-backed signer or OS-mediated user-presence authorization that signs the exact operation fingerprint. Alternatively, require a genuinely separate OS identity for agents and protect the owner authorization mechanism from that identity.

Do not claim F-01 is fixed merely because a terminal confirmation occurred. Explicitly state the threat model and what prevents an agent from obtaining or exercising owner authority.

### **2. D2 — Validation coverage must itself be governed**

The plan introduces a coverage map in the project manifest, including an optional `*` project-wide validation rule.&#x20;

prompt5_plan.md



That mapping determines what evidence is sufficient to declare work verified. It is therefore authoritative governance configuration.

The plan must explicitly define:

- Coverage mappings are versioned and owner-approved.
- Agent edits to a project manifest cannot silently change validation coverage.
- Coverage changes are represented in the append-only governance history.
- Context snapshots and fingerprints bind to the approved coverage version.
- Project-wide `*` coverage requires explicit owner authorization.

Also, a Git HEAD SHA alone is insufficient to identify the exact tested work when the disposable execution copy contains dirty, untracked, deleted or renamed files.

Require a content digest of the actual effective worktree/execution snapshot, not just its HEAD.

### **3. D3 — Automatically advancing an unanchored ledger is dangerous**

The plan says that a hash-valid ledger longer than its anchor automatically advances the anchor.&#x20;

prompt5_plan.md



This creates an ambiguity: a legitimate crash after append and an unauthorized process appending a fabricated, hash-valid event can look identical.

A forged owner event appended to the ledger could be accepted when verification advances the anchor.

**Required amendment:** do not automatically trust an unanchored suffix merely because its hashes are valid. Require independently verifiable append intent or an explicit, owner-authorized recovery procedure. Preserve the original bytes and document the recovery decision. Add a regression test for an unauthorized hash-valid appended event.

### **What is already good**

I approve the overall structure:

- WP0 establishes the live-state safety freeze.
- WP1–WP4 address the four critical governance invariants.
- WP5 separates historical owner-event disposition from implementation.
- WP6–WP8 handle reliability and operational defects.
- WP9 makes browser verification reproducible.
- WP10 requires final evidence and checks that live ledger heads remain unchanged.

The test-only grant approach and separate human checkpoint for historical events are also sensible, subject to the authorization correction.&#x20;

prompt5_plan.md

prompt5_plan.md



**My instruction:** revise `plans/prompt5_plan.md` to resolve these three issues. Keep the existing work-package structure and sequencing. Do not start implementation yet.

Once these amendments are made, I expect to approve the plan without another broad review cycle.