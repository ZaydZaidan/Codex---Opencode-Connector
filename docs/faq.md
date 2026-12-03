# FAQ

## Is this an official OpenAI or OpenCode project?

No. It is an independent community project. It is not affiliated with OpenAI, OpenCode, or any model provider.

## Is this the same as Codex subagents?

No. Codex subagents live inside Codex's agent pool. This connector is an external MCP server that talks to a separate OpenCode process. The worker has its own context, model, session, and tools.

## Does the worker run in the same context as Codex?

No. The worker has an independent OpenCode session and context window. Codex only sees the compact results returned by the MCP tools.

## Does the connector merge worker changes automatically?

No. Worker changes stay on a separate branch or in a direct workspace. Codex reviews the diff, runs verification, and integrates explicitly.

## Does it work with OpenCode v1 and v2?

Yes, with caveats. The connector implements the v2 API and includes legacy v1 fallbacks. It is verified against OpenCode `2.4.4`. Older v1 releases are supported on a best-effort basis; see [Compatibility](compatibility.md).

## Which models can I use?

Any model available in your OpenCode installation. Use `handoff_models` to find exact `provider/model` selectors.

Examples:

- `opencode-go/deepseek-v4.1-flash`
- `opencode/deepseek-v4.1-flash-free`
- `xai/grok-4.5`

## Can I use it without OpenCode Go?

Yes. You need an OpenCode provider, but it does not have to be OpenCode Go. Configure any provider in OpenCode and use its `provider/model` selector.

## Does it store my API keys?

No. Provider credentials stay in OpenCode's credential store. The connector generates a local server password and stores job/workspace metadata, not provider keys.

## Why does Codex show `Auth unsupported`?

That is normal for a local STDIO MCP server. Codex does not authenticate it. OpenCode handles provider authentication.

## Why does `handoff_execute` return `running`?

The wait budget expired before the worker finished. Call `handoff_check` with the session ID. The job is still alive in the connector process.

## Can I run multiple workers in parallel?

Yes. Start with 2–3 and give each worker a disjoint file area. See [Orchestrator workflows](workflows.md#pattern-4--parallel-workers).

## Can two workers edit the same session?

No. A session can have one active job at a time. Use different sessions for parallel work.

## What happens if the connector restarts?

Running jobs become `unknown` and are reconciled with the OpenCode session. Terminal jobs stay terminal. See [Job lifecycle](architecture.md#job-lifecycle).

## Does it work on Windows?

Untested. The code has platform-specific process handling, but the project is verified on Linux. Contributions welcome.

## Do I need Go?

Only to build from source. If you have a prebuilt release, you do not need Go.

## Can I install it with `go install`?

Yes, after a tagged release:

```bash
go install github.com/ZaydZaidan/Codex---Opencode-Connector/cmd/codex-opencode-executor@latest
```

If your Go toolchain has trouble with the repository name, clone the repository and use `make build` instead. Both produce the same binary.

## How do I update?

```bash
git pull
make build
```

Then restart Codex.

## How do I remove it?

```bash
codex mcp remove codex-opencode-executor
rm -f ~/.local/bin/codex-opencode-executor
rm -rf ~/.cache/codex-opencode-executor
```

## Is `yolo` safe?

No. `yolo` removes approval prompts; it is not a sandbox. Use it only in a disposable worktree or isolated environment.

## Why is the diff truncated?

Diffs are bounded to protect the orchestrator's context. Use `max_chars` on `handoff_diff` (up to 100000) or inspect the worktree directly with Git.

## Why are untracked files missing from `handoff_diff`?

`handoff_diff` shows tracked-file diffs. `handoff_workspace` lists untracked files. Ask the worker to `git add` files if you need them in the diff.

## Can I use a remote OpenCode server?

Yes. Use `OPENCODE_MODE=remote`, `OPENCODE_URL`, and `OPENCODE_PASSWORD`. Always protect the server with a strong password and a private network.

## Why Go instead of Rust?

The connector is a control plane; it spends most of its time waiting on the model provider and OpenCode. Go gives static binaries, easy cross-compilation, a mature MCP SDK, and compatibility with the upstream codebase. A Rust rewrite would be a large project for a small RSS gain and no meaningful wall-clock improvement. See [Performance](performance.md).

## What is the license?

MIT. See [LICENSE](../LICENSE).

## How can I contribute?

Read [CONTRIBUTING.md](../CONTRIBUTING.md). Compatibility reports, docs fixes, and end-to-end tests are especially useful.
