# Development

This page is for contributors working on the connector itself.

## Repository layout

```text
cmd/
  codex-opencode-executor/   MCP server entrypoint + process management
  codex-opencode-runner/     Headless CLI runner (upstream helper)
internal/
  mcputil/                   MCP server helpers
  runner/                    CLI runner implementation
  tools/mcputil/             MCP tool registration helpers
  tools/opencode/            OpenCode client, manager, tools, formatting
    opencodeapi/             Generated OpenAPI client (ogen)
  workspace/                 Git worktrees, diff, verification, state
docs/                        Documentation
examples/                    Config and orchestration examples
scripts/                     Install and verification scripts
assets/                      Banner and diagrams
```

## Build

```bash
make build          # bin/codex-opencode-executor
make build-static   # CGO_ENABLED=0
```

Or directly:

```bash
go build -trimpath -o bin/codex-opencode-executor ./cmd/codex-opencode-executor
```

## Test

```bash
make test           # go test ./...
make test-race      # go test -race ./...
make vet
make fmt
make check          # fmt + vet + test
```

The test suite uses in-memory MCP transports and generated OpenAPI mocks. It does not require a running OpenCode server.

## Manual end-to-end test

Use a disposable repository:

```bash
rm -rf /tmp/connector-e2e
mkdir -p /tmp/connector-e2e
cd /tmp/connector-e2e
git init
git config user.email "dev@example.com"
git config user.name "Connector Dev"
echo "# e2e" > README.md
git add README.md
git commit -m "initial"
```

Then call `handoff_execute` from Codex, or use the MCP verify script plus a custom client. Verify:

- a worktree exists under `~/.cache/codex-opencode-executor/worktrees`,
- the worker commits on `codex-opencode-executor/<id>`,
- `handoff_verify` runs a real command,
- `handoff_cleanup` removes the worktree.

## Adding an MCP tool

1. Add a constant in `internal/tools/opencode/toolset.go`.
2. Add the tool to `toolCatalog` in `internal/tools/opencode/tools.go`.
3. Add it to the `full` and/or `core` toolset lists.
4. Add a handler function with a typed parameter struct.
5. Write tests for validation, success, and error paths.
6. Document it in `docs/mcp-tools.md`.

Keep tool descriptions short and action-oriented. Codex uses them to choose tools.

## OpenAPI client

`internal/tools/opencode/opencodeapi` is generated from `opencode.openapi.json` using [ogen](https://github.com/ogen-go/ogen).

Regenerate only when the spec changes:

```bash
go generate ./internal/tools/opencode/opencodeapi
```

Do not hand-edit generated files. The connector also has manual HTTP calls for v2 endpoints that are missing or incompatible in the generated client; keep those in `client.go` with tests.

## Formatting and linting

```bash
gofmt -w .
go vet ./...
```

CI runs `make check` and a race test.

## Commit style

Use conventional-ish messages:

```text
feat: add handoff_verify timeout
fix: handle OpenCode v2 idle messages
docs: clarify worktree isolation
test: cover legacy permission reply body
```

Keep commits focused. Separate refactors from behavior changes.

## Release

Tags follow `vMAJOR.MINOR.PATCH`. The release workflow builds static binaries for:

- linux/amd64, linux/arm64
- darwin/amd64, darwin/arm64
- windows/amd64

Attach the archives to the GitHub release.

## Design constraints

- Never write provider API keys to disk or logs.
- Keep MCP responses bounded.
- Prefer explicit errors over silent fallbacks.
- Do not merge worker changes automatically.
- Preserve v1 fallbacks where they are cheap.
- Add tests for every compatibility branch.

## Next steps

- [Contributing](../CONTRIBUTING.md)
- [Architecture](architecture.md)
- [MCP tool reference](mcp-tools.md)
