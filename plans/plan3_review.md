## prompt

just so we are aligned, as POC I want this Tracker agent to be local-first only but Sprites-ready as POC as well, the latter is the POC that Miniapp Studio is ready to deploy to Fly Sprites

## answer

Aligned. The distinction is that **Tracker is local-first as a product, while its POC also proves that Miniapp Studio can deploy a Miniapp-based Tracker integration to Fly Sprites.** I had interpreted “local-only” too broadly and treated a local Studio deployment target as necessary. That was the wrong interpretation.

I’ll use this boundary going forward:

### **1. Tracker’s primary operating model: local-first**

- Tracker runs locally.
- Its state, roadmaps, plans, prompts, assessments and evidence remain on the local machine, with Tracker-owned planning records under `tracker/plans/`.
- It observes explicitly configured local repositories without modifying them.
- The user's chosen coding agent interacts with Tracker through the CLI, with MCP and HTTP as complementary interfaces.
- No cloud database, GitHub API, Box integration or remote repository indexing is required for the core POC.

### **2. The integration POC: Miniapp Studio → Fly Sprites**

Separately, Tracker provides a Miniapp integration artifact that Miniapp Studio can validate, register and deploy to a **Fly Sprite**. This demonstrates that Studio's Sprite deployment path works with a real, useful application—not just a synthetic example.

The important distinction is that deploying the Miniapp integration to a Sprite does **not** move Tracker's local repositories or primary data store into the cloud. A Sprite cannot automatically access the user's local filesystem; the POC must not imply otherwise. Any Sprite-side demonstration should use explicitly provided test data or a deliberately scoped data exchange.

### **3. Implications for the roadmap**

Two contract details remain important:

- Studio already models Sprite deployments through `ResourceSprite`. We do **not** need to invent a local app-deployment target.
- Framework's `ToolDeployment.Placement` describes per-tool execution placement. `PlacementLocal` is not a local application deployment target.

I’ll also treat Tracker's GEA dashboard as the local Tracker interface, separate from the Miniapp deployment artifact. We only need to solve GEA artifact binding if the roadmap explicitly requires that dashboard to be bundled into the deployed Miniapp.

**Updated architectural verdict:** The local Studio deployment-target concern is withdrawn. The roadmap should preserve the local-first Tracker core and use the existing Studio Sprite lifecycle for the integration proof. The separate concern about ensuring Git worktree operations never modify a monitored repository's `.git` metadata remains valid.

That is the boundary I’ll apply to subsequent roadmap reviews and implementation prompts.


## **Verdict: Not approved as-is — two remaining blockers**

v3 is a substantial improvement. It resolves the **GEA manifest-binding problem** and correctly distinguishes Framework manifest validation, Framework registry admission, and Studio's separate MiniappSpec and deployment contracts. The disposable-clone approach also fixes the specific problem of creating worktree metadata inside a monitored repository.

However, two issues still prevent approval.

### **1. The Sprite-readiness requirement has been dropped**

This is the most important scope mismatch.

Your requirement is **local-first Tracker, with a separate POC demonstrating that Miniapp Studio can deploy the Tracker Miniapp to Fly Sprites**. Local-first does not mean that the POC must exclude cloud deployment altogether.

v3 explicitly excludes Studio-hosted deployment and cloud execution. Its lifecycle demonstration stops at `app.create`, records deployment status as `none`, and withdraws provision and retire. It also defines the Miniapp tools as `PlacementLocal`.&#x20;

plan3(20261129-024838).md

plan3(20261129-024838).md

plan3(20261129-024838).md



That demonstrates registration, **not Sprite deployment readiness**.

The correction should be a separate, explicitly bounded Sprite deployment lane:

- Keep Tracker's authoritative data, local repository observation, planning records and primary operating mode local.
- Define a Sprite-compatible Miniapp deployment artifact, with the appropriate Sprite tool placement.
- Use Miniapp Studio's existing Sprite deployment lifecycle to demonstrate provisioning and a successful ready state.
- Do not give the Sprite implicit access to local repositories or local Tracker data. Any such access requires an explicitly designed and authorized connection.
- Keep actual cloud provisioning behind an explicit owner-approval gate.

This does **not** require introducing the proposed local Studio deployment target D-X. That is a different issue and can remain deferred.

### **2. The executor still does not enforce the read-only guarantee**

The disposable clone prevents ordinary test execution from writing into the clone's original object storage through shared hardlinks, and it avoids creating worktree metadata in the monitored checkout.

But the plan runs repository-controlled test/build code as a process on the same machine. That process can potentially discover the original repository path and write to it directly. The six-point pre/post check is detection after execution, not prevention; it also does not comprehensively prove that every file in the source repository remained unchanged.&#x20;

plan3(20261129-024838).md



The distinction matters: **a disposable clone is an execution workspace, not an operating-system security boundary.**

For the promised read-only invariant, require an actual isolation boundary: for example, an unprivileged process in an OS sandbox where the monitored source is inaccessible or mounted read-only, and only the disposable clone and designated scratch paths are writable. Fail closed when that isolation is unavailable. Add tests that attempt to modify both source files and `.git` metadata and prove the writes are denied—not merely detected afterward.

If v3 intends to accept a weaker, trust-based threat model, it must explicitly narrow its read-only guarantee. I would not approve the current stronger claim with only post-execution checks.

### **What I would preserve**

The following v3 decisions should remain unchanged:

- Generic Tracker core and thin Miniapp adapter.
- Local-first filesystem persistence and canonical `plans/` organization.
- External `tracker-release.json` binding; no undocumented Miniapp manifest fields.
- Honest separation of the Framework and Studio contract systems.
- CLI-canonical agent protocol, with MCP and HTTP adapters.
- GEA as the Tracker dashboard framework, not a replacement for Miniapp.
- Generic roadmap interpretation and project-specific terminology.
- Independent evidence collection and human-approved baselines.

**Next revision should be a narrow amendment, not another roadmap rewrite:** restore the Sprite deployment proof as a distinct POC lane, strengthen execution isolation to enforce source immutability, and retain the rest of v3.

Once those two points are resolved and their acceptance tests are specified, I would be comfortable approving the roadmap as the implementation baseline.