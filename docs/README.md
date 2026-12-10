# Documentation

Start with the path that matches what you need.

> Bahasa Indonesia: [README.id.md](../README.id.md)

## I want to use it

| Guide | What you get |
| --- | --- |
| [Installation](installation.md) | Prerequisites, build, Codex registration, remote mode, upgrade |
| [Quick start](quickstart.md) | A five-minute handoff in a scratch repository |
| [Configuration](configuration.md) | Every flag, environment variable, and recipe |
| [Orchestrator workflows](workflows.md) | Task templates, async jobs, parallel workers, review, integration |
| [Model routing](model-routing.md) | Peak/off-peak model selection and `AGENTS.md` rules |
| [Troubleshooting](troubleshooting.md) | Health, auth, model, worktree, permission, and timeout fixes |
| [Access Codex from OpenCode](opencode-to-codex.md) | Reverse direction: local/SSH `codex exec`, catalog and auth caveats, sandbox and quota limits |

## I want to understand it

| Guide | What you get |
| --- | --- |
| [Architecture](architecture.md) | Components, request flow, job lifecycle, isolation, API compatibility |
| [MCP tool reference](mcp-tools.md) | All 16 tools with parameters, returns, and caveats |
| [Security model](security.md) | Trust boundaries, permission modes, secrets, prompt injection |
| [Compatibility](compatibility.md) | Verified versions, endpoint matrix, known gaps |
| [Performance](performance.md) | Measured CPU/RSS and why polling was replaced with wait |
| [FAQ](faq.md) | Short answers to common questions |

## I want to contribute

| Guide | What you get |
| --- | --- |
| [Development](development.md) | Repo layout, build, test, codegen, adding tools, release |
| [Contributing](../CONTRIBUTING.md) | Workflow, PR checklist, commit style |
| [Code of Conduct](../CODE_OF_CONDUCT.md) | Community expectations |
| [Security policy](../SECURITY.md) | How to report vulnerabilities |

## Examples

| File | Purpose |
| --- | --- |
| [`examples/codex-config.toml`](../examples/codex-config.toml) | Full Codex MCP configuration |
| [`examples/AGENTS.snippet.md`](../examples/AGENTS.snippet.md) | Orchestrator rules for Codex |
| [`examples/worker-model.sh`](../examples/worker-model.sh) | Peak/off-peak model selector |
| [`examples/prompts.md`](../examples/prompts.md) | Task prompt templates |

## Scripts

| Script | Purpose |
| --- | --- |
| [`scripts/install.sh`](../scripts/install.sh) | Build and install the binary |
| [`scripts/verify-install.py`](../scripts/verify-install.py) | MCP health check from a shell |
| [`scripts/bench-mcp.py`](../scripts/bench-mcp.py) | One-handoff CPU/RSS benchmark (Linux; consumes a model call) |

## Conventions used in these docs

- Commands assume a POSIX shell (bash/zsh).
- `provider/model` means the exact OpenCode selector.
- “Worker” means the OpenCode session created by the connector.
- “Orchestrator” means Codex.
- “Worktree” means an executor-owned Git worktree and branch.
