# Configuration

The connector is configured with CLI flags or environment variables. Flags win over environment variables; environment variables win over built-in defaults.

## Connection modes

### Local mode (default)

```bash
OPENCODE_MODE=local
```

The connector starts `opencode serve` as a child process on a random loopback port, waits for it to accept connections, and shuts it down when the MCP server exits.

- No separate server to manage.
- Uses the same `$HOME`, OpenCode config, and provider credentials.
- Generates a random basic-auth password and shares it with the child server.

### Remote mode

```bash
OPENCODE_MODE=remote
OPENCODE_URL=http://127.0.0.1:4096
OPENCODE_PASSWORD=example-opencode-password-do-not-use
```

Use remote mode when the OpenCode server should outlive the MCP process, run on another machine, or be shared.

Start the server with:

```bash
OPENCODE_SERVER_PASSWORD='example-opencode-password-do-not-use' \
  opencode serve --hostname 127.0.0.1 --port 4096
```

> Never expose an unauthenticated OpenCode server to an untrusted network.

## Core settings

| Setting | Flag | Environment | Default |
| --- | --- | --- | --- |
| Connection mode | `-mode` | `OPENCODE_MODE` | `local` when no URL |
| OpenCode URL | `-opencode-url` | `OPENCODE_URL` | random local port |
| Basic-auth username | `-opencode-username` | `OPENCODE_USERNAME` | `opencode` |
| Basic-auth password | `-opencode-password` | `OPENCODE_PASSWORD` | generated |
| Default directory | `-default-directory` | `OPENCODE_DIRECTORY` | OpenCode's cwd |
| Request timeout | `-request-timeout` | — | `30s` |
| Sync prompt timeout | `-sync-timeout` | — | `5m` |

## Worker defaults

| Setting | Flag | Environment | Default |
| --- | --- | --- | --- |
| Default model | `-default-model` | `CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL` | `xai/grok-4.5` |
| Default agent | `-default-agent` | `CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT` | OpenCode default |
| Permission mode | `-permission-mode` | `CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE` | `inherit` |
| YOLO shortcut | `-yolo` | — | `false` |
| Isolation mode | `-isolation-mode` | `CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE` | `auto` |
| Toolset | `-toolset` | `CODEX_OPENCODE_EXECUTOR_TOOLSET` | `full` |

### Model format

Always use `provider/model`:

```text
opencode-go/deepseek-v4.1-flash
opencode/deepseek-v4.1-flash-free
xai/grok-4.5
```

The first `/` separates provider from model. Nested slashes in the model ID are preserved, so gateway selectors such as `vercel/xai/grok-4.5` work.

Find exact IDs:

```text
handoff_models { "include_models": true, "filter": "deepseek" }
```

### Agent

Common values:

- `build` — implementation and edits
- `plan` — planning/review, depending on your OpenCode version
- custom agents from your OpenCode config

If unsure, omit the agent and let OpenCode choose its default.

### Permission modes

| Mode | Behavior | Recommended for |
| --- | --- | --- |
| `inherit` | Use OpenCode's configured permissions | Default; keeps your existing approval policy |
| `ask` | Every tool call requires approval | Sensitive repositories |
| `deny` | Deny all permissioned tools | Read-only analysis |
| `yolo` | Allow every tool call | Disposable worktrees and CI |

`yolo` is convenient but powerful. The worker can edit files and run commands without asking. Use it only when the workspace is isolated and disposable.

### Isolation modes

| Mode | Behavior |
| --- | --- |
| `auto` | Worktree for a clean Git repository; otherwise direct |
| `worktree` | Require a worktree; fail if the repository is dirty or not Git |
| `none` | Run directly in the target directory |

Worktrees are created under the worktree directory (see [State directories](#state-directories)) and are removed by `handoff_cleanup`.

### Toolsets

| Toolset | Tools | Use case |
| --- | --- | --- |
| `full` | 16 | Default; complete orchestration surface |
| `core` | 8 | Token-efficient: health, models, execute, check, review, cancel, diff, cleanup |

`core` omits session creation, fire, workspace inspect, verification, and permission replies. Use it only if you always use `handoff_execute`.

## State directories

| Setting | Flag | Environment | Default (Linux) |
| --- | --- | --- | --- |
| Job state | `-state-dir` | `CODEX_OPENCODE_EXECUTOR_STATE_DIR` | `~/.cache/codex-opencode-executor/jobs` |
| Workspace state | `-workspace-state-dir` | `CODEX_OPENCODE_EXECUTOR_WORKSPACE_STATE_DIR` | `~/.cache/codex-opencode-executor/workspaces` |
| Worktree parent | `-worktree-dir` | `CODEX_OPENCODE_EXECUTOR_WORKTREE_DIR` | `~/.cache/codex-opencode-executor/worktrees` |

On macOS the base is usually `~/Library/Caches/codex-opencode-executor`. On Windows it follows `os.UserCacheDir()`.

The connector stores job metadata and workspace bindings, not provider API keys.

## Advanced settings

### Pass environment to the child server

```bash
codex-opencode-executor \
  -opencode-env OPENCODE_PERMISSION='{"*":"allow"}' \
  -opencode-env SOME_PROVIDER_FLAG=1
```

### Pass arguments to `opencode serve`

```bash
codex-opencode-executor \
  -opencode-arg --log-level \
  -opencode-arg debug
```

### Log API traffic

```bash
codex-opencode-executor -log-api -log-level debug
```

Request and response bodies are logged at debug level. Do not enable this in shared logs if prompts contain sensitive data.

## Recipes

### OpenCode Go worker

```toml
[mcp_servers.codex-opencode-executor.env]
OPENCODE_MODE = "local"
CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL = "opencode-go/deepseek-v4.1-flash"
CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT = "build"
CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE = "inherit"
CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE = "auto"
```

### Free-model worker

```toml
[mcp_servers.codex-opencode-executor.env]
OPENCODE_MODE = "local"
CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL = "opencode/deepseek-v4.1-flash-free"
CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT = "build"
```

### Remote shared server

```toml
[mcp_servers.codex-opencode-executor]
command = "/absolute/path/to/codex-opencode-executor"
tool_timeout_sec = 900

[mcp_servers.codex-opencode-executor.env]
OPENCODE_MODE = "remote"
OPENCODE_URL = "http://127.0.0.1:4096"
OPENCODE_PASSWORD = "example-opencode-password-do-not-use"
CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL = "opencode-go/deepseek-v4.1-flash"
```

### Minimal/core toolset

```toml
[mcp_servers.codex-opencode-executor.env]
CODEX_OPENCODE_EXECUTOR_TOOLSET = "core"
```

### Disposable YOLO worker

```toml
[mcp_servers.codex-opencode-executor.env]
CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE = "yolo"
CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE = "worktree"
```

## Configuration precedence

```text
CLI flag  >  environment variable  >  built-in default
```

Per-call tool arguments override worker defaults for that call. For example, `handoff_execute.model` overrides `CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL`.

## Next steps

- [MCP tool reference](mcp-tools.md)
- [Architecture](architecture.md)
- [Model routing](model-routing.md)
- [Troubleshooting](troubleshooting.md)
