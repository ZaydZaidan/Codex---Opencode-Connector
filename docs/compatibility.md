# Compatibility

## Verified matrix

| Component | Version | Status |
| --- | --- | --- |
| Codex CLI | `0.166.0` | Verified |
| OpenCode | `2.4.4` | Verified end-to-end |
| OpenCode v2 API | `2.4.x` | Primary target |
| OpenCode v1 API | `1.18.x`–`1.19.x` | Fallback included; not exhaustively tested |
| Go | `1.26.11` | Build verified; minimum `1.26.3` |
| Linux | Ubuntu 24.04 | Verified |
| macOS | — | Expected; untested |
| Windows | — | Untested |

## What "verified" means

The end-to-end test covers:

1. `handoff_health`
2. `handoff_execute` creating a worktree and session
3. worker editing files, running tests, and committing
4. `handoff_check` returning a terminal turn
5. `handoff_review` reporting files and commits
6. `handoff_diff` returning the patch
7. `handoff_verify` running `node --test` successfully
8. `handoff_cleanup` removing the workspace

Model used: `opencode-go/deepseek-v4.1-flash`. Agent: `build`.

## OpenCode API matrix

| Feature | v2 endpoint | v1 fallback |
| --- | --- | --- |
| Health | `GET /api/info` | `GET /global/health`, `GET /api/health` |
| Providers | `GET /api/provider` | `GET /provider` |
| Models | `GET /api/model` | `GET /api/provider` |
| Agents | `GET /api/agent` | — |
| Sessions | `GET /api/session` | — |
| Create session | `POST /api/session` | `POST /session` |
| Prompt | `POST /api/session/{id}/prompt` | `POST /session/{id}/message` |
| Messages | `GET /api/session/{id}/message` | `GET /session/{id}/message` |
| Wait | `POST /api/experimental/session/{id}/wait` | `POST /api/session/{id}/wait` |
| Interrupt | `POST /api/session/{id}/interrupt` | `POST /session/{id}/abort` |
| Permission list | `GET /api/permission/request` | — |
| Permission reply | `POST /api/session/{id}/permission/{requestID}/reply` | legacy `{reply}` body |
| Questions | `/api/question/request` (may be absent) | — |

## Known gaps

### Agent list may be empty

`GET /api/agent` can return an empty list on OpenCode `2.4.4` even though the default `build` agent works. If `handoff_agents` is empty, omit the `agent` field or set it explicitly.

### Question endpoint may be absent

OpenCode `2.4.4` does not expose question endpoints in some builds. The connector treats a missing endpoint as "no pending questions" so `handoff_check` does not fail.

### Provider catalogue warm-up

The model catalogue can take a few seconds to populate after the server starts. The connector waits for the count to stabilize before returning `handoff_models`.

### v1 fallback coverage

The v1 compatibility paths are exercised by unit tests and kept for older installations, but the project is verified primarily against v2.4.4. If you need a specific v1 release, please open an issue with your version and endpoint responses.

### Windows

The code contains platform-specific process handling, but no Windows end-to-end run has been recorded. Path handling, signals, and `git worktree` behavior may need adjustments.

## Codex compatibility

The connector is a standard local STDIO MCP server. It requires:

- MCP protocol `2024-11-05` or compatible,
- local process spawning,
- no OAuth (auth is handled by OpenCode).

`Auth unsupported` in `/mcp` is expected.

## Model provider compatibility

The connector passes model IDs through to OpenCode. Compatibility depends on your OpenCode provider:

- OpenCode Go
- OpenCode free tier
- OpenAI-compatible gateways
- Anthropic, xAI, and other providers configured in OpenCode

Model IDs must use `provider/model` form. Use `handoff_models` for exact selectors.

## Migrating from upstream `codex-opencode-executor`

This repository is a community fork. The MCP server name (`codex-opencode-executor`), tool names, and most environment variables are unchanged.

To migrate:

1. Clone this repository and run `make build`.
2. Point the Codex MCP command at the new binary.
3. Keep your existing `CODEX_OPENCODE_EXECUTOR_*` environment variables.
4. Restart Codex.

The main behavioral difference is the OpenCode v2 compatibility layer (health, session create, prompt, messages, wait, interrupt, auth, idle detection). Legacy v1 fallbacks are retained.

If you previously depended on the upstream default model `xai/grok-4.5`, set it explicitly; this project does not change your configured model.

## Reporting a compatibility issue

Include:

```bash
codex --version
opencode --version
uname -a
go version
```

Plus:

- the exact MCP tool call,
- the full error,
- relevant OpenCode API responses (redact secrets),
- whether it works with `opencode run` directly.

Open an issue using the bug report template.
