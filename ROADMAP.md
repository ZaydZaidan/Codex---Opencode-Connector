# Roadmap

This is a direction, not a promise. Priorities can change based on issues and
real-world reports.

## Now

- Keep OpenCode v2 compatibility current
- Improve end-to-end tests against real OpenCode releases
- Document provider-specific setup (OpenCode Go, free tier, gateways)
- Make the first-run experience faster and more predictable

## Next

- macOS and Windows verification
- Better v1 fallback coverage
- Structured worker result schema for machine-readable review
- Optional per-session resource limits
- More examples: monorepos, Python, Rust, Go, TypeScript

## Later

- Optional container-based isolation adapter
- Pluggable workspace backends
- Dashboard for active workers and verification history
- Multi-machine worker orchestration over a private network

## Non-goals

- Replacing Codex's native subagent system
- Auto-merging worker changes
- Storing provider API keys
- Acting as a general-purpose sandbox
- Supporting every OpenCode API change instantly

## Suggest a direction

Open a feature request with:

- the problem,
- who it affects,
- what you tried,
- what a good outcome looks like.
