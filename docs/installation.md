# Installation

This guide takes you from zero to a working Codex → OpenCode handoff.

> **Already installed?** Jump to [Verify](#verify) or [Connect Codex](#3-connect-codex).

## At a glance

| Requirement | Minimum | Notes |
| --- | --- | --- |
| Codex CLI | any version with local STDIO MCP support | Verified with `0.166.0` |
| OpenCode | v1.18+ or v2.x | Verified with `2.4.4` |
| Git | 2.30+ | Worktree isolation uses `git worktree` |
| Go | 1.26.3+ | Build from source only |
| OS | Linux / macOS | Windows is untested |

You need an OpenCode provider already configured. The connector does **not** manage provider credentials; OpenCode owns them.

```bash
codex --version
opencode --version
git --version
go version
```

If Go is missing, install it from [go.dev/dl](https://go.dev/dl/) or use your package manager. The `go.mod` declares the exact minimum.

## 1. Build the connector

```bash
git clone https://github.com/ZaydZaidan/Codex---Opencode-Connector.git
cd Codex---Opencode-Connector
make build
```

Expected output:

```text
bin/codex-opencode-executor
```

The build produces a single executable. You can move it anywhere, but use an **absolute path** when registering it with Codex. For a static binary, use `make build-static`.

### Install to your PATH (optional)

```bash
make install
# installs to ~/.local/bin by default
```

Override the destination:

```bash
make install PREFIX="$HOME/bin"
```

## 2. Confirm OpenCode works

The connector launches OpenCode in the background. Before wiring it to Codex, make sure OpenCode itself can run a model:

```bash
cd /tmp
opencode run -m opencode-go/deepseek-v4.1-flash "Reply with exactly: OK"
```

Use whatever `provider/model` you actually have. If this fails, fix OpenCode first — the connector cannot repair provider authentication.

List available models:

```bash
opencode models | grep -i deepseek
```

> **OpenCode Go users:** if you get a region/data-residency error, see [Troubleshooting → Region blocked](troubleshooting.md#region-blocked).

## 3. Connect Codex

### Option A — `codex mcp add` (recommended)

```bash
codex mcp add codex-opencode-executor \
  --env OPENCODE_MODE=local \
  --env CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL=opencode-go/deepseek-v4.1-flash \
  --env CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT=build \
  --env CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE=inherit \
  --env CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE=auto \
  -- "$(pwd)/bin/codex-opencode-executor"
```

Replace the model with one that exists in your OpenCode installation. The value must use `provider/model` form.

### Option B — edit `~/.codex/config.toml`

```toml
[mcp_servers.codex-opencode-executor]
command = "/absolute/path/to/bin/codex-opencode-executor"
startup_timeout_sec = 20
tool_timeout_sec = 900

[mcp_servers.codex-opencode-executor.env]
OPENCODE_MODE = "local"
CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL = "opencode-go/deepseek-v4.1-flash"
CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT = "build"
CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE = "inherit"
CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE = "auto"
```

Why the timeouts?

- `startup_timeout_sec = 20` gives the child OpenCode server time to boot.
- `tool_timeout_sec = 900` prevents Codex from killing a long `handoff_execute`.

### Option C — remote OpenCode server

Use this when you want the OpenCode server lifecycle managed separately (for example, a shared server on your LAN).

Start the server:

```bash
OPENCODE_SERVER_PASSWORD='example-opencode-password-do-not-use' \
  opencode serve --hostname 127.0.0.1 --port 4096
```

Register the connector:

```bash
codex mcp add codex-opencode-executor \
  --env OPENCODE_MODE=remote \
  --env OPENCODE_URL=http://127.0.0.1:4096 \
  --env OPENCODE_PASSWORD=example-opencode-password-do-not-use \
  --env CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL=opencode-go/deepseek-v4.1-flash \
  -- "$(pwd)/bin/codex-opencode-executor"
```

> Do not expose an unauthenticated OpenCode server to an untrusted network.

## 4. Restart Codex

Codex only reads MCP configuration at startup. Fully quit and reopen the app (or restart the CLI process), then open `/mcp`.

You should see:

```text
codex-opencode-executor   Enabled
Auth unsupported
```

`Auth unsupported` is expected for a local STDIO server. Authentication is handled by OpenCode, not by Codex.

## Verify

### From Codex

Call `handoff_health`:

```json
{
  "ok": true,
  "base_url": "http://127.0.0.1:49152",
  "message": "opencode server is reachable"
}
```

### From a shell

```bash
python3 scripts/verify-install.py ./bin/codex-opencode-executor
```

Expected:

```text
initialize: ok
tools: 16
handoff_health: ok
```

The script performs a real MCP `initialize`, `tools/list`, and `handoff_health` call over STDIO.

### Check the registration

```bash
codex mcp get codex-opencode-executor --json
codex mcp list
```

## Upgrade

```bash
cd Codex---Opencode-Connector
git pull
make build
```

Restart Codex afterwards. The binary path stays the same, so the MCP entry does not change.

## Uninstall

```bash
codex mcp remove codex-opencode-executor
```

Then delete the binary and, if you want, the state directories:

```bash
rm -f ~/.local/bin/codex-opencode-executor
rm -rf "${XDG_CACHE_HOME:-$HOME/.cache}/codex-opencode-executor"   # Linux
rm -rf "$HOME/Library/Caches/codex-opencode-executor"              # macOS
```

The connector never stores provider API keys; OpenCode credentials are untouched.

## Next steps

- [Quick start: your first handoff](quickstart.md)
- [Configuration reference](configuration.md)
- [Architecture](architecture.md)
- [Troubleshooting](troubleshooting.md)
