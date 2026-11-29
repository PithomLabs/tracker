I would implement this as **three coordinated workstreams, one shared platform, and one tightly controlled first application**.

Given the less-than-24-hour window, my strongest recommendation is that we do not attempt to build a complete project-management product now. We should establish its architecture, freeze its MVP, and deliver a working, read-only engineering-governance vertical slice against our actual Miniapp Studio repositories.

The objective is to produce something demonstrable without jeopardizing the existing Miniapp Framework and Studio work.

# **1. Overall implementation strategy**

Workstream A

**Miniapp Framework**

Continue the existing framework roadmap. Preserve the newly accepted DBOS W1 decision and existing Class A–D contracts.

Workstream B

**Miniapp Studio**

Continue building the universal application platform. Expose reusable capabilities rather than introducing project-management-specific platform primitives.

Workstream C

**Engineering Project Management**

Build a separate Studio-based application that manages roadmaps, implementation evidence, delivery progress, MVP boundaries, and scope deviations.

The dependency is:

**Framework → Studio → Engineering Project Management**, but development is concurrent. Each workstream consumes versioned contracts from the others rather than waiting for the previous one to be declared complete.

# **2. Implementation phases**

## **Phase 0 — Freeze the scope**

Mandatory first step

Before implementation, establish the boundaries of all three workstreams.

Deliverables:

1. `docs/engineering-governance/charter.md` — purpose, users, responsibilities, and non-goals.
2. `docs/engineering-governance/mvp.md` — precise MVP boundary and acceptance criteria.
3. `docs/engineering-governance/development-model.md` — how the three workstreams interact.
4. `docs/engineering-governance/dependency-map.md` — shared contracts and dependencies.

The engineering project-management application must remain a domain application, not become a new subsystem embedded into Miniapp Studio's core.

## **Phase 1 — Establish the roadmap baseline**

This is the most important functional component.

The application must understand what we have actually committed to building.

Deliverables:

- A canonical roadmap representation.
- Framework roadmap imported and mapped.
- Studio roadmap imported and mapped.
- Engineering Project Management roadmap established.
- Each work package linked to acceptance criteria, dependencies, and source documents.
- A versioned, immutable baseline against which progress can be assessed.

Every roadmap item needs an identifiable reference. We should preserve existing plan documents rather than replacing them with an entirely new planning system.

## **Phase 2 — Build the evidence collection layer**

Start with read-only GitHub integration.

The application should collect:

| Source            | Evidence collected                        |
| ----------------- | ----------------------------------------- |
| Git repositories  | Source changes and commit history         |
| Pull requests     | Implementation activity and review status |
| GitHub Actions    | Build, test, and CI results               |
| Roadmap documents | Approved requirements and decisions       |
| Test reports      | Acceptance and regression evidence        |

Every evidence item should retain its provenance: repository, commit SHA, PR, CI run, document reference, or test result.

An agent's statement that something is finished is not acceptance evidence.

## **Phase 3 — Implement the reconciliation engine**

This is the actual ScopeGuard-inspired functionality.

The engine compares:

`Approved roadmap ↔ Actual implementation ↔ Verification evidence`

It produces a status for each roadmap item:

| Status                  | Meaning                                                     |
| ----------------------- | ----------------------------------------------------------- |
| Not started             | No demonstrated implementation                              |
| In progress             | Work is underway                                            |
| Implemented, unverified | Code exists, acceptance not demonstrated                    |
| Verified                | Acceptance evidence satisfies requirements                  |
| Blocked                 | A dependency or unresolved issue prevents completion        |
| Scope deviation         | Implementation exceeds or contradicts the approved baseline |

The engine should identify unaccounted-for implementation, missing acceptance evidence, architectural drift, and unapproved scope expansion.

**Important:** Progress must be evidence-based. We should not invent weighted completion percentages or let agents declare their own work accepted.

## **Phase 4 — Build the application on Miniapp Studio**

The first application should be deliberately small.

Expected screens and capabilities:

1. **Portfolio overview:** the three workstreams and their progress.
2. **Roadmap explorer:** milestones, requirements, work packages, and dependencies.
3. **Evidence explorer:** source changes, CI results, tests, and acceptance records.
4. **Scope deviation report:** work outside the approved boundary and its implications.
5. **Change request management:** proposals to accept, reject, defer, or authorize scope changes.

The application uses Studio's existing authentication, tenant isolation, services, capability registration, and application lifecycle wherever available.

It must not duplicate those functions.

## **Phase 5 — Add governed AI agents**

AI agents should assist with engineering governance, not become the source of truth.

Initial agent responsibilities:

- Roadmap analyst.
- Repository investigator.
- Implementation progress assessor.
- Architecture compliance reviewer.
- Scope deviation investigator.
- Evidence and release readiness assessor.

Use the same reasoning → deterministic validation → governed execution pattern described in the Hearth review. In particular, consequential actions need authoritative approval, idempotency, durable records, and honest handling of unknown outcomes.&#x20;

hearth_review\.md



No autonomous roadmap modifications or self-approval.

# **3. Class A–D support**

All three workstreams must respect the existing Miniapp Framework execution model.

| Class | Engineering application example                                            |
| ----- | -------------------------------------------------------------------------- |
| A     | Read repository information and produce reports                            |
| B     | Prepare internal roadmap or assessment updates                             |
| C     | Perform appropriately authorized consequential integrations                |
| D     | Durable multi-step engineering workflows, including approvals and recovery |

Classification remains at the capability/tool boundary, not simply at the application level.

The new Engineering Project Management application must not automatically inherit W1's DBOS authorization. Any new Class D workload needs its own applicable workload decision. The W1 DBOS adoption is valuable, but it is not blanket authorization.

# **4. Expected deliverables**

I would keep the initial deliverables under one dedicated directory, without prematurely scattering new concepts across the framework and Studio repositories.

**Proposed documentation structure**

Initial architectural and implementation artifacts

**docs/engineering-governance/**

charter.md

mvp.md

development-model.md

dependency-map.md

architecture.md

roadmap-model.md

evidence-model.md

scope-governance.md

agent-governance.md

acceptance-criteria.md

implementation-plan.md

The initial functional deliverables should be:

| Deliverable               | Acceptance outcome                                                     |
| ------------------------- | ---------------------------------------------------------------------- |
| Roadmap baseline          | Existing roadmaps represented without losing their original references |
| GitHub evidence ingestion | Actual repository activity can be inspected                            |
| Reconciliation engine     | Requirements compared with implementation and evidence                 |
| Deviation reporting       | Unapproved work and missing evidence identified                        |
| Studio application shell  | The product runs as a Studio-based application                         |
| Demonstration             | Real Miniapp Framework and Studio progress assessed                    |

# **5. The less-than-24-hour execution plan**

This is how I would prioritize the available window.

**Priority 0 — Scope freeze**

Must deliver

Hours 0–2

Establish the three workstreams, boundaries, dependencies, and acceptance criteria.

**Priority 1 — Roadmap baseline**

Hours 2–5

Extract and map existing roadmap commitments into a versioned baseline.

**Priority 2 — Evidence and reconciliation**

Hours 5–13

Build the first read-only repository evidence collector and deterministic reconciliation report.

**Priority 3 — Studio integration**

Hours 13–19

Produce the thinnest working application view supported by the existing Studio capabilities.

**Priority 4 — Verification and demonstration**

Hours 19–24

Test the actual assessment against the repositories, review false positives, document limitations, and prepare the demonstration.

These are prioritization windows, not a promise that the entire application will be production-ready within 24 hours.

# **6. Explicitly excluded from the first MVP**

To protect the deadline, I would prohibit:

- Building a general Jira or Linear replacement.
- Implementing autonomous code modification, merging, or deployment.
- Supporting every external project-management integration.
- Building a universal analytics engine.
- Introducing new framework primitives solely for the project-management application.
- Building a sophisticated weighted progress or AI scoring system.
- Expanding into resource planning, budgeting, or personnel management.

Those can be considered after the first working vertical slice.

## **My proposed definition of success**

At the end of the initial implementation, we should be able to open Miniapp Studio's engineering-governance application and ask:

> Given the approved roadmaps of Miniapp Framework and Miniapp Studio, what has actually been implemented, what has been verified, what remains incomplete, and where has development moved beyond the approved MVP?

The application should answer using actual repository evidence and clearly identify anything it cannot verify.

**That is the first deliverable. Not a generic project tracker, not another AI coding agent, and not a second platform.**

One final discipline: I would make the first implementation plan itself an approved baseline. Any coding agent working on these deliverables must follow it, report deviations, and request authorization before expanding scope. That way, we apply the very engineering-governance principles we are building from the first commit.


## prompt

how exactly is the agent supposed to work? is there a UI, CLI or MCP support? give me high level overview, brief concise reply only

## answer

Yes. It should support **UI, CLI, and MCP**, backed by one shared Miniapp Studio service layer—not three separate implementations.

## **How the agent works**

**1. Collect evidence**

Roadmaps · GitHub commits · PRs · CI · tests

**2. Analyze**

Agent compares actual development against approved commitments

**3. Validate**

Deterministic rules check requirements, evidence, dependencies and scope

**4. Report and recommend**

Progress · missing evidence · blockers · scope deviations

**5. Govern decisions**

Human accepts, rejects, defers or authorizes changes

## **Three interfaces**

| Interface | Responsibility                                                                                        |
| --------- | ----------------------------------------------------------------------------------------------------- |
| **UI**    | Roadmap dashboards, evidence exploration, reports, approvals and oversight                            |
| **CLI**   | Canonical agent interface for running assessments, inspecting status and managing approved operations |
| **MCP**   | Lets Codex, Claude Code, OpenCode and other compatible agents discover and invoke Studio capabilities |

All three call the same authenticated HTTP/API and Go domain services. Authorization is enforced centrally, not delegated to the interface or LLM.

## **Where the agent runs**

The agent can operate in a Fly Sprite as a development workspace. Miniapp Studio's Machine-hosted Control Plane remains authoritative for roadmap records, evidence, permissions and decisions.

**My recommendation:** start with a read-only assessment agent, then introduce governed write capabilities. Class D durable orchestration can follow when explicitly authorized for this workload; W1's DBOS adoption does not automatically authorize it.

The key principle: **the agent investigates and recommends; Miniapp Studio governs and records; humans authorize changes.**



## prompt

give me detailed workflow so I have general idea of how it will work, I am tracking the progress of both Miniapp framework at github.com/PithomLabs/miniapp and Miniapp Studio at github.com/PithomLabs/miniapp-studio, the latest codebase is stored locally, I want the agent Go module as github.com/PithomLabs/tracker which itself should be the Miniapp Studio POC demo, my only requirement is that every plan, every prompt are all stored locally as plans folder under the repo root folder (the demo could add Box connector but for now let us keep it simple via local folder only) as POC, I do not want ceremonious detailed planning, we need to hit the ground up and running in no time without sacrificing the crucial planning documentation at every step of the software engineering lifecycle


## answer

I would build `tracker` as a **local-first engineering-governance agent and the first Miniapp Studio POC application**. Its job is to understand the approved plans, inspect the actual code in both repositories, compare implementation against commitments, and report evidence-backed progress.

The important design decision is that **Tracker does not replace your coding agents. It supervises the engineering lifecycle in which Codex, Claude Code, OpenCode and other agents do the implementation.**

# **1. Overall architecture**

New repository

`github.com/PithomLabs/tracker`

The standalone Go module and Miniapp Studio POC application.

**Local workspace**

`miniapp/`

Framework checkout

`miniapp-studio/`

Studio checkout

`tracker/plans/`

All Tracker plans and prompts

**Tracker Agent**

Repository discovery · Roadmap analysis · Evidence collection · Reconciliation · Scope monitoring

**CLI**

Agent operations

**UI**

Studio dashboard

**MCP**

Agent integration

The local checkouts are authoritative for the initial assessment. GitHub is the remote reference, not a substitute for the latest local working tree.

I would make the repository locations configurable rather than hardcoding directory assumptions.

# **2. The complete workflow**

## **Step 1 — Bootstrap and discover the repositories**

You start Tracker from its repository root.

It discovers:

| Repository                  | What Tracker discovers                                                    |
| --------------------------- | ------------------------------------------------------------------------- |
| `PithomLabs/miniapp`        | Framework source, plans, ADRs, tests, implementation                      |
| `PithomLabs/miniapp-studio` | Studio source, plans, ADRs, tests, implementation                         |
| `PithomLabs/tracker`        | Its own development plans, prompts, implementation and assessment history |

The discovery process records:

- Local repository path, branch and HEAD SHA.
- Git status, including uncommitted and untracked files.
- Latest commits and changed-file history.
- Repository origin and remote branch information.
- Relevant roadmap documents, implementation plans and architectural decisions.

It must never automatically pull, checkout, reset or modify either monitored repository.

**Output:** a local workspace inventory and a snapshot of the actual starting state.

## **Step 2 — Import the existing roadmaps**

Tracker examines the existing planning documents in the two repositories.

For example:

```
miniapp/
  plans/
  docs/adr/
  docs/

miniapp-studio/
  plans/
  docs/architecture/
  docs/
```

It extracts roadmap commitments, milestones, work packages, acceptance criteria, dependencies, architectural decisions and explicit exclusions.

An AI agent assists with understanding and mapping the documents into a common roadmap representation.

The important point: it does not silently replace your existing plans.

Each roadmap item gets an identifier, for example:

```
FW-001  Framework capability contracts
FW-002  Class A-D execution model
FW-003  Durable execution

ST-001  Studio control plane
ST-002  Tenant isolation
ST-003  Agent integration
```

These are illustrative IDs, not assertions about the current implementation.

**Human checkpoint:** you approve the initial baseline. Tracker then records the source document hashes and repository SHAs so subsequent assessments can identify changes to the baseline.

## **Step 3 — Collect implementation evidence**

This is where Tracker becomes more useful than a conventional task tracker.

It inspects actual code changes and technical evidence:

| Evidence source   | What it establishes                                 |
| ----------------- | --------------------------------------------------- |
| Git history       | What changed and when                               |
| Working-tree diff | What is being implemented now                       |
| Go source         | Which implementation components exist               |
| Tests             | Which behaviors are covered                         |
| Test results      | Which behaviors actually passed                     |
| ADRs              | Which architectural decisions govern implementation |
| Roadmap documents | What was originally authorized                      |

Initially, this is entirely local filesystem and Git inspection. **No Box connector, external project-management integration, or cloud file store.**

Tests are run only through approved, configured commands. Tracker must not automatically execute arbitrary scripts or production operations just because it discovers them.

## **Step 4 — Agent performs roadmap reconciliation**

This is the central intelligence of Tracker.

For each roadmap commitment, the agent investigates:

1. Does the corresponding implementation exist?
2. Can the implementation be linked to actual code?
3. Are there relevant tests?
4. Did those tests pass?
5. Are architectural constraints respected?
6. Does the implementation correspond to approved scope?
7. Are there unresolved dependencies?

The LLM proposes a structured assessment. Deterministic Go validation checks its references, evidence and allowed status transitions.

The assessment statuses would be:

| Status                  | Interpretation                                       |
| ----------------------- | ---------------------------------------------------- |
| Not started             | No implementation demonstrated                       |
| In progress             | Work is demonstrably underway                        |
| Implemented, unverified | Source exists, acceptance not established            |
| Verified                | Acceptance evidence satisfies the requirement        |
| Blocked                 | A dependency or unresolved problem prevents progress |
| Deviation review        | Work appears inconsistent with the approved baseline |

A crucial distinction: **unmapped code is not automatically scope creep.**

It might be necessary infrastructure, refactoring, security remediation or legitimate implementation work. Tracker flags it for review instead of making an unsupported judgment.

## **Step 5 — Produce the engineering assessment**

Tracker generates a report for both repositories and the combined platform.

For example:

**Engineering portfolio**

**Miniapp Framework**

Illustrative assessment

Needs review

Implementation progress, acceptance gaps, architectural deviations and unresolved work packages.

**Miniapp Studio**

Illustrative assessment

Needs review

Implementation progress, roadmap coverage, integration gaps and delivery dependencies.

**Cross-project findings**

- Framework capabilities blocking Studio.
- Studio capabilities blocking Tracker.
- Unmapped code changes.
- Acceptance evidence still missing.
- Proposed scope changes.

No fabricated percentage completion. Progress calculations should be based on accepted roadmap items and their verification status, with the underlying evidence available for inspection.

## **Step 6 — Human decisions and controlled implementation**

Suppose Tracker detects that an agent added a feature outside the approved MVP.

It prepares a deviation report:

- What changed?
- Which files and commits introduced it?
- Which roadmap requirement does it support, if any?
- Why does it appear outside the approved scope?
- What dependencies and risks does it introduce?
- Should we accept, reject, defer or formally incorporate it?

You decide.

Once approved, Tracker records the decision against the roadmap baseline.

The same process governs changes to the framework and Studio roadmaps.

## **Step 7 — Use Tracker throughout the development lifecycle**

This is the repeating engineering loop:

1

Select an approved roadmap item

2

Generate and save the implementation prompt

3

Coding agent performs the work

4

Record changed files and implementation outcome

5

Run approved tests and verification

6

Tracker reconciles implementation against roadmap

7

Human reviews and accepts or rejects

8

Update progress and continue

Every meaningful engineering task leaves a record. That means you can reconstruct not only what was built, but why it was authorized, which prompt instructed the agent, and how the result was verified.

# **3. Your mandatory&#x20;**`plans/`**&#x20;requirement**

I would treat this as a non-negotiable repository invariant.

All Tracker plans, prompts, decisions and engineering assessment records live under the repository root's `plans/` directory.

Proposed structure:

```
tracker/
├── go.mod
├── tracker.yaml
├── cmd/
│   └── tracker/
├── internal/
│   ├── workspace/
│   ├── roadmap/
│   ├── evidence/
│   ├── reconcile/
│   ├── agent/
│   └── report/
│
└── plans/
    ├── README.md
    ├── roadmap-baseline.md
    ├── architecture.md
    ├── decisions.md
    ├── prompts/
    │   ├── prompt01.md
    │   ├── prompt02.md
    │   └── ...
    ├── execution/
    │   ├── prompt01_plan.md
    │   ├── prompt01_result.md
    │   └── ...
    └── assessments/
        ├── initial-assessment.md
        └── ...
```

I would preserve your existing prompt convention:

- `promptNN.md`: the exact prompt given to the coding agent.
- `promptNN_plan.md`: the short execution plan and verification checkpoints.
- `promptNN_result.md`: actual changes, test results, deviations and outstanding issues.

Not every minor action needs a lengthy plan. The documentation must be complete, not ceremonious.

**Critical rule:** the agent must save the prompt before executing it. The result must reference the exact prompt and plan used. No undocumented agent instructions.

# **4. How the interfaces work**

| Interface | Role                                                                       |
| --------- | -------------------------------------------------------------------------- |
| CLI       | Canonical operational interface; scan, assess, report, inspect and propose |
| Studio UI | Visual roadmap, evidence explorer, portfolio dashboard and human decisions |
| MCP       | Exposes the same authorized capabilities to external coding agents         |
| HTTP API  | Shared application contract behind the interfaces                          |

The initial CLI could expose these operations:

```
tracker workspace scan
tracker roadmap import
tracker baseline review
tracker assess
tracker report
tracker scope inspect
tracker change propose
```

These are proposed commands, not existing implementations.

For the POC, I would make CLI and local assessment work first, with a thin Studio UI for viewing the results. MCP can expose the same services without implementing separate logic. We should reuse existing framework and Studio transports wherever their local implementations support the required contracts.

# **5. How I would structure the first implementation**

I would keep it to five increments.

| Increment | Deliverable                                                            |
| --------- | ---------------------------------------------------------------------- |
| 1         | Go module, local workspace discovery and `plans/` discipline           |
| 2         | Roadmap import and approved baseline for both repositories             |
| 3         | Git/source/test evidence collector                                     |
| 4         | AI-assisted reconciliation with deterministic validation               |
| 5         | Miniapp Studio demonstration: portfolio, roadmap and deviation reports |

The first demo should be able to identify real roadmap items in both repositories, relate them to the actual local codebase, show which have verified evidence, and identify unapproved or unexplained changes.

## **6. Three architectural decisions I would lock before coding**

**First: Tracker is a standalone Go application module.**

Its module path is:

```
module github.com/PithomLabs/tracker
```

It should use the Miniapp Framework as its execution foundation and integrate with Studio through its supported application contracts. I would avoid importing Studio's entire internal application module as a dependency; Tracker should remain independently buildable and reusable.

**Second: local filesystem is the first connector.**

Create a narrow repository/evidence source interface. The initial implementation reads local directories and Git metadata. Box can become another adapter later without changing the reconciliation model.

**Third: Tracker is read-only against the two monitored repositories.**

It can generate plans, prompts, reports and proposals in its own repository. It cannot autonomously edit the framework or Studio roadmap, create commits, push code, or change the approved scope.

This gives us a safe first implementation and a clear path to more autonomy later.

**My recommendation:** start with Increment 1 and Increment 2, but do not spend hours perfecting the architecture. The first meaningful milestone is for Tracker to discover the real local checkouts of `miniapp` and `miniapp-studio`, import their current plans, and produce an initial evidence-linked roadmap assessment. That is the foundation of the entire POC.





## prompt

second requirement: Use [https://github.com/dashersw/gea](https://github.com/dashersw/gea) as the UI framework, give me minimal UI screen so I can see the workflow, I want the same Miniapp Studio UI design and layout


## answer


Agreed. I would make **GEA the mandatory UI framework for Tracker**, while preserving the visual language and navigation structure of Miniapp Studio.

I checked the current GEA repository. It is a compiler-first reactive JavaScript framework using JSX, TypeScript, Vite, and proxy-based stores. It also provides headless UI primitives through `@geajs/ui`. Its examples include dashboards and a Jira-style application, which are useful starting references.  [GEA repository](https://github.com/dashersw/gea?utm_source=chatgpt.com) · [Dashboard example](https://github.com/dashersw/gea/tree/main/examples/dashboard?utm_source=chatgpt.com) · [Jira-style example](https://github.com/dashersw/gea/tree/main/examples/jira_clone?utm_source=chatgpt.com).

## **1. Proposed Tracker UI**

**TRACKER**

Engineering Control Center

Local POC

**WORKSPACE**

**Overview**

Repositories

Roadmap

Assessments

Evidence

Deviations

Plans & Prompts

Miniapp Studio based

# **Engineering Overview**

Roadmap progress across your engineering portfolio

# **2**

Repositories

# **0**

Assessments yet

**Connected repositories**

**miniapp**

Miniapp Framework

Local checkout

**miniapp-studio**

Miniapp Studio

Local checkout

**Assessment workflow**

1

Discover repositories

2

Import approved roadmaps

3

Collect implementation evidence

4

Reconcile code against roadmap

5

Review scope deviations

**Initial assessment pending**

Run the first scan to establish the actual implementation baseline.

Conceptual screen mockup, not a running Tracker application. The visual treatment illustrates the proposed layout.

## **2. Minimal screen set**

I would initially implement only five screens:

| Screen       | Purpose                                               |
| ------------ | ----------------------------------------------------- |
| Overview     | Combined progress of Framework, Studio and Tracker    |
| Repositories | Local paths, branch, HEAD SHA and working-tree status |
| Roadmap      | Milestones, requirements and acceptance status        |
| Assessment   | Agent findings, evidence and reconciliation           |
| Deviations   | Scope changes requiring your decision                 |

Plans and prompts should be accessible through the sidebar, with their actual Markdown files stored locally under `tracker/plans/`.

## **3. GEA implementation structure**

```
tracker/
├── cmd/tracker/
├── internal/
│   ├── workspace/
│   ├── roadmap/
│   ├── evidence/
│   ├── reconcile/
│   └── server/
├── web/
│   ├── src/
│   │   ├── app.tsx
│   │   ├── stores/
│   │   ├── components/
│   │   ├── layouts/
│   │   └── views/
│   ├── index.html
│   ├── vite.config.ts
│   └── package.json
└── plans/
```

GEA handles presentation and reactive state. Go handles repository inspection, roadmap reconciliation, authorization and agent orchestration.

## **4. Important design constraint**

We should inspect and reuse Miniapp Studio's actual existing UI components, layout, navigation, typography, spacing, colors, and interaction patterns from the local checkout.

The goal is not merely to create something visually similar. It is to establish a reusable design system so future Miniapp Studio applications can share the same appearance.

**One distinction:** GEA is the frontend framework; Miniapp remains the application framework and execution model. We must not let adopting GEA introduce a competing application runtime or weaken Miniapp's artifact validation and admission boundaries.

My recommendation is to make the first deliverable a working GEA dashboard with real local repository discovery, even before adding AI assessment. That gives you a visible, usable Miniapp Studio POC immediately.


## prompt

this is how I want it to work: I only converse with the coding agent so Tracker is read-only as far as I am concerned, it has no chat bar whatsoever, it only uses robust dynamic prompt that the coding agent uses so the coding agent won't veer off from the proven robust path, what do you think? so it only acts as a dashboard, giving me insights but the tracker has 2-way communication with coding agent behind the scenes so the goal is to provide me with accurate overall health, status of the respective codebase, or do you have better suggestions? 

## answer

I actually think this is a **better architecture**. I would make one important adjustment: Tracker should not be another AI agent competing with your coding agent. It should be an **engineering governance and observability service that works alongside the coding agent**.

You converse exclusively with Codex, Claude Code, OpenCode, or whichever coding agent you're using. Tracker operates behind the scenes and provides you with an independent view of engineering progress.

## **1. The interaction model**

**You**

One conversational interface

**Coding Agent**

Reasons, plans, implements, tests and reports

Structured two-way communication

**Tracker Service**

Prompt governance · Progress monitoring · Evidence reconciliation · Scope control

**Local repositories**

Miniapp · Miniapp Studio · Tracker

**Tracker Dashboard**

Read-only visibility into engineering health

The dashboard has absolutely no chat bar. It is an observation and reporting interface.

## **2. The most important component: Dynamic Prompt Governance**

I would make this Tracker's primary differentiator.

Instead of relying on a static `AGENTS.md` or a manually written prompt that gradually becomes outdated, Tracker assembles a task-specific instruction package for the coding agent.

The package combines five things:

| Component                   | Contents                                                  |
| --------------------------- | --------------------------------------------------------- |
| Permanent engineering rules | Architecture invariants, security rules, coding standards |
| Approved roadmap            | What we are authorized to build                           |
| Task context                | Exact work package and acceptance criteria                |
| Live repository context     | Branch, HEAD SHA, working-tree changes, existing failures |
| Verification requirements   | Required tests, evidence and completion conditions        |

For example, when the coding agent begins a framework task, Tracker supplies:

- The approved framework roadmap item.
- Relevant architectural decisions.
- Existing implementation and dependencies.
- Explicit scope boundaries.
- Required regression tests.
- What the agent must document before reporting completion.

The generated prompt is stored locally:

```
tracker/plans/
├── prompts/
│   ├── prompt001.md
│   ├── prompt002.md
│   └── ...
├── execution/
│   ├── prompt001_plan.md
│   └── prompt001_result.md
└── assessments/
```

Every generated prompt gets a version, timestamp, baseline reference and content hash.

**My recommendation:** use a permanent, versioned engineering policy combined with a dynamically generated task-specific prompt. Don't continuously rewrite the agent's fundamental instructions. That would make its behavior unpredictable.

## **3. How Tracker and the coding agent communicate**

The prompt is only one direction of communication. We need a structured protocol for the return path.

| Coding agent → Tracker      | Tracker → Coding agent                    |
| --------------------------- | ----------------------------------------- |
| Session started             | Current engineering policy                |
| Task selected               | Approved task scope                       |
| Implementation plan created | Relevant roadmap and architecture context |
| Files changed               | Scope and dependency warnings             |
| Tests executed              | Required missing verification             |
| Blocker encountered         | Relevant resolution guidance              |
| Implementation completed    | Reconciliation findings                   |

The agent must report through Tracker's CLI or MCP capabilities. Tracker also independently observes Git changes and available verification evidence.

This is important: **we never trust the coding agent's self-reported completion as the sole source of truth.**

For integration, I would preserve the existing interface strategy:

- Studio/Tracker CLI: canonical agent operational interface.
- MCP: complementary interface for compatible coding agents.
- HTTP API: shared remote contract.
- Gea UI: dashboard only.

All interfaces use the same Go services and authorization logic.&#x20;

## **4. The dashboard I would build**

Five primary views, no chat:

1. **Portfolio Health** — overall status of Miniapp Framework, Studio and Tracker.
2. **Repository Health** — branch, commits, working-tree changes, implementation activity and tests.
3. **Roadmap Progress** — approved work versus implemented and verified work.
4. **Scope Deviations** — unexplained changes, architecture drift and potential MVP expansion.
5. **Agent Activity** — active coding sessions, current tasks, progress, blockers and completion evidence.

Every health assessment should expose its freshness, evidence coverage and unresolved uncertainties. Never show green simply because an agent said everything succeeded.

## **5. Two safeguards I would add**

**First: Tracker must not control or interrupt the coding agent arbitrarily.**

It can provide context, detect deviations and send structured warnings. But it must not silently rewrite the task or change authorized scope while implementation is underway. Material changes require a new approved task context.

**Second: the user remains the authority.**

When Tracker finds an issue, it displays the finding. The coding agent can explain it, investigate it, and propose a correction. You make the decision through your normal conversation with that agent. The dashboard never becomes a second place where you have to manage work.

## **My final recommendation**

I would lock this product definition:

**Tracker is a read-only engineering observability dashboard with a bidirectional governance protocol for coding agents and a dynamic, versioned prompt-generation system.**

It has three responsibilities:

1. Keep coding agents aligned with approved engineering plans.
2. Independently verify actual development progress against those plans.
3. Give you an accurate, consolidated picture of the health of all three codebases.

This is stronger than a conventional project tracker. It makes the coding agent more disciplined without asking you to change how you work.

And I would prioritize the dynamic prompt engine and agent communication protocol before polishing the dashboard. Those are the actual product; the dashboard is their visual output.


## prompt

read attached for the ultimate roadmap of Miniapp Studio, do not preempt the design of Tracker to include built-in features so as to make the project generalized and not specific only to Miniapp nor Miniapp Studio only, it should be generic as long as it meets my 2 minimal requirements: 1) there is a general relatively comprehensive roadmap depending on the user and 2) that roadmap, plans and project-related planning files should be under plans folder


## answer

Understood. This is an important refinement to the Tracker architecture. **Tracker must be a generic software project-governance system, not a Miniapp Studio management application disguised as a reusable product.**

The attached roadmap becomes our first real-world project input, not the definition of Tracker itself.

## **1. What the attached roadmap means for Tracker**

Your Miniapp Studio roadmap has several distinct organizational structures:

- Engineering tracks: RT, T, S, E, H and O.
- Delivery phases: Phase 0–9.
- Engineering milestones: B0–B5.
- RPA roadmap: R0–R8.
- Two separate Studio experiences: Engineering Studio and Automation Operations Studio.&#x20;

  miniapp-studio-ultimate-roadmap(2).md

  miniapp-studio-ultimate-roadmap(2).md



Tracker must understand and represent all these structures without having any of them built into its code.

For example, another user might have a roadmap organized around quarterly objectives, product releases, epics and deliverables. Tracker should handle that just as naturally.

## **2. Generic Tracker architecture**

I would keep the domain model deliberately small and extensible.

| Generic concept      | Meaning                                         |
| -------------------- | ----------------------------------------------- |
| Project              | What is being developed                         |
| Repository           | Where implementation lives                      |
| Roadmap              | The project's approved direction                |
| Workstream           | An organizational grouping                      |
| Milestone            | A significant delivery checkpoint               |
| Deliverable          | Something expected to be produced               |
| Requirement          | A specific expected outcome                     |
| Dependency           | A relationship between roadmap items            |
| Acceptance criterion | How completion is verified                      |
| Evidence             | Proof of implementation or completion           |
| Plan                 | How an assigned piece of work will be performed |
| Decision             | An authorized change or engineering decision    |

These are generic concepts, not assumptions about how every project must organize its roadmap.

Tracker should support different roadmap structures through configuration and document interpretation rather than hardcoded taxonomies.

## **3. The two minimal requirements become product invariants**



Requirement 1

**A comprehensive, user-defined roadmap**



Every project must have a roadmap sufficiently detailed for Tracker to understand its intended outcomes, milestones, deliverables, dependencies and acceptance criteria.

The roadmap can be Markdown documents initially. AI-assisted interpretation can help establish the normalized representation without forcing users to abandon their existing planning conventions.



Requirement 2

**All project planning documents live under&#x20;**`plans/`



I would make this a strict convention:

```
project-root/
├── plans/
│   ├── roadmap/
│   │   ├── ultimate-roadmap.md
│   │   └── amendments/
│   ├── workstreams/
│   ├── prompts/
│   ├── execution/
│   ├── assessments/
│   ├── decisions/
│   └── README.md
├── cmd/
├── internal/
├── web/
├── go.mod
└── tracker.yaml
```

The original roadmap remains intact. Tracker's generated plans, prompts, execution records, assessments and planning decisions also remain under `plans/`.

No external Box dependency is necessary for the POC.

## **4. How Tracker handles the Miniapp Studio roadmap**

The initial project configuration simply identifies the two repositories:

```
projects:
  - id: miniapp-framework
    repository: ../miniapp

  - id: miniapp-studio
    repository: ../miniapp-studio
```

This is illustrative configuration; it does not impose these project names on Tracker's generic domain model.

Tracker imports the roadmap documents and understands their own organization:

**Miniapp Studio — Initial project configuration**

**Miniapp Framework**

Project 1

Roadmap → workstreams → milestones → deliverables → acceptance evidence

**Miniapp Studio**

Project 2

Roadmap A/B, RT/T/S/E/H/O tracks, B0–B5, R0–R8 and their dependencies

The assessment engine then relates implementation evidence to the appropriate roadmap items. It does not need to know what a Neon branch, Fly Machine, Class D workflow or B3 milestone means as a built-in Tracker feature. Those are project-specific concepts explained by that project's documents.

One important source-status distinction: the uploaded roadmap labels itself a proposal awaiting Project Owner ratification. Tracker must preserve that status rather than silently treating it as an approved baseline.&#x20;

miniapp-studio-ultimate-roadmap(2).md



## **5. What stays locked from our earlier agreement**

The generic design does not change the interaction model:

- You converse only with your coding agent.
- Tracker has no chat interface.
- Dynamic, versioned prompts keep the coding agent aligned with the project's roadmap.
- CLI is the canonical agent interface; MCP is complementary.
- Tracker communicates bidirectionally with coding agents.
- Tracker independently verifies implementation evidence.
- GEA powers the dashboard, using Miniapp Studio's visual design language.
- The dashboard is read-only.

The distinction is that all roadmap content, terminology, project structure and engineering conventions come from the individual project.

## **6. My revised architectural rule**

I would add this to Tracker's governing specification:

> **Tracker must not encode assumptions about any particular programming language, framework, application platform, cloud provider, software-development methodology, roadmap taxonomy, or project-management convention. Its core responsibility is to interpret a user-provided project roadmap, maintain its planning artifacts under the project's&#x20;**`plans/`**&#x20;directory, reconcile implementation evidence against the roadmap, and provide coding agents with contextually appropriate engineering instructions.**

This is the boundary I would protect most carefully.

**Tracker should be reusable across unrelated software projects without modifying its core code.** Miniapp Framework and Miniapp Studio are simply its first two monitored projects, and Tracker itself can subsequently become another monitored project.

That is the generalized product definition I recommend freezing.