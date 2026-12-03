# Contributing

Thanks for wanting to improve the Codex × OpenCode Connector. This project is small enough that a thoughtful PR can land quickly.

## Ways to contribute

- **Bug reports** with a minimal reproduction
- **Compatibility reports** for OpenCode or Codex versions
- **Documentation fixes** — typos, unclear steps, missing examples
- **Tests**, especially end-to-end tests against real OpenCode versions
- **Provider setup notes** for OpenCode Go, free tier, and other providers
- **Platform support** for macOS and Windows

## Before you open a PR

1. Search existing issues and discussions.
2. For a large change, open an issue first so we can agree on scope.
3. Keep the PR focused. Separate refactors from behavior changes.
4. Add or update tests.
5. Update the docs if behavior changes.

## Development setup

```bash
git clone https://github.com/ZaydZaidan/Codex---Opencode-Connector.git
cd Codex---Opencode-Connector
make build
make check
```

Requirements:

- Go 1.26.3+
- Git
- `gofmt` (ships with Go)

You do not need a running OpenCode server for the unit tests.

## PR checklist

- [ ] `make check` passes
- [ ] New behavior has tests
- [ ] User-facing changes are documented
- [ ] No secrets, tokens, or personal paths are committed
- [ ] Commit messages are clear
- [ ] The PR description explains *why*, not just *what*

## Commit messages

Use a conventional-ish style:

```text
feat: add handoff_verify timeout
fix: handle OpenCode v2 idle messages
docs: clarify worktree isolation
test: cover legacy permission reply body
chore: bump dependencies
```

## Documentation style

- Use short paragraphs and tables.
- Prefer copy-pasteable commands.
- State prerequisites before commands.
- Use `provider/model` for selectors.
- Link to related pages instead of repeating whole sections.
- Keep examples generic; do not include personal paths or keys.

## Code style

- Run `gofmt`.
- Keep MCP tool descriptions short.
- Prefer explicit errors over silent fallbacks.
- Bound every payload that reaches the orchestrator.
- Do not auto-merge or auto-push worker changes.
- Preserve v1 compatibility when the cost is low.

## Reporting bugs

Use the bug report template and include:

```bash
codex --version
opencode --version
uname -a
go version
codex mcp get codex-opencode-executor --json
```

Plus the exact tool call and full error. Redact secrets.

## Security

Do not open a public issue for a suspected vulnerability. See [SECURITY.md](SECURITY.md).

## Code of conduct

By participating, you agree to follow [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

By contributing, you agree that your contributions are licensed under the MIT License.
