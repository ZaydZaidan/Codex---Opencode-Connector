<p align="center">
  <img src="assets/banner.svg" alt="Codex × OpenCode Connector" width="100%">
</p>

<h1 align="center">Codex × OpenCode Connector</h1>

<p align="center">
  <strong>Use OpenCode models as real coding workers for Codex — through MCP, isolated Git worktrees, and verifiable handoffs.</strong>
</p>

<p align="center">
  <a href="https://github.com/ZaydZaidan/Codex---Opencode-Connector/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/ZaydZaidan/Codex---Opencode-Connector/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/ZaydZaidan/Codex---Opencode-Connector/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/ZaydZaidan/Codex---Opencode-Connector?display_name=tag&sort=semver"></a>
  <a href="https://github.com/ZaydZaidan/Codex---Opencode-Connector/blob/main/LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-22c55e.svg"></a>
  <a href="https://go.dev/"><img alt="Go 1.26+" src="https://img.shields.io/badge/go-1.26%2B-00ADD8.svg"></a>
  <a href="https://opencode.ai/"><img alt="OpenCode v2" src="https://img.shields.io/badge/OpenCode-v2.x-111827.svg"></a>
  <a href="https://github.com/ZaydZaidan/Codex---Opencode-Connector/pulls"><img alt="PRs welcome" src="https://img.shields.io/badge/PRs-welcome-8b5cf6.svg"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="docs/">Documentation</a> ·
  <a href="docs/mcp-tools.md">MCP tools</a> ·
  <a href="docs/troubleshooting.md">Troubleshooting</a> ·
  <a href="CONTRIBUTING.md">Contributing</a> ·
  <a href="README.id.md">Bahasa Indonesia</a>
</p>

---

## What is this?

**Codex × OpenCode Connector** is a local [MCP](https://modelcontextprotocol.io/) server that lets [Codex](https://github.com/openai/codex) delegate coding tasks to [OpenCode](https://opencode.ai/) — and get back something Codex can actually review.

Codex stays the orchestrator. OpenCode becomes a durable, independent worker with its own model, context, tools, and Git worktree. The connector gives Codex a small, explicit interface for creating the worker, submitting tasks, watching progress, verifying results, reading diffs, and cleaning up.

```text
You
 │
 ▼
Codex  ── MCP/STDIO ──►  codex-opencode-executor  ── HTTP ──►  opencode serve
(orchestrator)              (this project)                     (worker harness)
                                                                     │
                                                                     ▼
                                                         model + tools + worktree
```

> [!IMPORTANT]
> This is an independent community project. It is not affiliated with OpenAI, OpenCode, or any model provider.

## Why use it?

| Without a connector | With this connector |
| --- | --- |
| Codex alone is one model, one context, one rate limit | Codex can fan out work to independent OpenCode sessions |
| Copy-pasting worker output loses diffs and provenance | Worker changes live in a real Git worktree with commits and diffs |
| “It says it passed” | `handoff_verify` runs explicit argv checks and records pass/fail |
| Worker output floods the orchestrator context | Compact, bounded results: status, final text, files, commits, diff stat |
| Long tasks block the orchestrator | Durable jobs survive restarts and can be polled asynchronously |
| Merging happens blindly | Nothing is merged automatically; Codex reviews and integrates |
| Connector overhead competes with real work | One long-poll instead of 100 ms polling; measured ~0.02 s CPU per handoff |

**Designed for:**

- Codex CLI + OpenCode Go (or any OpenCode provider)
- Parallel implementation, test-writing, and small refactors
- Worktree-isolated changes with explicit verification
- Teams that want model routing (for example, cheaper models off-peak)

## Quick start

> Full walkthrough: [`docs/quickstart.md`](docs/quickstart.md)

### 1. Prerequisites

- [Codex CLI](https://github.com/openai/codex) with local STDIO MCP support
- [OpenCode](https://opencode.ai/) installed and authenticated with at least one provider
- Git
- Go **1.26.3+** (only needed to build from source)

Verify:

```bash
codex --version
opencode --version
git --version
go version
```

### 2. Clone and build

```bash
git clone https://github.com/ZaydZaidan/Codex---Opencode-Connector.git
cd Codex---Opencode-Connector
make build
```

The binary is written to `bin/codex-opencode-executor`.

### 3. Register it with Codex

```bash
codex mcp add codex-opencode-executor \
  --env OPENCODE_MODE=local \
  --env CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL=opencode-go/deepseek-v4.1-flash \
  --env CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT=build \
  --env CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE=inherit \
  --env CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE=auto \
  -- "$(pwd)/bin/codex-opencode-executor"
```

Then restart Codex and open `/mcp`. You should see `codex-opencode-executor` with **16 tools**.

> Prefer editing TOML? See [`examples/codex-config.toml`](examples/codex-config.toml) and [`docs/configuration.md`](docs/configuration.md).

### 4. Verify the connection

In Codex, call:

```text
handoff_health
```

Expected:

```json
{ "ok": true, "message": "opencode server is reachable" }
```

Or from a shell:

```bash
python3 scripts/verify-install.py ./bin/codex-opencode-executor
```

### 5. Run your first handoff

In a **scratch Git repository**:

```text
Use handoff_execute to add a function add(a, b) in math.js,
add a node:test test in math.test.js, run the test, and commit.
```

Expected flow:

```text
handoff_health      → ok
handoff_execute     → status: done, final_text, review
handoff_verify      → passed: true
handoff_diff        → bounded diff
handoff_cleanup     → removed: true (after integration)
```

## How it works

```mermaid
sequenceDiagram
    autonumber
    participant U as You
    participant C as Codex<br/>(orchestrator)
    participant E as codex-opencode-executor<br/>(MCP server)
    participant O as opencode serve<br/>(worker harness)
    participant G as Git worktree

    U->>C: Delegate a task
    C->>E: handoff_execute
    E->>E: Validate task + create workspace
    E->>G: Create isolated worktree
    E->>O: POST /api/session
    E->>O: POST /api/session/{id}/prompt
    O->>G: Read / edit / test / commit
    E->>O: Poll messages until finished
    E-->>C: status, final_text, files, commits
    C->>E: handoff_verify (explicit argv checks)
    E-->>C: passed / failed + output
    C->>C: Review diff
    C->>E: handoff_cleanup (after integration)
```

### Key ideas

- **Codex is the orchestrator.** It owns architecture, task decomposition, review, integration, and cross-module changes.
- **OpenCode is the worker.** It has its own context window, model, agent loop, and tools.
- **The connector is the boundary.** It translates MCP tool calls into OpenCode HTTP API calls and workspace operations.
- **Work is isolated.** When the target is a clean Git repository, the worker runs in an executor-owned worktree and branch.
- **Results are reviewable.** The orchestrator gets a compact report plus `handoff_diff`, `handoff_workspace`, and `handoff_verify`.
- **Nothing is auto-merged.** Integration is deliberately a Codex decision.

Read more: [`docs/architecture.md`](docs/architecture.md)

## The reverse direction: OpenCode → Codex

This connector is one-way at the protocol level — Codex orchestrates, OpenCode
works. But an OpenCode agent can also reach Codex **directly**, with no
connector component involved:

- **Same machine:** shell out to `codex exec` for one-shot reviews/builds
  (background + poll for long tasks). Needs Codex CLI logged in (ChatGPT OAuth
  or `OPENAI_API_KEY`) and a git repository.
- **Another machine:** SSH to the host that has Codex and run
  `codex exec` there (`bash -lc` for PATH, `-c "mcp_servers={}"` so unrelated
  MCP servers cannot kill the run, pin `--model` and reasoning effort).
  This is the proven way to get a decision from a Codex model that your local
  OpenCode catalog does not list.
- **Native catalog:** if your OpenCode catalog *does* list Codex-family
  models for your providers, use them directly — but verify first, and never
  relabel a different provider's similar model as the Codex one.

Limitations that matter: OpenCode catalogs and the Codex CLI login are
different systems with separate auth stores; Codex's bubblewrap sandbox can
fail to read files while still answering (verify file evidence, or use the
disposable-copy + sha256-manifest review method); and quota is real — even a
one-line `codex exec` ping cost ~21k tokens in the verified setup, under
5-hour + weekly ChatGPT-plan buckets.

Full guide, with exact commands and verified facts: [`docs/opencode-to-codex.md`](docs/opencode-to-codex.md)

## The 16 MCP tools

| Tool | What it does | Mutates? |
| --- | --- | --- |
| `handoff_health` | Check OpenCode connectivity | No |
| `handoff_agents` | List available OpenCode agents | No |
| `handoff_models` | List providers/models with canonical selectors | No |
| `handoff_sessions` | List OpenCode sessions | No |
| `handoff_create_session` | Create a worker session + workspace | Yes |
| `handoff_fire` | Submit a prompt and return immediately | Yes |
| `handoff_execute` | Create + submit + wait + review in one call | Yes |
| `handoff_check` | Poll status and bounded progress | No |
| `handoff_review` | Compact workspace review | No |
| `handoff_cancel` | Interrupt an active session | Yes |
| `handoff_workspace` | Inspect changed files, commits, checks | No |
| `handoff_diff` | Bounded Git diff vs session start | No |
| `handoff_verify` | Run argv-based verification checks | Yes |
| `handoff_cleanup` | Remove an executor-owned workspace | Yes |
| `handoff_permission_reply` | Answer a pending permission request | Yes |
| `handoff_question_reply` | Answer or reject a clarification question | Yes |

Full parameter reference: [`docs/mcp-tools.md`](docs/mcp-tools.md)

## Configuration at a glance

| Variable | Default | Purpose |
| --- | --- | --- |
| `OPENCODE_MODE` | `local` when no URL | `local` spawns `opencode serve`; `remote` uses an existing server |
| `OPENCODE_URL` | — | Remote OpenCode base URL (remote mode) |
| `OPENCODE_PASSWORD` | generated | Basic-auth password for the worker server |
| `CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL` | `xai/grok-4.5` | Default worker model in `provider/model` form |
| `CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT` | OpenCode default | Default agent, usually `build` |
| `CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE` | `inherit` | `inherit`, `ask`, `deny`, or `yolo` |
| `CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE` | `auto` | `auto`, `worktree`, or `none` |
| `CODEX_OPENCODE_EXECUTOR_TOOLSET` | `full` | `full` (16 tools) or `core` (8 tools) |

Full reference: [`docs/configuration.md`](docs/configuration.md)

## Model routing (optional)

DeepSeek Go has peak and off-peak pricing. A common pattern is to route the worker to:

- **Peak:** a free or cheaper model
- **Off-peak:** the main subscription model

The repo ships a ready-to-use selector:

[`examples/worker-model.sh`](examples/worker-model.sh)

```bash
./examples/worker-model.sh --explain
# UTC 2026-12-03T13:57Z (hari 4, 13:57) -> OFF-PEAK
# opencode-go/deepseek-v4.1-flash
```

Pair it with the orchestrator rules in [`examples/AGENTS.snippet.md`](examples/AGENTS.snippet.md). Full guide: [`docs/model-routing.md`](docs/model-routing.md).

## Documentation

| Start here | Go deeper |
| --- | --- |
| [Installation](docs/installation.md) | [Architecture](docs/architecture.md) |
| [Quick start](docs/quickstart.md) | [Job lifecycle & isolation](docs/architecture.md#job-lifecycle) |
| [Configuration](docs/configuration.md) | [MCP tool reference](docs/mcp-tools.md) |
| [Orchestrator workflows](docs/workflows.md) | [Security model](docs/security.md) |
| [Model routing](docs/model-routing.md) | [Performance](docs/performance.md) |
| [Troubleshooting](docs/troubleshooting.md) | [FAQ](docs/faq.md) |
| [OpenCode → Codex](docs/opencode-to-codex.md) | [Changelog](CHANGELOG.md) |
| [Development](docs/development.md) | [Contributing](CONTRIBUTING.md) |

## Safety and permissions

- The worker runs with the permissions you grant it. Use `inherit` (default) or `ask` if you want approval gates.
- `yolo` allows every tool call without prompting. Only use it inside an isolated worktree or disposable environment.
- The connector never merges, pushes, or rewrites your main branch.
- The local OpenCode server is bound to `127.0.0.1` and protected with a generated basic-auth password.
- API keys stay in OpenCode's credential store. The connector never writes them to logs or config.

Read: [`docs/security.md`](docs/security.md)

## Compatibility

| Component | Verified |
| --- | --- |
| Codex CLI | `0.166.0` |
| OpenCode | `2.4.4` (v2 API) |
| Legacy OpenCode v1 API | Fallback included; not exhaustively tested |
| Go | `1.26.11` (requires `1.26.3+`) |
| OS | Linux (primary); macOS expected; Windows untested |

The connector speaks both the OpenCode v2 API and the legacy v1 API where possible. See [`docs/compatibility.md`](docs/compatibility.md) for the endpoint matrix and known gaps.

## Contributing

PRs, bug reports, docs improvements, and compatibility reports are welcome.

- Read [`CONTRIBUTING.md`](CONTRIBUTING.md)
- Run `make check` before opening a PR
- Use the issue templates
- Ask questions in [GitHub Discussions](https://github.com/ZaydZaidan/Codex---Opencode-Connector/discussions)
- Please follow the [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md)
- See [`ROADMAP.md`](ROADMAP.md) for direction

Good first issues:

- Verify on macOS / Windows
- Add provider-specific setup notes
- Improve v1 fallback coverage
- Add more end-to-end tests with real OpenCode versions

## License and attribution

MIT — see [`LICENSE`](LICENSE).

This project builds on the excellent [`pradhankukiran/codex-opencode-executor`](https://github.com/pradhankukiran/codex-opencode-executor) and contains code derived from [`go-faster/gooners`](https://github.com/go-faster/gooners). See [`NOTICE`](NOTICE) for the original notices.

The OpenCode v2 compatibility layer, cross-version fallbacks, documentation, install tooling, and community packaging are maintained in this repository.

---

<p align="center">
  <sub>Built for people who want Codex to think and OpenCode to do the typing.</sub>
</p>
