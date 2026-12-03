# Quick start: your first handoff

This walkthrough takes about five minutes and uses a disposable scratch repository. Nothing touches your real projects.

> **Before you start:** complete [Installation](installation.md) and confirm `handoff_health` returns `ok: true`.

## 1. Create a scratch repository

The connector isolates work best when the target is a clean Git repository.

```bash
rm -rf /tmp/handoff-demo
mkdir -p /tmp/handoff-demo
cd /tmp/handoff-demo
git init
git config user.email "demo@example.com"
git config user.name "Handoff Demo"
printf '# Handoff demo\n' > README.md
git add README.md
git commit -m "initial"
```

## 2. Ask Codex to delegate

In Codex, open the scratch directory (or mention the absolute path) and send:

```text
Use handoff_execute with:
- directory: /tmp/handoff-demo
- prompt: Add math.js exporting add(a, b), add math.test.js using node:test
  that asserts add(2, 3) === 5, run node --test math.test.js, and commit
  both files with message "add math module". Do not touch README.md.
- model: opencode-go/deepseek-v4.1-flash
- agent: build
- isolation_mode: worktree
- wait_seconds: 240
```

You do not have to spell out every field. A good orchestrator will fill sensible defaults. The explicit version above is useful for the first run because it removes ambiguity.

## 3. What Codex does

```text
handoff_health
  → ok: true

handoff_execute
  → creates a worktree
  → creates an OpenCode session
  → sends the prompt
  → waits for the worker
  → reads the final answer
  → returns status + review

handoff_verify
  → runs node --test math.test.js in the worktree
  → passed: true

handoff_diff
  → shows the exact patch
```

## 4. Expected result

A successful `handoff_execute` looks like this (abridged):

```json
{
  "status": "done",
  "session_id": "ses_01H...",
  "model": "opencode-go/deepseek-v4.1-flash",
  "agent": "build",
  "final_text": "Done. Both files added, tests pass, commit created.",
  "review": {
    "available": true,
    "changed_file_count": 2,
    "changed_files": [
      { "path": "math.js", "status": "A" },
      { "path": "math.test.js", "status": "A" }
    ],
    "commit_count": 1,
    "commits": [
      { "hash": "a1b2c3d...", "subject": "add math module" }
    ],
    "diff_stat": "math.js | 5 +++++\n math.test.js | 7 +++++++\n 2 files changed, 12 insertions(+)"
  }
}
```

## 5. Review before you trust

Ask Codex to run:

```text
handoff_review   { "session_id": "<id>" }
handoff_diff     { "session_id": "<id>" }
handoff_verify   { "session_id": "<id>", "checks": [
  { "name": "node-test", "command": "node", "args": ["--test", "math.test.js"] }
]}
```

`handoff_verify` takes an **executable + argv array**. Shell syntax is not interpreted, so pipelines and `&&` do not work. Use a script if you need shell composition.

## 6. Integrate and clean up

The connector does **not** merge automatically. Codex (or you) must integrate the branch or apply the patch.

After integration:

```text
handoff_cleanup { "session_id": "<id>" }
```

If you want to discard the work instead:

```text
handoff_cleanup { "session_id": "<id>", "force": true }
```

`force: true` removes uncommitted changes and commits. Use it only on disposable work.

## What if the directory is not a Git repository?

With `isolation_mode: auto`, the connector falls back to **direct mode** and runs the worker in the directory itself. The worker may initialize Git and commit there, depending on your prompt.

If you want isolation, initialize Git first:

```bash
git init
git add .
git commit -m "initial"
```

Or force a mode explicitly:

- `isolation_mode: "worktree"` — require a worktree; fails if the repo is not clean.
- `isolation_mode: "none"` — run directly in the target directory.

Read more: [Isolation modes](architecture.md#workspace-isolation).

## Async variant

For long tasks, use `async` and poll:

```text
handoff_execute {
  "directory": "/tmp/handoff-demo",
  "prompt": "Run the full test suite and fix failures.",
  "async": true
}
```

Then:

```text
handoff_check { "session_id": "<id>", "wait_seconds": 120 }
```

`handoff_check` returns `running` or a terminal status. When it returns `done`, read `final_text` and call `handoff_verify`.

## Common first-run issues

| Symptom | Fix |
| --- | --- |
| `handoff_health` fails | OpenCode is not reachable. Run `opencode run` manually. See [Troubleshooting](troubleshooting.md#health-fails). |
| `model not found` | Use `handoff_models` to get the exact `canonical_model`. |
| Worker waits for permission | Use `handoff_check` to see pending permission requests, then reply. Or use `permission_mode: "yolo"` inside a disposable worktree. |
| `handoff_execute` returns `running` | The wait budget expired. Call `handoff_check` with the session ID. |
| No worktree was created | The target was not a clean Git repo. See above. |

## Next steps

- [Orchestrator workflows](workflows.md)
- [MCP tool reference](mcp-tools.md)
- [Configuration](configuration.md)
- [Security model](security.md)
