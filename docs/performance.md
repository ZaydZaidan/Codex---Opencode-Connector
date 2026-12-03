# Performance

The connector is a **control plane**. It does not run the model and it does not do the heavy coding work. Most wall-clock time is spent waiting for the model provider and the OpenCode agent loop.

That is why the most useful optimization is not a language rewrite — it is **not polling the message endpoint every 100 ms**.

## What changed

OpenCode v2 exposes a wait endpoint:

```text
POST /api/experimental/session/{id}/wait
```

The job manager now uses it before falling back to polling:

- one long-poll request while the worker runs,
- one message read to confirm the terminal turn,
- no repeated full-message fetches every 100 ms.

The wait client has no HTTP timeout; it is bounded by the job context. The old 30-second request timeout could interrupt long waits.

## Measured result

Environment: Linux, local OpenCode `2.4.4`, model `opencode-go/deepseek-v4.1-flash`, one `handoff_execute` task that creates and commits a file. Connector CPU is sampled from `/proc/<pid>/stat`; RSS is the connector process, not the OpenCode child.

| Build | Connector CPU | Connector max RSS | Wall time |
| --- | ---: | ---: | ---: |
| v0.1.0 (100 ms polling) | 0.94 s | 17.8 MB | 41.1 s |
| Optimized wait path | **0.02 s** | **16.9 MB** | 17.4 s |

Connector CPU dropped from 0.94 s to 0.02 s in this run (~47×). Because wall time also differed, normalize by duration for a fairer comparison: about **23 ms vs 1.2 ms of connector CPU per wall-second** (~20× lower). The absolute per-handoff number depends on how long the worker runs.

For context, `opencode serve` alone uses roughly **147 MB RSS** in the same environment. The connector is a small fraction of the stack.

## Binary size

| Build | Size |
| --- | ---: |
| Default (`make build`) | ~15 MB |
| Static stripped (`make build-static`) | ~11 MB |

`make build-static` uses `CGO_ENABLED=0` and `-ldflags="-s -w"`. The release workflow publishes static stripped binaries.

## Why Go (and not Rust)

A Rust rewrite is technically possible, but it is a rewrite, not a swap:

- 16 MCP tools and their schemas
- OpenCode v2 + legacy v1 HTTP compatibility
- job persistence and restart recovery
- Git worktree management, diff, verification
- permission/question handling
- tests, CI, and cross-platform release builds

The connector is I/O-bound. Rust might save a few MB of RSS, but it would not change model latency, worker runtime, or the ~147 MB OpenCode server. Go already gives:

- static binaries with `CGO_ENABLED=0`,
- trivial cross-compilation for Linux, macOS, and Windows,
- a mature MCP SDK,
- compatibility with the upstream project and its tests.

If you want to experiment with a Rust implementation, keep it in a separate branch and benchmark it against this one. Do not expect a meaningful wall-clock win for real handoffs.

## Reproduce

```bash
# Build the optimized binary
make build

# Create a scratch repository
rm -rf /tmp/bench-repo
mkdir -p /tmp/bench-repo
cd /tmp/bench-repo
git init
git config user.email demo@example.com
git config user.name Demo
echo "# bench" > README.md
git add README.md
git commit -m initial
cd -

# One real handoff; consumes a model call
python3 scripts/bench-mcp.py ./bin/codex-opencode-executor /tmp/bench-repo
```

The script prints:

```json
{
  "status": "done",
  "elapsed_s": 17.35,
  "connector_cpu_s": 0.02,
  "connector_max_rss_kb": 16936
}
```

## Tuning

- Prefer `handoff_execute` with `wait_seconds` or `handoff_fire` + `handoff_check` over busy loops in your orchestrator.
- Keep `max_final_chars` and `handoff_diff.max_chars` bounded.
- Use the `core` toolset if you do not need the full 16 tools.
- Do not enable `-log-api` in production; it logs request bodies.
- Use `make build-static` for a smaller deployment binary.

## Next steps

- [Architecture](architecture.md)
- [Configuration](configuration.md)
- [Development](development.md)
