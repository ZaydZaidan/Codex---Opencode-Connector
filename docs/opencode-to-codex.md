# Accessing Codex from OpenCode (the reverse direction)

This connector implements one direction: **Codex → OpenCode** (Codex calls the
`handoff_*` MCP tools and OpenCode workers do the typing). This page documents
the other direction — **OpenCode → Codex**: how an OpenCode agent reaches a
Codex model, which paths work, and where the limitations are.

Key point up front: the reverse direction needs **no connector component**.
OpenCode reaches Codex by invoking the Codex CLI directly (locally or over
SSH). There is no `handoff_*` tool for it, and this project's binary is not
involved.

Facts below were verified live on **2026-12-10** in the author's setup:
hub host has no `codex` binary and no `~/.codex`; catalog searches for
`codex`, `sol`, and `gpt-6.2` in that hub's OpenCode all return 0 models;
the Legion laptop has `codex-cli 0.166.0`, `Logged in using ChatGPT`, and
this executor registered in `~/.codex/config.toml`.

## The three ways OpenCode reaches a Codex model

### 1. Codex CLI on the same machine (`codex exec`)

If Codex CLI is installed and logged in where OpenCode runs, an OpenCode
agent can delegate through its shell/terminal tools:

```bash
# One-shot review (read-only)
codex exec --sandbox read-only "Review this change and list defects with file:line"

# One-shot build (auto-approves edits inside the workspace)
codex exec --sandbox workspace-write "Implement X, run the tests, commit"

# Long task: run in the background and poll its session/log instead of blocking
codex exec --sandbox workspace-write "<task>"
```

Prerequisites and mechanics:

- **Git repository required.** Codex refuses to run outside a (trusted) git
  directory. For scratch work: `mktemp -d && git init` first, or pass
  `--skip-git-repo-check` when the workdir is deliberate.
- **Interactive TUI needs a PTY**; `codex exec` is the non-interactive mode
  that runs to completion and exits — prefer it for agent delegation.
- **Auth is Codex CLI's own**: a ChatGPT OAuth session under `~/.codex/`
  (from `codex login`) or `OPENAI_API_KEY`. Do not treat a missing
  `OPENAI_API_KEY` alone as proof that auth is missing — the OAuth session
  may exist. `codex login status` is the truth.
- **Parallel is fine**: several `codex exec` processes can run at once
  (e.g. batch PR reviews, worktree-per-issue fixes).

### 2. Codex CLI on another machine, over SSH (proven pattern)

When the OpenCode host has no Codex CLI (or its catalog lacks the model you
need), call Codex where it is installed. Proven shape (hub → Legion laptop):

```bash
ssh zayd@100.115.76.43 'bash -lc "codex exec \
  -c \"mcp_servers={}\" \
  --skip-git-repo-check \
  -C <absolute-repo-path> \
  --sandbox read-only \
  --model gpt-6.2-sol \
  -c model_reasoning_effort=\"xhigh\" \
  \"<structured prompt>\""'
```

Flag notes, all learned the hard way:

- `bash -lc` (login shell) — required: `codex` often lives in
  `~/.local/bin`, which is **not** on a non-login SSH shell's PATH
  (`ssh … 'which codex'` fails). Absolute path `~/.local/bin/codex` works too.
- `-c "mcp_servers={}"` — **always** for unattended `codex exec` reviews.
  MCP servers configured in Codex (observed: a Figma MCP whose transport
  error kills long runs) can abort the whole exec. Disabling them inline
  costs nothing for a prompt-only review.
- `--skip-git-repo-check` — required when `-C` points outside a trusted
  directory; without it exec aborts with
  `Not inside a trusted directory and --skip-git-repo-check was not specified`.
- `-C <dir>` — point it at the repo under review so Codex reads real files.
- `--sandbox read-only` — reviewers review; they do not write. Drop it only
  when Codex is explicitly asked to implement, and then prefer
  `--sandbox workspace-write`.
- Pin `--model …` and `-c model_reasoning_effort=…` explicitly; do not rely
  on the remote `~/.codex/config.toml` alone.

### 3. Native Codex-family models in OpenCode's own catalog

Some OpenCode installations *do* list OpenAI/Codex-family models (depending
on authenticated providers), and those can be used directly for subagents.
**Verify before relying on it**: search the local catalog first
(`opencode models`, or ask the host for its model list). If the search comes
back empty, spawning a subagent on that model ID will simply fail — route
through path 1 or 2 instead.

Honesty rule: a similarly named model on another provider is a *different*
model. Never label it as the Codex model you wanted (e.g. a hosted
`gpt-6-luna` is not `gpt-6.2-sol`, whatever the variant name says). Report
the model that actually ran.

## Limitations

### Catalog ≠ CLI availability

OpenCode provider catalogs and the Codex CLI login are different systems
with different model lists. "The model exists" in one surface says nothing
about the other. In the verified setup above, `gpt-6.2-sol` exists only via
Codex CLI (ChatGPT login) on the laptop — it is unreachable from hub
subagent spawns, and no amount of OpenCode provider config changes that.

### Separate auth stores

OpenCode provider credentials and Codex CLI credentials do not transfer
automatically in either direction. Codex CLI needs its own login
(`~/.codex/auth.json` via `codex login`, or `OPENAI_API_KEY`); OpenCode
keeps provider keys in its own store. Plan for two logins on any machine
that runs both.

### Sandbox file access can fail silently (bubblewrap / userns)

The most dangerous failure mode: the exec run *succeeds* and answers
confidently, but its sandbox never actually read your files.

- On Ubuntu 24.04, `kernel.apparmor_restrict_unprivileged_userns=1` blocks
  unprivileged user-namespace creation, so bubblewrap setup fails
  (`bwrap: setting up uid map: Permission denied`). The run may still
  produce a verdict from prompt context + web sources alone.
- Service/gateway contexts (no interactive login shell) can hit the same
  class of errors (`Failed RTM_NEWADDR: Operation not permitted`).

Mitigations, in preference order:

1. **Disposable-copy review (proven).** Copy only the review files to a
   scratch dir (e.g. `/tmp/opencode/supervisor_copy/`), record
   `sha256sum $(find . -type f) > manifest.sha256`, then run
   `codex exec --sandbox danger-full-access -C /tmp/opencode/supervisor_copy`
   with a read-only-by-instruction prompt demanding file:line evidence.
   Afterwards `sha256sum -c manifest.sha256` must be all-OK — that is the
   proof nothing was modified. Containment comes from the copy + manifest,
   not from trust.
2. Paste the relevant excerpts/diffs into the prompt — and label the result
   a *provisional* verdict, because Codex did not read the files itself.
3. Fix the host (CTO/admin decision, system-wide tradeoff): allowlist
   `bwrap` in AppArmor or relax the userns sysctl. Never do this silently.

Always check whether the answer states it actually read the files before
citing it as file verification. The bubblewrap warning alone does not mean
failure — judge by whether file evidence (paths, line numbers, quotes from
the actual files) is present.

### MCP servers configured for Codex can break `codex exec`

Beyond the kill-switch above (`-c "mcp_servers={}"`): some MCP startup noise
is non-fatal (skill frontmatter load errors, MCP `AuthRequired` worker-quit
messages, bubblewrap warnings). Judge an exec by its session header
(`model: …`, `reasoning effort: …`, `session id: …`) plus the final message,
not by stderr noise.

### Cost and quota are real

- Codex on a ChatGPT plan meters a **fixed 5-hour bucket plus a weekly
  bucket**; the weekly bucket is the hard ceiling. Read the truth via the
  app-server instead of guessing:

  ```bash
  echo '{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"clientInfo":{"name":"p","version":"0"}}}' \
    | (cat; echo '{"jsonrpc":"2.0","id":1,"method":"account/rateLimits/read","params":{}}') \
    | codex app-server
  ```

  `result.rateLimits.primary` = 5h bucket, `secondary` = weekly. A live
  bucket has a pinned `resetsAt`; an idle account's projection slides.
- Even a one-line connectivity ping consumed **~20,887 tokens** (context /
  AGENTS / skills loading on the Codex host); a real xhigh file review cost
  **64,259 tokens** and several minutes. Batch every question for a round
  into **one** `codex exec`, keep prompts structured, give generous
  timeouts, and run long reviews in the background instead of duplicating
  them.
- If both the primary route and any fallback are quota-exhausted, **pause
  and report** — never silently substitute a different model and claim
  equivalence.

### Provenance: prove which model actually ran

Before reporting "Codex decided X", confirm the exec header shows the
intended `model:` and `reasoning effort:` and quote the `session id:` when
provenance matters. This applies equally to path 3: name the exact
provider/model that produced any subagent result.

## Verified facts (author's setup, 2026-12-10)

| Surface | Fact |
| --- | --- |
| Hub host | No `codex` binary, no `~/.codex`; OpenCode catalog search `codex` / `sol` / `gpt-6.2` → 0 models |
| Legion laptop | `codex-cli 0.166.0`; `codex login status` → `Logged in using ChatGPT` |
| Legion Codex config | `[mcp_servers.codex-opencode-executor]` → `~/.local/bin/codex-opencode-executor` (this project), `startup_timeout_sec = 20`, `tool_timeout_sec = 900`; defaults `build` agent + `opencode-go/deepseek-v4.1-flash` |
| Working reverse route | Hub OpenCode → SSH `bash -lc` → `codex exec -c "mcp_servers={}" --model gpt-6.2-sol -c model_reasoning_effort="xhigh"` (header-verified in-session) |
