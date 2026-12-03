# MCP tool reference

All tools are called through Codex's MCP connection. Parameters use `snake_case`.

Common optional location fields accepted by most tools:

| Field | Type | Meaning |
| --- | --- | --- |
| `directory` | string | Project directory or worktree path |
| `workspace` | string | Optional OpenCode workspace identifier |

## At a glance

| Tool | Mutates | Typical use |
| --- | --- | --- |
| [`handoff_health`](#handoff_health) | No | Confirm connectivity |
| [`handoff_agents`](#handoff_agents) | No | Discover agent names |
| [`handoff_models`](#handoff_models) | No | Discover exact model selectors |
| [`handoff_sessions`](#handoff_sessions) | No | Inspect existing sessions |
| [`handoff_create_session`](#handoff_create_session) | Yes | Prepare a durable worker |
| [`handoff_fire`](#handoff_fire) | Yes | Submit without waiting |
| [`handoff_execute`](#handoff_execute) | Yes | One-shot create + run + review |
| [`handoff_check`](#handoff_check) | No | Poll progress |
| [`handoff_review`](#handoff_review) | No | Compact review |
| [`handoff_cancel`](#handoff_cancel) | Yes | Stop a running worker |
| [`handoff_workspace`](#handoff_workspace) | No | Full workspace report |
| [`handoff_diff`](#handoff_diff) | No | Bounded Git diff |
| [`handoff_verify`](#handoff_verify) | Yes | Run explicit checks |
| [`handoff_cleanup`](#handoff_cleanup) | Yes | Remove workspace |
| [`handoff_permission_reply`](#handoff_permission_reply) | Yes | Answer a permission prompt |
| [`handoff_question_reply`](#handoff_question_reply) | Yes | Answer a clarification question |

---

## `handoff_health`

Check that the connector can reach the OpenCode server.

**Parameters:** none.

**Returns:**

```json
{
  "ok": true,
  "base_url": "http://127.0.0.1:49152",
  "message": "opencode server is reachable"
}
```

The `data` field is hidden from the MCP payload but may appear in debug logs. A failed health call returns `ok: false` with a message.

---

## `handoff_agents`

List agents available in a directory.

**Parameters:** `directory?`, `workspace?`

**Returns:**

```json
{
  "agents": [
    { "name": "build", "description": "...", "mode": "primary" }
  ]
}
```

> OpenCode v2.4.x may return an empty agent list even when the default `build` agent works. If the list is empty, omit `agent` or set it explicitly.

---

## `handoff_models`

List providers and models. Use this to get exact `provider/model` selectors.

**Parameters:**

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `directory` | string | — | Scope the catalogue to a project |
| `workspace` | string | — | Optional workspace |
| `include_models` | boolean | `false` | Include individual models |
| `filter` | string | — | Substring, glob, or regex; implies `include_models` |
| `limit` | integer | `50` | Max models; `-1` unlimited; `0` = default |

**Returns:**

```json
{
  "providers": [
    { "id": "opencode-go", "models": 2 }
  ],
  "models": [
    {
      "provider_id": "opencode-go",
      "id": "deepseek-v4.1-flash",
      "name": "DeepSeek V4.1 Flash 1017",
      "canonical_model": "opencode-go/deepseek-v4.1-flash"
    }
  ]
}
```

Pass `canonical_model` directly to `handoff_execute.model` or `handoff_create_session.model`.

> The catalogue can take a few seconds to populate after the OpenCode server starts. The connector waits for it to stabilize before returning.

---

## `handoff_sessions`

List OpenCode sessions visible in a directory.

**Parameters:** `directory?`, `workspace?`

**Returns:**

```json
{
  "sessions": [
    {
      "id": "ses_01H...",
      "title": "Create and commit hello.txt",
      "created_at": 1796306540159,
      "updated_at": 1796306550000
    }
  ]
}
```

Timestamps are Unix milliseconds.

---

## `handoff_create_session`

Create a worker session and bind it to a workspace. Use this when you want to submit multiple tasks to the same session.

**Parameters:**

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `directory` | string | connector default | Project directory |
| `workspace` | string | — | Optional workspace identifier |
| `title` | string | — | Human-readable session title |
| `parent_id` | string | — | Link to a parent OpenCode session |
| `model` | string | default model | `provider/model`; fixed for the session |
| `provider_id` | string | — | Alternative to `model`; requires `model_id` |
| `model_id` | string | — | Alternative to `model`; requires `provider_id` |
| `agent` | string | default agent | OpenCode agent name |
| `permission_mode` | string | connector default | `inherit`, `ask`, `deny`, `yolo` |
| `isolation_mode` | string | connector default | `auto`, `worktree`, `none` |
| `create_directory` | boolean | `false` | Create a missing path as greenfield |

**Returns:**

```json
{
  "session_id": "ses_01H...",
  "title": "Fix parser edge cases",
  "model": "opencode-go/deepseek-v4.1-flash",
  "agent": "build",
  "permission_mode": "inherit",
  "workspace": {
    "mode": "worktree",
    "directory": "/home/me/.cache/codex-opencode-executor/worktrees/...",
    "branch": "codex-opencode-executor/1a2b3c4d",
    "base_commit": "abc123..."
  }
}
```

`model` and `provider_id`/`model_id` cannot be combined.

### Greenfield mode

`create_directory: true` requires:

- the exact path does not exist,
- the parent exists,
- the parent is not a symlink.

The connector creates the directory and records it as a greenfield workspace. The worker can then initialize Git.

---

## `handoff_fire`

Submit a prompt to an existing session and return without waiting.

**Parameters:**

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `session_id` | string | required | From `handoff_create_session` |
| `prompt` | string | required | Task text |
| `directory` | string | workspace | Project directory override |
| `workspace` | string | — | Optional workspace |
| `agent` | string | session/default | Agent override |
| `verbose` | boolean | `false` | Include raw messages in the result |
| `wait_seconds` | integer | `0` | Wait 0–300s before returning |
| `idempotency_key` | string | — | Retry key scoped to this session |
| `timeout_seconds` | integer | server default | Execution deadline; max 86400 |

**Returns:**

```json
{
  "session_id": "ses_01H...",
  "status": "running",
  "prompt_message_id": "msg_01H...",
  "deadline": "2026-12-03T14:00:00Z",
  "message": "prompt submitted; use handoff_check with this session_id to monitor progress"
}
```

If `wait_seconds > 0`, the call waits up to that budget. If the worker finishes first, the status becomes terminal.

### Idempotency

Reusing the same `idempotency_key` with the same request returns the existing job. Reusing it with different input is rejected.

---

## `handoff_execute`

The compact one-shot tool: create a session, submit a prompt, wait, and return a review.

**Parameters:** all `handoff_create_session` fields, plus:

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `prompt` | string | required | Task text |
| `timeout_seconds` | integer | server default | Execution deadline; max 86400 |
| `wait_seconds` | integer | `300` | Wait 0–300s; omit for 300 |
| `async` | boolean | `false` | Return immediately after submit |
| `max_final_chars` | integer | `1200` | Bound on `final_text`; max 4000 |
| `profile` | string | `implementation` | `implementation`, `diagnosis`, `review`, `none` |
| `idempotency_key` | string | — | Submission-only retry key |
| `skip_review` | boolean | `false` | Omit the compact review |

### Profiles

| Profile | Appended instruction |
| --- | --- |
| `implementation` | Make changes, run validation, commit logical units, report status/commits/tests/blockers |
| `diagnosis` | Read-only; do not mutate files, Git state, or config |
| `review` | Read-only; review only, report evidence |
| `none` | Prompt is sent unchanged |

The profile suffix is **appended**, never replacing your prompt.

**Returns:**

```json
{
  "session_id": "ses_01H...",
  "status": "done",
  "model": "opencode-go/deepseek-v4.1-flash",
  "agent": "build",
  "final_text": "Done. Tests pass. Commit a1b2c3d.",
  "review": {
    "available": true,
    "has_changes": true,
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

If the wait budget expires:

```json
{
  "status": "running",
  "session_id": "ses_01H...",
  "final_text": ""
}
```

Call `handoff_check` with the same session ID.

### Idempotency caveat

`handoff_execute.idempotency_key` is applied only to the prompt submission, **after** the session and workspace are created. Retrying the whole call creates a new session. For whole-call idempotency, use `handoff_create_session` + `handoff_fire`.

---

## `handoff_check`

Poll a session and get a bounded progress report.

**Parameters:**

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `session_id` | string | required | Session to inspect |
| `directory` | string | workspace | Project directory |
| `workspace` | string | — | Optional workspace |
| `verbose` | boolean | `false` | Include bounded raw messages |
| `wait_seconds` | integer | `0` | Wait 0–300s for completion |
| `include_workspace` | boolean | `false` | Attach a compact workspace report |
| `max_final_chars` | integer | `1200` | Bound on `final_text`; max 4000 |

**Returns:**

```json
{
  "session_id": "ses_01H...",
  "status": "running",
  "final_text": "",
  "pending_permissions": [
    { "kind": "permission", "title": "bash", "preview": "npm test" }
  ],
  "pending_questions": [],
  "errors": []
}
```

Terminal statuses may include:

```json
{
  "status": "done",
  "final_text": "Implemented and tested.",
  "workspace": {
    "available": true,
    "changed_file_count": 3,
    "commit_count": 1,
    "diff_stat": "...",
    "verification": [
      { "name": "test", "status": "passed", "exit_code": 0 }
    ]
  }
}
```

`final_text` is only populated for terminal turns and is truncated to `max_final_chars`.

---

## `handoff_review`

Compact workspace review without paths, metadata, or full diffs.

**Parameters:**

| Field | Type | Default | Max |
| --- | --- | --- | --- |
| `session_id` | string | required | — |
| `changed_file_limit` | integer | `20` | `100` |
| `commit_limit` | integer | `10` | `50` |
| `verification_limit` | integer | `5` | `20` |

**Returns:** changed files, commits, diff stat, and verification rows (no stdout/stderr).

---

## `handoff_cancel`

Stop an active worker.

**Parameters:** `session_id` (required), `directory?`, `workspace?`

**Returns:**

```json
{
  "session_id": "ses_01H...",
  "status": "canceled",
  "aborted": true,
  "message": "session execution canceled"
}
```

Canceling an already-terminal job is safe and returns its current status.

---

## `handoff_workspace`

Full workspace inspection: changed files, commits, diff stats, and recorded verification output.

**Parameters:**

| Field | Type | Default | Max |
| --- | --- | --- | --- |
| `session_id` | string | required | — |
| `changed_file_limit` | integer | `100` | `1000` |
| `commit_limit` | integer | `50` | `200` |
| `verification_limit` | integer | `10` | `50` |
| `include_verification_output` | boolean | `false` | — |

**Returns:** a `workspace.Report` with `available`, `mode`, `directory`, `branch`, `base_commit`, `head_commit`, `has_changes`, `changed_files`, `commits`, `diff_stat`, `verification`, and error fields.

Use this when `handoff_review` is too compact.

---

## `handoff_diff`

Bounded Git diff of tracked files versus the session start (or the empty tree for greenfield workspaces).

**Parameters:**

| Field | Type | Default | Max |
| --- | --- | --- | --- |
| `session_id` | string | required | — |
| `max_chars` | integer | `20000` | `100000` |

**Returns:**

```json
{
  "session_id": "ses_01H...",
  "base_commit": "abc123...",
  "head_commit": "def456...",
  "text": "diff --git a/math.js b/math.js\n..."
}
```

Untracked files are listed by `handoff_workspace`, not by `handoff_diff`.

---

## `handoff_verify`

Run explicit executable + argv checks in the session workspace and record the result.

**Parameters:**

| Field | Type | Default | Max |
| --- | --- | --- | --- |
| `session_id` | string | required | — |
| `checks` | array | required | — |
| `timeout_seconds` | integer | `600` | `3600` |

Each check:

```json
{
  "name": "unit-tests",
  "command": "node",
  "args": ["--test", "math.test.js"]
}
```

- `command` is an executable name or absolute path.
- `args` is an argv array.
- Shell syntax (`&&`, pipes, redirects) is **not** interpreted.
- A check passes when its exit code is `0`.

**Returns:**

```json
{
  "session_id": "ses_01H...",
  "passed": true,
  "results": [
    {
      "name": "unit-tests",
      "command": "node",
      "args": ["--test", "math.test.js"],
      "status": "passed",
      "exit_code": 0,
      "output": "✔ ...",
      "duration_ms": 75
    }
  ]
}
```

`passed` is true only when every check passes and at least one check was provided.

---

## `handoff_cleanup`

Remove an executor-owned workspace (worktree or greenfield).

**Parameters:**

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `session_id` | string | required | Session whose workspace should be removed |
| `force` | boolean | `false` | Discard uncommitted changes and commits |

**Returns:**

```json
{
  "removed": true,
  "workspace": {
    "session_id": "ses_01H...",
    "mode": "worktree",
    "branch": "codex-opencode-executor/1a2b3c4d",
    "cleaned_at": "2026-12-03T14:10:00Z"
  }
}
```

Clean workspaces are removed without `force`. Dirty workspaces require `force: true`. Cleanup is idempotent.

---

## `handoff_permission_reply`

Answer the first pending permission request for a session.

**Parameters:**

| Field | Type | Meaning |
| --- | --- | --- |
| `session_id` | string | Session with a pending permission |
| `reply` | string | `once`, `always`, `reject`, or `deny` |
| `message` | string | Optional explanation |
| `directory` | string | Optional project directory |
| `workspace` | string | Optional workspace |

**Returns:** `ok`, raw response data, and refreshed pending permission/question lists.

`allow` and `yes` are normalized to `once`; `deny`/`no` to `reject`.

---

## `handoff_question_reply`

Answer or reject a clarification question.

**Parameters:**

| Field | Type | Meaning |
| --- | --- | --- |
| `session_id` | string | Session with a pending question |
| `answers` | array of arrays | Selected labels per question |
| `reject` | boolean | Reject instead of answering |
| `directory` | string | Optional project directory |
| `workspace` | string | Optional workspace |

**Returns:** `ok`, raw response data, and refreshed pending lists.

> OpenCode v2.4.x does not expose a question endpoint. The connector treats a missing endpoint as "no pending questions" so checks do not fail.

---

## Error handling

MCP tool errors are returned as `isError: true` with a text message. Common categories:

| Message | Cause |
| --- | --- |
| `session_id is required` | Missing required field |
| `session has an active handoff job` | One job per session; wait or cancel |
| `model ... must use provider/model format` | Invalid model selector |
| `create_directory requires workspace management` | Workspace manager unavailable |
| `permission request not found` | The prompt was already answered or expired |
| `opencode health endpoint was not usable` | Server is not reachable |

See [Troubleshooting](troubleshooting.md) for fixes.
