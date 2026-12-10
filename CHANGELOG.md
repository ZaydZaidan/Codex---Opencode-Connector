# Changelog

All notable changes to this project are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `docs/opencode-to-codex.md`: the reverse direction — how an OpenCode agent
  accesses Codex without the connector (local `codex exec`, SSH to a Codex
  host, native catalog models), plus verified limitations: catalog vs CLI
  availability, separate auth stores, bubblewrap sandbox file-access
  failures and the disposable-copy manifest method, the
  `-c "mcp_servers={}"` kill-switch, and ChatGPT-plan quota/cost. Linked
  from `README.md`, `README.id.md`, and the docs index.

## [0.2.0] - 2026-12-03

### Performance

- Replaced 100 ms message polling with OpenCode's session wait endpoint.
  In a measured handoff, connector CPU dropped from `0.94 s` to `0.02 s`
  (~47× absolute; ~20× normalized for wall time).
- Added a no-timeout long-poll client for wait requests.
- Kept the legacy polling path as a fallback for older servers and tests.
- Added `scripts/bench-mcp.py` and `docs/performance.md`.

### Changed

- Simplified the banner to the Codex/OpenCode orchestrator/worker concept.
- Added an FAQ entry explaining why Go is a better fit than a Rust rewrite for
  this I/O-bound control plane.

## [0.1.0] - 2026-12-03

### Added

- Initial community release of the Codex ↔ OpenCode connector.
- Local and remote OpenCode server modes.
- 16 MCP tools: health, agents, models, sessions, create, fire, execute, check,
  review, cancel, workspace, diff, verify, cleanup, permission reply, and
  question reply.
- Git worktree isolation with explicit verification.
- Durable job state and restart recovery.
- OpenCode v2 API compatibility with legacy v1 fallbacks.
- Full and core toolsets.
- Documentation set: installation, quick start, configuration, architecture,
  MCP tool reference, workflows, model routing, security, compatibility,
  troubleshooting, FAQ, development, and performance.
- CI, release workflow, issue templates, pull request template, and CODEOWNERS.
- Install and MCP verification scripts.
- Peak/off-peak worker model selector and `AGENTS.md` orchestrator rules.
- English and Indonesian READMEs.
- MIT license and upstream attribution.

### Fixed

- OpenCode v2 health checks when `/global/health` serves the web UI.
- v2 session create, prompt, paginated messages, wait, and interrupt.
- Shared basic-auth password with the managed local server.
- Idle-message completion detection.
- Model catalogue warm-up and provider derivation.
- v2 permission reply (`decision`) with legacy `reply` fallback.
- Missing question endpoints treated as "no pending questions".

[Unreleased]: https://github.com/ZaydZaidan/Codex---Opencode-Connector/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/ZaydZaidan/Codex---Opencode-Connector/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/ZaydZaidan/Codex---Opencode-Connector/releases/tag/v0.1.0
