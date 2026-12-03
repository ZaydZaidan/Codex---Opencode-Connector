# Codex orchestrator rules
#
# Copy this section into ~/.codex/AGENTS.md or a project AGENTS.md.
# Adjust model names to match your OpenCode catalogue.

## Delegation to OpenCode workers

- I am the orchestrator. The worker is OpenCode through the MCP server
  `codex-opencode-executor`.
- Before `handoff_create_session` or `handoff_execute`, choose the worker model:
  - Run `~/.codex/scripts/worker-model.sh` and pass its output as `model`.
  - Peak DeepSeek Go (Mon–Fri 01:00–04:00 and 06:00–10:00 UTC):
    `opencode/deepseek-v4.1-flash-free`.
  - Off-peak and weekends: `opencode-go/deepseek-v4.1-flash`.
- Delegate mechanical, well-defined work: implementation, tests, small
  refactors.
- Keep architecture, review, integration, and cross-module changes in Codex.
- Every delegated task must include:
  - a clear goal,
  - the files or areas the worker may touch,
  - acceptance criteria,
  - an explicit verification command.
- Start with at most 2–3 parallel workers.
- Accept a worker result only when `handoff_verify` passes and I have read the
  diff.
- Never auto-merge. Run `handoff_cleanup` only after the result is integrated.
- If a worker fails twice on the same task, take over or split the task.
- If a worker is waiting on a permission or question, use `handoff_check`, then
  `handoff_permission_reply` or `handoff_question_reply`.
