# Architecture

This page explains what runs where, how a handoff moves through the system, and why the connector is structured this way.

## Components

```mermaid
flowchart LR
    U[You] --> C[Codex<br/>orchestrator]
    C <-->|MCP / STDIO| E[codex-opencode-executor]
    E <-->|HTTP + basic auth| O[opencode serve]
    O --> W[Worker session<br/>model + agent + tools]
    E <-->|git worktree| G[Git repository]
    W --> G
```

| Component | Responsibility |
| --- | --- |
| **Codex** | Decomposes work, chooses models, reviews results, integrates changes |
| **Connector** | MCP tool surface, job lifecycle, workspace isolation, verification, OpenCode API translation |
| **OpenCode server** | Agent loop, model calls, tool execution, session state |
| **Worker session** | One OpenCode session bound to one model, agent, and workspace |
| **Git worktree** | Isolated checkout and branch for worker changes |

The connector is **not** part of Codex's native subagent pool. It is a local STDIO MCP server that Codex calls like any other tool.

## Request flow

### Synchronous `handoff_execute`

```mermaid
sequenceDiagram
    autonumber
    participant C as Codex
    participant E as Connector
    participant G as Git
    participant O as OpenCode

    C->>E: handoff_execute(prompt, directory, model, ...)
    E->>E: validate input
    E->>G: create worktree + branch
    E->>O: POST /api/session
    E->>O: POST /api/session/{id}/prompt
    O->>G: edit files / run tests / commit
    loop until terminal
        E->>O: GET /api/session/{id}/message
    end
    E-->>C: status, final_text, review
```

### Asynchronous flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Codex
    participant E as Connector
    participant O as OpenCode

    C->>E: handoff_create_session
    E-->>C: session_id
    C->>E: handoff_fire(prompt)
    E->>O: queue prompt
    E-->>C: status=running
    C->>E: handoff_check(wait_seconds=120)
    E->>O: poll messages
    E-->>C: status=running|done|error
    C->>E: handoff_verify
    E-->>C: passed / failed
```

`handoff_fire` decouples submission from completion. The job continues in the connector process even after the MCP call returns.

## Job lifecycle

```mermaid
stateDiagram-v2
    [*] --> running: submit
    running --> done: terminal assistant / idle
    running --> error: prompt or wait failure
    running --> canceled: handoff_cancel
    running --> timed_out: deadline exceeded
    running --> unknown: connector restarts
    unknown --> done: recovery finds terminal turn
    unknown --> error: recovery cannot confirm
    done --> [*]
    error --> [*]
    canceled --> [*]
    timed_out --> [*]
```

### Status meanings

| Status | Meaning |
| --- | --- |
| `running` | Prompt submitted; worker is still executing |
| `done` | Worker's latest turn is terminal (`finish=stop` or an `idle` message) |
| `error` | Prompt submission or polling failed |
| `canceled` | Canceled through `handoff_cancel` |
| `timed_out` | Job deadline exceeded; connector attempted to interrupt the session |
| `unknown` | Connector restarted while the job was running; recovery is in progress |

### Completion detection

OpenCode v2 returns from `POST /prompt` as soon as the message is queued, not when the agent finishes. The connector therefore:

1. Submits the prompt.
2. Polls the session messages.
3. Treats a terminal assistant `finish` **or** an `idle` message after the latest user message as completion.
4. Requires a non-empty message list before declaring an async prompt done.

This avoids the classic race where a worker looks "done" before it has even started.

### Durability

Jobs are persisted as JSON in the job state directory. If the connector restarts:

- terminal jobs stay terminal;
- running jobs become `unknown`;
- recovery tries to reconcile them with the OpenCode session;
- a job that cannot be reconciled is marked `error` with an explicit message.

A session can have **one active job at a time**. Different sessions can run in parallel.

## Workspace isolation

### Worktree mode

When the target is a clean Git repository:

1. The connector resolves the repository root.
2. It creates a worktree under the worktree directory.
3. It creates a branch named `codex-opencode-executor/<id>`.
4. The worker session's directory is the worktree, not your main checkout.
5. Commits and edits stay on that branch until you integrate them.

Your main branch is not touched.

### Direct mode

If the target is not a Git repository, or `isolation_mode: "none"` is used, the worker runs directly in the target directory. The worker may create commits there if the prompt asks it to.

### Greenfield mode

`handoff_create_session` and `handoff_execute` accept `create_directory: true`. This is for a missing path whose parent exists. The connector creates the directory, binds it as a workspace, and allows the worker to initialize Git.

Existing directories are refused in greenfield mode, even if empty.

### Why no auto-merge?

The connector deliberately does not merge. A worker can be fast and still be wrong. Codex must:

- read the diff,
- run verification,
- decide whether the change fits the architecture,
- integrate and resolve conflicts.

`handoff_cleanup` is the explicit "I am done with this workspace" action. Without `force`, it refuses to delete a workspace with uncommitted changes.

## OpenCode API compatibility

The connector supports two API generations.

| Capability | OpenCode v2 | Legacy v1 fallback |
| --- | --- | --- |
| Health | `/api/info` | `/global/health`, `/api/health` |
| Create session | `POST /api/session` | `POST /session` |
| Prompt | `POST /api/session/{id}/prompt` | `POST /session/{id}/message` |
| Messages | `GET /api/session/{id}/message` (paginated) | `GET /session/{id}/message` |
| Wait | `POST /api/experimental/session/{id}/wait` | `POST /api/session/{id}/wait` |
| Interrupt | `POST /api/session/{id}/interrupt` | `POST /session/{id}/abort` |
| Permission reply | `{ "decision": ... }` | `{ "reply": ... }` |

The v2 path is tried according to the operation; v1 is used as a fallback when v2 is unavailable. Some operations try legacy first to preserve compatibility with older servers.

### Why the server password exists

OpenCode v2 generates a random basic-auth password when `OPENCODE_SERVER_PASSWORD` is not set, and requires it for `/api/*`. The connector generates one password, passes it to the child server, and uses the same value for its HTTP client. Without this, every API call would return `401`.

## Process model

```text
Codex
  └── codex-opencode-executor (MCP, one process)
        ├── job manager (goroutines)
        ├── workspace manager (Git operations)
        └── opencode serve (child process, local mode)
```

- Each MCP server process owns its own job state in memory, backed by disk.
- The OpenCode server is shared by all sessions created by that connector process.
- Worker sessions are independent contexts; they do not share conversation history.
- Worktrees are independent checkouts; they share the same Git object database.

## Failure modes

| Failure | Behavior |
| --- | --- |
| OpenCode server dies | Health fails; active jobs error on the next poll |
| Worker exceeds deadline | Connector interrupts the session and marks `timed_out` |
| Connector restarts | Running jobs become `unknown`, then recover or error |
| Worktree creation fails | `handoff_create_session` returns an error; no session is created |
| Verification command fails | `handoff_verify` returns `passed: false` with output |
| Permission request pending | `handoff_check` lists it; reply with `handoff_permission_reply` |

## Design principles

1. **Codex decides, OpenCode types.** Keep architecture and integration in the orchestrator.
2. **Every delegated task has a boundary.** Directory, allowed area, acceptance criteria, verification command.
3. **Results must be inspectable.** Status, final text, files, commits, diff, verification.
4. **Isolation by default.** Worktree for clean Git, direct only when necessary.
5. **No hidden merges.** Integration is an explicit decision.
6. **Bounded context.** Return compact reports, not the worker's entire transcript.

## Next steps

- [MCP tool reference](mcp-tools.md)
- [Orchestrator workflows](workflows.md)
- [Security model](security.md)
- [Compatibility](compatibility.md)
