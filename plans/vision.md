I envision Tracker becoming the **durable operational memory and governance layer shared by multiple AI agents working on the same project**.

The key distinction: Tracker should remember what matters to the project, not everything an agent says or does.

An agent can be replaced, restarted, upgraded, or switched from Codex to Claude Code to OpenCode. The project's approved intent, decisions, constraints, outstanding work, dependencies, and evidence should remain intact.

## **1. What should agents use Tracker to remember?**

I would organize this around six categories.

| Category    | What Tracker preserves                                         | Example                                                     |
| ----------- | -------------------------------------------------------------- | ----------------------------------------------------------- |
| Intent      | Approved objectives, scope and acceptance criteria             | Implement payroll reconciliation                            |
| Decisions   | Approved architectural and business decisions                  | Use DBOS for durable workflows                              |
| Constraints | Policies, restrictions and non-negotiable requirements         | Do not modify monitored repositories                        |
| Work        | Tasks, dependencies, blockers and readiness                    | Reconciliation requires employee data validation            |
| Knowledge   | Findings, assumptions, risks and unresolved questions          | Existing API has an undocumented rate limit                 |
| Evidence    | Observations, test results, source references and verification | Independent validation passed against a particular revision |

The particularly important category is **knowledge that would otherwise disappear when an agent session ends**.

Imagine an agent investigating a difficult production bug. It discovers that:

- The immediate error is caused by an incorrect configuration.
- The underlying problem is a race condition.
- A previous attempted fix failed under concurrency.
- A particular API behavior is undocumented.
- Another task depends on resolving this issue first.

The agent should submit these findings to Tracker with evidence and provenance.

The next agent should be able to retrieve those findings without repeating the investigation.

However, an agent's finding remains a reported claim until independently established or explicitly accepted through the appropriate governance process.

## **2. How I envision agents interacting with Tracker**

## **The agent–Tracker operating loop**

1. **Discover project state**

   Agent connects to Tracker and identifies the project, approved baseline, current governance revision and relevant policies.
2. **Retrieve eligible work**

   Agent asks for the canonical task queue. Tracker identifies ready tasks, ongoing work and blockers.
3. **Obtain authoritative context**

   Agent retrieves the task's requirements, acceptance criteria, dependency closure, previous findings and relevant decisions. Tracker issues a versioned context snapshot.
4. **Execute and report**

   Agent submits its plan, meaningful progress, discoveries, blockers, proposed changes and completion claim.
5. **Independent observation and assessment**

   Tracker examines repository state and executes authorized validation. It compares evidence against approved requirements and identifies gaps.
6. **Continue or hand off**

   Agent retrieves the assessment, addresses gaps, or moves to another eligible task. Other agents can retrieve the accumulated project knowledge.
7. **Human acceptance**

   Owner makes the consequential governance decisions and explicitly accepts completed work.

This should remain a pull-based protocol. Agents ask Tracker for state when they need it. Tracker does not need to run a conversational agent, constantly message agents, or maintain their chat histories.

## **3. Multiple agents sharing one authoritative project memory**

This is where Tracker becomes particularly interesting.

Imagine four agents working simultaneously:

**Tracker**

Authoritative project state and evidence

**Agent A**

Architecture investigation

blocks

**Agent B**

Backend implementation

depends on A

**Agent C**

Test and verification

validates B

**Agent D**

Documentation

uses findings from A–C

**Human owner**

Governance decisions and final acceptance

The agents do not need to know about each other's internal conversations.

They need a common source of authoritative context.

For example, Agent A discovers a serious architectural constraint. It submits a finding. Tracker preserves it and makes it available to Agent B when B requests its context.

Agent B does not have to rediscover that constraint or trust a message copied from Agent A.

This is effectively **shared, versioned, evidence-backed memory across independent agents**.

It also makes agent replacement much easier.

## **4. Should Tracker enable MCP and HTTP API?**

**Yes. I recommend supporting both MCP and HTTP, alongside the CLI. But each should serve a different purpose.**

They should be adapters over the same canonical Go service, not separate implementations.

| Transport | Primary purpose                                  | My recommendation                          |
| --------- | ------------------------------------------------ | ------------------------------------------ |
| CLI       | Universal agent interface and scripting          | Essential; canonical operational interface |
| MCP       | Native integration with AI agent environments    | Enable and actively support                |
| HTTP API  | Remote agents, external systems and integrations | Enable, with strict security boundaries    |

### **CLI — the foundation**

CLI remains important because virtually any coding agent that can execute local commands can interact with Tracker.

Advantages:

- Easy integration with Codex, Claude Code and OpenCode.
- Straightforward scripting.
- Easy reproducibility.
- No requirement that the agent host support MCP.
- Natural fit for local-first operation.

I would retain CLI as the reference contract.

### **MCP — the preferred experience for tool-capable agents**

Strong recommendation

MCP makes Tracker's operations discoverable as structured tools.

Instead of agents remembering command syntax, they can invoke tools such as:

| MCP tool                    | Purpose                              |
| --------------------------- | ------------------------------------ |
| `tracker.list_projects`     | Discover projects                    |
| `tracker.get_status`        | Retrieve project governance state    |
| `tracker.get_queue`         | Retrieve eligible work               |
| `tracker.get_context`       | Obtain authoritative task context    |
| `tracker.get_prompt`        | Retrieve persisted task instructions |
| `tracker.submit_progress`   | Report progress                      |
| `tracker.submit_findings`   | Preserve discoveries                 |
| `tracker.submit_blockers`   | Report obstacles                     |
| `tracker.propose_change`    | Propose amendments                   |
| `tracker.submit_completion` | Submit completion claims             |
| `tracker.get_assessment`    | Retrieve independent assessment      |

These are illustrative tool names, not a requirement to add another ten endpoints.

MCP's advantage is that agents can discover the available capabilities and work with typed arguments and responses.

I would use MCP for native AI-agent integration, especially with long-running local agent sessions.

**Important:** MCP must use agent-level authorization. Never expose owner authorization through the MCP process or its environment.

### **HTTP API — the integration boundary**

HTTP becomes important when you move beyond local coding agents.

Examples:

- A managed AI agent running remotely.
- An external security scanner submitting findings.
- A CI system reporting execution results.
- A business automation platform submitting reconciliation evidence.
- A research system registering experimental results.
- Another application displaying Tracker's authoritative project state.

HTTP also provides a stable integration contract without requiring every external application to run a local CLI binary.

I would keep the API:

- Bound to localhost by default for local operation.
- Protected with agent-specific credentials and project-level authorization.
- TLS-protected whenever accessed remotely.
- Explicitly versioned.
- Rate-limited and input-validated.
- Read/write only for authorized agent operations.
- Completely separate from owner authorization.

Do not expose the local HTTP server publicly just because an API exists.

## **5. One critical design decision: don't let MCP and HTTP become separate brains**

**Canonical Go service**

Authentication · Authorization · Governance · Reconciliation · Evidence

**CLI**

**MCP**

**HTTP**

Three interfaces, one implementation and one authoritative ledger.

This is non-negotiable.

The same operation must have the same authorization rules, validation behavior, idempotency, event semantics and result regardless of transport.

The Prompt4 review already exposed why this matters: structured amendments were available through CLI but not fully supported by MCP and HTTP. Transport parity must cover meaningful operations, not merely a subset of successful test cases.

## **6. What I would not build yet**

There is a temptation to evolve Tracker into a general-purpose AI memory system.

I would resist that.

Do not build:

- A vector database just to store agent conversations.
- A RAG platform.
- A chat transcript archive.
- An autonomous multi-agent coordinator.
- A real-time agent messaging bus.
- A notification engine.
- A universal knowledge graph.
- An agent scheduling system.

Tracker's durable memory should be structured around project governance and useful evidence.

An agent should submit a concise, traceable finding such as:

> The previous implementation failed because the transaction boundary did not include the enqueue operation. Reproduction: test X. Evidence: commit Y and execution Z. Recommended change: make enqueue and state transition atomic.

It should not submit thousands of lines of conversation or hidden reasoning.

**Record durable conclusions, not the entire thinking process.**

## **7. My recommended evolution**

I would develop this in three stages.

| Stage | Capability                                                 | Outcome                                                                    |
| ----- | ---------------------------------------------------------- | -------------------------------------------------------------------------- |
| 1     | CLI + robust MCP                                           | Coding agents share project context and governance                         |
| 2     | Secure HTTP API + external evidence adapters               | CI, scanners, automation systems and remote agents integrate               |
| 3     | Domain-specific semantic contracts and evidence validators | Tracker supports security, business operations, research and other domains |

The first stage is enough to establish meaningful agent-native operation. You don't need a large integration ecosystem to prove the concept.

## **The bigger vision**

I see Tracker as a potential **shared memory and accountability layer for AI-native organizations**.

Individual agents will come and go. Some will write code, others will investigate vulnerabilities, conduct research, reconcile financial records or operate business processes.

Tracker remembers the important things that must survive those transitions:

- What the organization decided.
- What agents are permitted to do.
- What remains unresolved.
- What depends on what.
- What evidence exists.
- What has actually been verified.
- What the human owner has accepted.

That is much more durable than giving every agent its own isolated memory.

**My final recommendation:** keep CLI, enable MCP as the primary native agent integration, and maintain HTTP as the secure integration interface for remote agents and external systems. All three must remain thin adapters over Tracker's single governance core.&#x20;