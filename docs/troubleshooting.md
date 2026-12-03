# Troubleshooting

Start with the three checks that solve most problems:

```bash
codex mcp get codex-opencode-executor --json
opencode run -m <provider/model> "Reply with exactly: OK"
python3 scripts/verify-install.py ./bin/codex-opencode-executor
```

If all three pass, the connector is healthy and the problem is usually task scope, permissions, or model availability.

## Quick diagnosis

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Server missing from `/mcp` | Codex not restarted, wrong binary path | Restart Codex; use an absolute path |
| `Auth unsupported` | Normal for local STDIO | No action |
| `handoff_health` fails | OpenCode server not running or wrong password | Check logs; verify `opencode run` |
| `model not found` | Wrong selector or provider not authenticated | `handoff_models`; `opencode auth list` |
| `401 Unauthorized` | Client/server password mismatch | Set `OPENCODE_PASSWORD` and `OPENCODE_SERVER_PASSWORD` consistently |
| Worker waits forever | Pending permission or question | `handoff_check`, then reply |
| `status: running` after execute | Wait budget expired | `handoff_check` with the session ID |
| `timed_out` | Job deadline exceeded | Split task or raise `timeout_seconds` |
| Verify fails | Wrong argv, wrong cwd, missing dependency | Reproduce the command in the worktree |
| No worktree | Target is not a clean Git repo | `git init` + commit, or use direct mode |
| `worktree already exists` | Stale worktree state | `handoff_cleanup`, then retry |

## Health fails

### Symptoms

```text
opencode health endpoint was not usable
GET /global/health returned invalid JSON
GET /api/health: 401 Unauthorized
```

### Causes and fixes

1. **OpenCode is not installed or not on `PATH`.** The local mode runs `opencode serve`. Check:

   ```bash
   command -v opencode
   opencode --version
   ```

2. **The child server failed to start.** Run it manually:

   ```bash
   OPENCODE_SERVER_PASSWORD=test opencode serve --port 4096
   ```

   If this fails, fix OpenCode first.

3. **The server is reachable but requires auth.** Local mode generates a password automatically. If you set `OPENCODE_PASSWORD` yourself, make sure the server uses the same value via `OPENCODE_SERVER_PASSWORD`.

4. **Old connector version.** Older builds called `/global/health` and expected JSON. OpenCode v2 serves an HTML app there. This repository uses `/api/info` as the v2 health endpoint. Rebuild:

   ```bash
   git pull
   make build
   ```

5. **Remote mode without a server.** If `OPENCODE_MODE=remote`, start the server yourself and check `OPENCODE_URL`.

## Region blocked (OpenCode Go)

### Symptom

```text
Request rejected because the model is hosted outside your organization's region.
```

This is **not** a country block. It is a data-residency setting in your OpenCode organization.

### Fix

1. Open the URL from the error, or go to OpenCode Console → your organization → **Settings → Privacy → Regions**.
2. Set the region to **Global**.
3. Wait a moment for propagation.
4. Retry:

   ```bash
   opencode run -m opencode-go/deepseek-v4.1-flash "Reply with exactly: OK"
   ```

If your organization has a strict EU/US data-residency commitment, do not change it. Use a model hosted in an allowed region instead.

## Free usage limit

### Symptom

```text
Free usage limit reached. Connect a provider or subscribe to OpenCode Go.
```

### Fix

- Wait for the limit window to reset, or
- Subscribe to OpenCode Go, or
- Switch the worker to a model you can use.

The connector surfaces the provider error; it does not silently switch models. See [Model routing](model-routing.md).

## Model not found

```json
{ "error": "model \"opencode-go/deepseek-v4.1-flash\" not found" }
```

Check the exact catalogue:

```text
handoff_models { "include_models": true, "filter": "deepseek" }
```

Use the returned `canonical_model`. Model IDs differ by provider, region, and subscription.

## Unauthorized / 401

The local OpenCode server uses basic auth in v2.

- Local mode: let the connector generate the password. Do not set `OPENCODE_SERVER_PASSWORD` to a different value in the environment unless you also set `OPENCODE_PASSWORD`.
- Remote mode: the server's `OPENCODE_SERVER_PASSWORD` and the connector's `OPENCODE_PASSWORD` must match.
- Username defaults to `opencode`; override both sides if you change it.

## Server missing from `/mcp`

1. Confirm the entry exists:

   ```bash
   codex mcp get codex-opencode-executor --json
   codex mcp list
   ```

2. Confirm the command is an **absolute path** and executable:

   ```bash
   ls -l /absolute/path/to/codex-opencode-executor
   /absolute/path/to/codex-opencode-executor -h
   ```

3. Fully restart Codex. MCP configuration is read at startup.

4. Check the Codex MCP logs. Startup errors usually include the binary path or a missing dependency.

## Tools never appear

- The MCP server may have failed during initialization. Run the verify script.
- `CODEX_OPENCODE_EXECUTOR_TOOLSET=core` exposes only 8 tools. Set it to `full` or remove it.
- Codex may cache a failed connection for the session. Restart Codex.

## `handoff_execute` returns `running`

This is normal when the wait budget expires before the worker finishes.

```text
handoff_check { "session_id": "<id>", "wait_seconds": 120 }
```

Do not retry `handoff_execute` with the same prompt unless you intend to create a new session and workspace.

## `timed_out`

The job deadline was exceeded. The connector attempts to interrupt the session.

Options:

- Call `handoff_check` to see the final state.
- Increase `timeout_seconds` (max 86400).
- Split the task into smaller prompts.
- Use `handoff_fire` + polling instead of one long wait.

## Pending permission or question

`handoff_check` returns:

```json
{
  "pending_permissions": [
    { "kind": "permission", "title": "bash", "preview": "npm install" }
  ]
}
```

Reply:

```text
handoff_permission_reply { "session_id": "<id>", "reply": "once" }
```

For questions:

```text
handoff_question_reply { "session_id": "<id>", "answers": [["Yes"]] }
```

If the worker tried something outside its boundary, reply `reject` and cancel the job.

## Worktree problems

### `isolation_mode: worktree` fails

The target must be a Git repository with a clean working tree. Check:

```bash
git -C /path/to/repo status --short
```

Commit or stash first.

### No worktree was created

`isolation_mode: auto` falls back to direct mode when the target is not Git. Initialize Git:

```bash
git init
git add .
git commit -m "initial"
```

### Stale worktree

List them:

```bash
git -C /path/to/repo worktree list
```

Clean up through the connector:

```text
handoff_cleanup { "session_id": "<id>", "force": true }
```

If the workspace record is gone, remove the stale worktree manually:

```bash
git -C /path/to/repo worktree remove --force <path>
git -C /path/to/repo branch -D codex-opencode-executor/<id>
```

## Verification fails

`handoff_verify` does **not** run a shell. This is invalid:

```json
{ "command": "npm test && npm run lint" }
```

Use argv:

```json
{ "command": "npm", "args": ["test"] }
```

Or write a script and call it:

```json
{ "command": "./scripts/verify.sh" }
```

The command runs in the session workspace, not your main checkout. Make sure dependencies and paths exist there.

## Codex kills the tool call

Set a longer MCP tool timeout in `~/.codex/config.toml`:

```toml
[mcp_servers.codex-opencode-executor]
tool_timeout_sec = 900
```

Long `handoff_execute` calls can legitimately take several minutes.

## Old executor / API mismatch

Errors such as:

```text
GET /global/health returned invalid JSON
decode field "location": invalid: project (field required)
unexpected field "outcome"
```

mean the executor is older than your OpenCode server. This repository contains the v2 compatibility layer. Rebuild and restart Codex.

## Port conflicts

Local mode picks a random free port. If startup fails with an address-in-use error, another process grabbed the port between selection and listen. Retry; the connector picks a new port.

## Go build fails

- Confirm Go 1.26.3+:

  ```bash
  go version
  ```

- If `go` is not on `PATH`, install it from [go.dev/dl](https://go.dev/dl/) or set `PATH`.
- Run `go mod tidy` only if you are developing the connector. Do not commit unrelated module churn.
- `CGO_ENABLED=0 make build` produces a static binary.

## Still stuck?

Collect:

```bash
codex --version
opencode --version
git --version
go version
codex mcp get codex-opencode-executor --json
python3 scripts/verify-install.py ./bin/codex-opencode-executor
```

Open an issue with the output, the exact tool call, and the full error message. Redact secrets.
