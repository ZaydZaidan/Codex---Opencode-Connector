# Support

## Documentation first

Most questions are answered in:

- [Installation](docs/installation.md)
- [Quick start](docs/quickstart.md)
- [Configuration](docs/configuration.md)
- [Troubleshooting](docs/troubleshooting.md)
- [FAQ](docs/faq.md)

## Where to ask

| Topic | Where |
| --- | --- |
| Question / showcase | GitHub Discussions |
| Bug | GitHub issue (bug report template) |
| Feature idea | GitHub issue (feature request template) |
| Security issue | [Private vulnerability report](SECURITY.md) |
| Compatibility report | GitHub issue (bug report template) |
| Documentation fix | Pull request |

## Before opening an issue

Run:

```bash
codex --version
opencode --version
git --version
go version
codex mcp get codex-opencode-executor --json
python3 scripts/verify-install.py ./bin/codex-opencode-executor
```

Include the output and the exact tool call. Redact API keys, tokens, private
paths, and proprietary code.

## What we cannot support

- Broken provider credentials — fix those in OpenCode
- Provider billing or region restrictions
- Codex, OpenCode, or model-provider outages
- Custom forks with unreviewed changes

## Response expectations

This is a community project. Maintainers respond when they can. Clear
reproductions and minimal examples get faster answers.
