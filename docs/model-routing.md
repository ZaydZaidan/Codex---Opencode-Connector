# Model routing: peak and off-peak

DeepSeek Go pricing has peak and off-peak windows. A common setup is:

- **Peak:** route the worker to a free or cheaper model.
- **Off-peak:** route the worker to the subscription model.

The connector does not hard-code this policy. It exposes model selection per call, so the orchestrator (Codex) can choose.

## The selector script

The repository ships [`examples/worker-model.sh`](../examples/worker-model.sh).

```bash
chmod +x examples/worker-model.sh
./examples/worker-model.sh --explain
```

Example output:

```text
UTC 2026-12-03T13:57Z (day 4, 13:57) -> OFF-PEAK
opencode-go/deepseek-v4.1-flash
```

### How it decides

| Window | Days | Model |
| --- | --- | --- |
| 01:00–04:00 UTC | Mon–Fri | peak model |
| 06:00–10:00 UTC | Mon–Fri | peak model |
| All other times | Any | off-peak model |

The default peak model is `opencode/deepseek-v4.1-flash-free`; the default off-peak model is `opencode-go/deepseek-v4.1-flash`.

Override with environment variables:

```bash
PEAK_MODEL=opencode/deepseek-v4.1-flash-free \
OFF_PEAK_MODEL=opencode-go/deepseek-v4.1-flash \
./examples/worker-model.sh
```

### Why UTC?

Pricing windows are defined in UTC. The script converts using `date -u`, so it works regardless of your local timezone.

For reference:

| UTC | WIB (UTC+7) |
| --- | --- |
| 01:00–04:00 | 08:00–11:00 |
| 06:00–10:00 | 13:00–17:00 |

## Wiring it into Codex

Copy the script to a stable location:

```bash
mkdir -p ~/.codex/scripts
cp examples/worker-model.sh ~/.codex/scripts/worker-model.sh
chmod +x ~/.codex/scripts/worker-model.sh
```

Add orchestration rules to `~/.codex/AGENTS.md` (or a project `AGENTS.md`):

```markdown
## Delegation to OpenCode workers

- I am the orchestrator. The worker is OpenCode through MCP `codex-opencode-executor`.
- Before `handoff_create_session` or `handoff_execute`, run
  `~/.codex/scripts/worker-model.sh` and pass its output as `model`.
- Peak DeepSeek Go (Mon–Fri 01:00–04:00 and 06:00–10:00 UTC):
  `opencode/deepseek-v4.1-flash-free`.
- Off-peak and weekends: `opencode-go/deepseek-v4.1-flash`.
- Never rely on the connector's default model when cost matters.
- Every delegated task must include a goal, allowed files, acceptance criteria,
  and an explicit verification command.
- Accept a worker result only after `handoff_verify` passes and I have read the diff.
- Never auto-merge. Run `handoff_cleanup` only after integration.
- If a worker fails twice on the same task, take over or split the task.
```

A ready-to-copy version is in [`examples/AGENTS.snippet.md`](../examples/AGENTS.snippet.md).

## Per-call model override

`handoff_execute` and `handoff_create_session` accept a `model` field:

```json
{
  "directory": "/repo",
  "prompt": "Add the missing tests.",
  "model": "opencode/deepseek-v4.1-flash-free"
}
```

The model is fixed for the lifetime of that session. To switch models, create a new session.

## Alternative: two MCP entries

If you prefer hard separation instead of dynamic routing, register two MCP servers:

```toml
[mcp_servers.codex-opencode-go]
command = "/path/to/codex-opencode-executor"
[mcp_servers.codex-opencode-go.env]
CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL = "opencode-go/deepseek-v4.1-flash"

[mcp_servers.codex-opencode-free]
command = "/path/to/codex-opencode-executor"
[mcp_servers.codex-opencode-free.env]
CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL = "opencode/deepseek-v4.1-flash-free"
```

Then Codex can choose the server. This doubles the MCP processes and OpenCode servers, so the script approach is usually simpler.

## Caveats

- Free tiers have their own usage limits. A free model can hit a limit mid-task. The connector surfaces the provider error; it does not silently switch models.
- Peak/off-peak definitions can change. Update the script if your provider changes its windows.
- Model availability is provider- and region-dependent. Use `handoff_models` to confirm exact IDs.
- Don't route sensitive work to a free tier unless you accept its data-handling terms.

## Verifying the current choice

```bash
~/.codex/scripts/worker-model.sh --explain
```

Inside Codex, the orchestrator can simply run the script before delegation. If the model is unavailable, `handoff_execute` returns a provider error; inspect `job_error` and choose another model.

## Next steps

- [Configuration](configuration.md)
- [Orchestrator workflows](workflows.md)
- [Troubleshooting](troubleshooting.md)
