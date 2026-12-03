# Prompt templates

Good worker prompts are specific, bounded, and verifiable. Copy and adapt.

## Implementation

```text
Goal:
  Add `parseDuration(input: string): number` to src/time.ts. It parses
  "1h30m", "45s", and "2d" into milliseconds.

Allowed area:
  src/time.ts
  src/time.test.ts

Do not touch:
  package.json, lockfiles, CI configuration, or other modules.

Acceptance criteria:
  - "1h30m" -> 5400000
  - "45s" -> 45000
  - "2d" -> 172800000
  - Invalid input throws RangeError.
  - Existing tests still pass.

Verification:
  npm test -- time

Finish with:
  - files changed
  - tests run
  - commit hash
  - blockers
```

## Bug fix with reproduction

```text
Goal:
  Fix the crash when the CSV parser receives a row with fewer columns than
  the header.

Reproduction:
  `npm test -- parser` currently fails on "short row" with TypeError.

Allowed area:
  src/csv/parser.ts
  src/csv/parser.test.ts

Acceptance criteria:
  - Short rows throw ValidationError with the row number.
  - Long rows keep the existing behavior.
  - The full parser suite passes.

Verification:
  npm test -- parser

Commit the fix as one commit. Do not change unrelated code.
```

## Read-only diagnosis

```text
Profile: diagnosis

Goal:
  Determine why the nightly build fails on Linux but passes on macOS.

Allowed area:
  Read-only. Do not modify files, Git state, or configuration.

Deliverable:
  - the failing command,
  - the first relevant error,
  - the smallest evidence-backed hypothesis,
  - a proposed fix (do not apply it).
```

## Test expansion

```text
Goal:
  Raise coverage for src/billing/invoice.ts to at least 90% lines without
  changing production behavior.

Allowed area:
  src/billing/invoice.test.ts only.

Acceptance criteria:
  - New tests cover proration, zero-amount invoices, and currency rounding.
  - No production file changes.
  - `npm test -- invoice --coverage` passes.

Verification:
  npm test -- invoice --coverage
```

## Monorepo task

```text
Goal:
  Add a `--json` flag to the `status` command in packages/cli.

Allowed area:
  packages/cli/src/commands/status.ts
  packages/cli/src/commands/status.test.ts
  packages/cli/README.md

Do not touch:
  Other packages, the root lockfile, or release configuration.

Acceptance criteria:
  - `status --json` prints valid JSON with { ok, version, dirty }.
  - Human output is unchanged when the flag is absent.
  - `pnpm --filter cli test` passes.

Verification:
  pnpm --filter cli test
```

## Review-only

```text
Profile: review

Review the current diff against these criteria:
  - Does it preserve the public API?
  - Are error paths covered by tests?
  - Are there any obvious race conditions?
  - Is the commit scoped to the requested files?

Do not modify the repository. Return findings ordered by severity with file
and line references.
```

## Anti-patterns

Avoid prompts like:

```text
Fix the project.
Make it better.
Refactor everything.
Run the tests and fix what fails.
```

They have no boundary, no acceptance criteria, and no way to verify success.
