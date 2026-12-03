# Changelog

All notable changes to this project are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Community documentation set: installation, quick start, configuration,
  architecture, MCP tool reference, workflows, model routing, security,
  compatibility, troubleshooting, FAQ, and development guides.
- CI, release workflow, issue templates, and pull request template.
- `scripts/install.sh` and `scripts/verify-install.py`.
- Peak/off-peak worker model selector and orchestrator `AGENTS.md` snippet.

### Fixed

- OpenCode v2 compatibility:
  - `/api/info` health fallback when `/global/health` serves HTML
  - v2 session create, prompt, message pagination, wait, and interrupt
  - shared basic-auth password with the managed local server
  - idle-message completion detection
  - model catalogue warm-up and provider derivation
  - v2 permission reply (`decision`) with legacy `reply` fallback
- Avoid declaring async prompts done before the worker starts.
- Treat missing question endpoints as "no pending questions".

### Changed

- Documentation rewritten for community use.
- Repository packaged as a standalone source distribution with tests.

### Performance

- Replaced 100 ms message polling with OpenCode's session wait endpoint.
  Connector CPU per handoff dropped from ~0.94 s to ~0.02 s in a measured run.
- Added a no-timeout long-poll client for wait requests.
- Added `scripts/bench-mcp.py` and a performance guide.

## [0.1.0] - 2026-12-03

### Added

- Initial community packaging of the Codex ↔ OpenCode connector.
- Local and remote OpenCode server modes.
- MCP tools for health, models, sessions, handoffs, review, verification, and
  cleanup.
- Git worktree isolation and explicit verification.
- Durable job state and restart recovery.
- Full and core toolsets.

[Unreleased]: https://github.com/ZaydZaidan/Codex---Opencode-Connector/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/ZaydZaidan/Codex---Opencode-Connector/releases/tag/v0.1.0
