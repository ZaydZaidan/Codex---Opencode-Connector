# Security policy

## Supported versions

| Version | Supported |
| --- | --- |
| `main` (latest) | ✅ |
| Latest tagged release | ✅ |
| Older releases | Best effort |

## Reporting a vulnerability

Please **do not** open a public issue for a suspected vulnerability.

Use GitHub's private reporting flow:

1. Go to the repository's **Security** tab.
2. Click **Report a vulnerability**.
3. Include:
   - affected version or commit,
   - a minimal reproduction,
   - impact assessment,
   - any suggested fix.

If private reporting is unavailable, contact the maintainer through the repository's GitHub profile and ask for a private channel. Do not include exploit details in a public message.

## What to expect

- Acknowledgement within a few days.
- A triage decision and severity assessment.
- A coordinated disclosure timeline if the report is valid.
- Credit in the advisory unless you prefer to remain anonymous.

## Scope

In scope:

- The connector binary and its MCP surface
- Authentication handling for the local/remote OpenCode server
- Command execution paths
- Workspace isolation and cleanup
- Secret leakage through logs or tool output
- Prompt-injection paths that lead to unauthorized actions
- Dependency vulnerabilities that affect the connector

Out of scope:

- Vulnerabilities in Codex, OpenCode, Git, or model providers themselves
  (report those upstream)
- Misconfiguration by the user (for example, exposing a remote server publicly)
- Social engineering
- Denial of service against your own machine
- Issues that require `yolo` plus a hostile prompt, unless the connector claims
  a sandbox boundary it does not provide

## Security model

The connector is **not a sandbox**. The worker runs as your OS user and can
access anything that user can, subject to the permissions you grant. Git
worktrees isolate changes, not filesystem access.

Read the full [security model](docs/security.md).

## Hardening checklist

- [ ] Use `permission_mode: "inherit"` or `"ask"` for untrusted repositories
- [ ] Use `isolation_mode: "worktree"` for clean Git repositories
- [ ] Do not expose a remote OpenCode server publicly
- [ ] Set a strong `OPENCODE_SERVER_PASSWORD` in remote mode
- [ ] Avoid `-log-api` when prompts may contain secrets
- [ ] Run untrusted code in a disposable container or VM
- [ ] Review diffs before integration
- [ ] Keep dependencies updated

## Safe harbor

We support good-faith security research. We will not pursue legal action for
research that:

- is conducted on your own systems or with explicit permission,
- avoids privacy violations, data destruction, and service disruption,
- reports findings privately and gives us reasonable time to fix them.

## Attribution

Thank you to everyone who reports issues responsibly.
