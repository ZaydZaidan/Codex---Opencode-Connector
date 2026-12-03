# Orchestrator workflows

This page is a practical playbook for using the connector well. The short version:

> **Codex decides. OpenCode types. The connector proves what happened.**

## The delegation contract

Every delegated task should include:

1. **Goal** — what must be true when the worker finishes.
2. **Boundary** — which files or directories the worker may touch.
3. **Acceptance criteria** — observable conditions, not vibes.
4. **Verification** — an explicit command Codex will run afterwards.
5. **Integration rule** — commit, leave uncommitted, or produce a patch.

A good prompt is boring, specific, and testable.

### Task template

```text
Goal:
  Add input validation to the CSV parser.

Allowed area:
  src/csv/parser.ts
  src/csv/parser.test.ts

Do not touch:
  package.json, lockfiles, CI config, or unrelated modules.

Acceptance criteria:
  - Empty input returns an empty array.
  - A row with the wrong column count throws ValidationError.
  - Existing tests still pass.

Verification:
  npm test -- csv

Finish with:
  - files changed
  - tests run
  - commit hash
  - blockers
```

## Pattern 1 — one-shot task

Use `handoff_execute` when the task is self-contained.

```text
handoff_execute {
  "directory": "/repo",
  "prompt": "<task template>",
  "model": "opencode-go/deepseek-v4.1-flash",
  "agent": "build",
  "profile": "implementation",
  "wait_seconds": 240,
  "max_final_chars": 1600
}
```

Then:

```text
handoff_review { "session_id": "<id>" }
handoff_diff   { "session_id": "<id>" }
handoff_verify { "session_id": "<id>", "checks": [
  { "name": "tests", "command": "npm", "args": ["test", "--", "csv"] }
]}
```

Only after all three look correct does Codex integrate.

## Pattern 2 — durable session, multiple tasks

Use `handoff_create_session` + `handoff_fire` when the worker should keep context across several prompts.

```text
handoff_create_session {
  "directory": "/repo",
  "model": "opencode-go/deepseek-v4.1-flash",
  "agent": "build",
  "title": "CSV validation"
}
```

```text
handoff_fire {
  "session_id": "<id>",
  "prompt": "First, add failing tests for the three acceptance criteria."
}
```

```text
handoff_check {
  "session_id": "<id>",
  "wait_seconds": 120,
  "include_workspace": true
}
```

Then fire the implementation prompt in the same session. The worker keeps the file context and earlier decisions.

## Pattern 3 — long-running / async

```text
handoff_execute {
  "directory": "/repo",
  "prompt": "Run the full suite, fix all deterministic failures, and commit each logical fix.",
  "async": true
}
```

Poll:

```text
handoff_check {
  "session_id": "<id>",
  "wait_seconds": 180,
  "max_final_chars": 1600
}
```

`handoff_check` returns `running` until the worker's latest turn is terminal. If the job deadline is near, `handoff_check` may return `timed_out`; inspect `job_error`.

## Pattern 4 — parallel workers

Start with **2–3 workers**, not ten.

```text
Worker A: parser validation       → src/csv/parser*
Worker B: CLI error messages      → src/cli/errors*
Worker C: docs for both           → docs/csv*
```

Rules:

- Give each worker a disjoint file area.
- Never let two workers edit the same file.
- Integrate one branch at a time.
- Re-run verification after every integration.

The connector supports parallel sessions, but Git conflicts and review load are still your problem.

## Pattern 5 — read-only diagnosis

Use `profile: "diagnosis"` or `profile: "review"`. The connector appends a read-only instruction:

```text
Read-only: do not mutate files, git state, or configuration.
Diagnose only. Report concise evidence.
```

Even so, inspect the diff. A model can ignore instructions.

## Pattern 6 — permission-gated work

With `permission_mode: "inherit"` or `"ask"`, the worker may pause on a permission request.

```text
handoff_check { "session_id": "<id>" }
```

Response:

```json
{
  "status": "running",
  "pending_permissions": [
    { "kind": "permission", "title": "bash", "preview": "npm install" }
  ]
}
```

Reply:

```text
handoff_permission_reply {
  "session_id": "<id>",
  "reply": "once",
  "message": "Approved for this task only."
}
```

Use `always` sparingly. Use `reject` when the worker tries something outside the boundary.

## Pattern 7 — greenfield directory

```text
handoff_create_session {
  "directory": "/tmp/new-service",
  "create_directory": true,
  "model": "opencode-go/deepseek-v4.1-flash",
  "agent": "build"
}
```

The parent must exist and the exact path must not exist. The worker can initialize Git and commit inside it.

## Reviewing a worker result

Do not accept a worker because `status: done`. Accept it when:

- `handoff_verify` passed,
- the diff matches the requested boundary,
- no unrelated files changed,
- the commit message is sensible,
- the orchestrator understands the change.

Recommended review order:

```text
1. handoff_check      → status, final_text, pending actions
2. handoff_review     → changed files, commits, diff stat
3. handoff_diff       → actual patch
4. handoff_verify     → executable checks
5. handoff_workspace  → full report if anything is unclear
```

## Integration

The connector never merges. Choose one:

### Merge the worker branch

```bash
git worktree list
git branch --list 'codex-opencode-executor/*'
git merge --no-ff codex-opencode-executor/<id>
```

### Apply the patch

```bash
# Inspect first
git diff <base_commit>..<head_commit>

# Apply to the current branch
git diff <base_commit>..<head_commit> | git apply
```

### Cherry-pick commits

```bash
git cherry-pick <commit>
```

After integration and verification:

```text
handoff_cleanup { "session_id": "<id>" }
```

## Failure handling

| Failure | Action |
| --- | --- |
| Worker returns `error` | Read `job_error`; retry once with a narrower prompt |
| Worker returns `timed_out` | Split the task; increase `timeout_seconds` only if justified |
| Verification fails | Send the failure output back to the same session with `handoff_fire` |
| Worker edits outside the boundary | Reject, clean up with `force: true`, retry with a stricter prompt |
| Worker is stuck on permission | Reply or cancel |
| Two workers conflict | Integrate one, rebase the other, re-run verification |

### Retry policy

A reasonable default:

1. First failure: retry once with the exact error output and a narrower scope.
2. Second failure: take over in Codex or split the task.
3. Never retry the same prompt unchanged more than twice.

## Anti-patterns

- **“Fix the project.”** Too broad. No acceptance criteria.
- **Let the worker merge.** The connector does not merge; do not script around the review.
- **Run ten workers on one module.** Review and conflict cost dominates.
- **Trust `final_text`.** The worker can be confidently wrong. Verify.
- **Use `yolo` on your main checkout.** Use a worktree or disposable environment.
- **Skip `handoff_cleanup`.** Stale worktrees accumulate and obscure the branch list.

## Next steps

- [MCP tool reference](mcp-tools.md)
- [Architecture](architecture.md)
- [Model routing](model-routing.md)
- [Security](security.md)
