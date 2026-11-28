# Project Instructions

## Project Overview

Predictably: a web app for meetups. Participants answer single-choice questions on their phone,
predict the answers of the others with probabilities, and see Brier scores after the reveal. Go
backend, React + Vite + TypeScript + Tailwind frontend, SQLite, one Docker container.

Read before you work:

- [docs/dev/requirements.md](docs/dev/requirements.md): what to build. It is authoritative.
- [docs/dev/engineering-principles.md](docs/dev/engineering-principles.md): layers, checks, tests,
  releases.
- [docs/dev/PREDICTION-SLIDERS.md](docs/dev/PREDICTION-SLIDERS.md): slider behaviour.
- `docs/adr/`: decisions. Do not re-open a decision an ADR settles; propose a superseding ADR.

## Key Considerations

1. **Mobile first**: every participant and admin screen must work at 390 px width.
2. **Session state rules**: Draft → Open → Ended → Revealed decide what each actor can do. Enforce
   them in `internal/app`, never only in the UI.
3. **No data before the reveal**: participants never get other people's answers or predictions
   from the API before the session is Revealed. The admin gets them only on explicit request.
4. **Determinism**: no `time.Now`, `rand`, `os.Getenv`, `Date.now()` or `Math.random()` in business
   code; use the injected `Clock` and `Random`.
5. **E2E tests imitate real users**: click visible elements and follow links; never construct URLs
   with internal IDs, extract IDs from URLs, or replay raw API payloads. Use semantic locators
   (`getByRole`, `getByLabel`, `getByText`), not CSS selectors. Use a phone viewport.

## Changelog

Update `CHANGELOG.md` under `[Unreleased]` for any user-facing change. The audience is people who
run the app and host meetups, so keep it non-technical.

**Format**:
`- **Bold lead phrase** ([#123](https://github.com/omarkohl/predictably/issues/123)): what changed, and — only where it isn't obvious — what was wrong before.`

**Hard limits** — limits, not targets:

- One bullet per change. **Two lines of prose, ~40 words, maximum.** No sub-bullets.
- Reference the GitHub issue where one exists, taken from the commit's `fixes #123` / `issue #123`
  footer. No issue, no reference.
- Several commits that together deliver one feature get **one** bullet.
- `Internal` lists only release highlights: roughly 3 per release, one line each. Test fixes,
  refactors, dependency bumps and lint config get **no entry at all**. If unsure, it doesn't
  qualify.

**Never in the changelog**: rationale, implementation details, file/function/library names (outside
`Internal`), edge cases, the story of a bug, future plans. Those go in the commit message, an ADR or
`docs/dev/`.

```
Bad  - **Predictions survive a reload**: when a phone went to sleep or the page was
       reloaded, the sliders reset to the uniform default because drafts were held in
       React state only. Drafts are now saved to the server one second after the last
       change and restored on load, using the touched flags.
Good - **Predictions survive a reload** ([#12](https://github.com/omarkohl/predictably/issues/12)):
       unsaved predictions used to reset when a phone went to sleep.
```

## Documentation

- Developer docs, ADRs and requirements live in `docs/dev/` and `docs/adr/`. Change them in the
  same commit as the code they describe.
- If an implementation detail contradicts the requirements, stop and ask; do not silently change
  either.

## Version Control

- Use `jj` (jujutsu), never plain `git` for commits.
- Pre-commit: `make precommit` (format, lint, typecheck, generate-check, tests, E2E).
- Commit messages: conventional prefix, subject ≤ 72 chars, body wrapped at 80, body explains
  **why**.
- Work on a GitHub issue ends with a footer naming it: `fixes #123` when the commit fully resolves
  the issue, `issue #123` when it is only part of the work.
- NEVER push to a remote server unless explicitly told to do so, in which case it's a one-time ask,
  not a general permission. This also applies to any kind of agent.

### Squashing

`jj squash` opens an interactive editor when both source and destination have a message, which
breaks non-interactive shells. Always pass either `-m "message"` or `--use-destination-message`.

### Splitting commits

Don't use `jj split` (interactive). Instead:

- **Uncommitted changes**: `jj commit -m "message" -- <path>` once per group of paths.
- **Already-committed commit**: insert an empty commit after it, then squash paths into it:

```
jj new -A <commit>
jj squash --from <commit> --to @ -m "message" -- <path>
```

## Testing

- Run tests through `make` targets (`make test`, `make test-e2e`), not the tools directly, unless
  you run a single test:
  - Go: `go test ./internal/app -run TestRevealSession`
  - Frontend unit: `npx vitest run src/domain/sliders.test.ts -t "normalize"`
  - E2E: `npx playwright test e2e/predict.spec.ts:12` or `-g "locks predictions"`
- Test strategy: [engineering-principles.md §4](docs/dev/engineering-principles.md#4-test-behaviour).

### Mandatory TDD for agents

Follow red → green → refactor strictly. **No skipping steps.**

1. Write the failing test for the behaviour from the requirements.
2. Run it and **confirm the failure output**.
3. Implement the minimum code to pass.
4. Run again and confirm green.
5. Refactor without touching the test.

Exceptions (be very conservative): pure UI/styling-only changes; refactors where existing tests
already give full coverage. For those, **don't write a test at all** — no E2E test asserting
layout, spacing or which elements are on the page.

## Coding Guidelines

### Comments

Comment the WHY, not the WHAT.

**Default to zero.** Most changes should add no comments at all. Adding none is a normal, correct
outcome — not a gap to fill. Never add a comment because a function is long, because you touched
the file, or to summarise what you just wrote.

**Hard limits** — limits, not targets:

- **At most one comment per ~50 lines of new code**, and **two lines each, maximum**. Over either
  limit, delete the weakest.
- **Never narrate the blocks of a function** (`// validate input`, `// save to db`,
  `// call the API`).
- **No doc comments that restate the signature.** Go and TypeScript types are the documentation.
  Exception: a Go doc comment on an exported identifier, if `revive` requires it, is one line.
- **No section banners**, commented-out code, or notes about the change (`// now also handles X`) —
  that goes in the commit message.
- **No comment that duplicates a value or behaviour defined elsewhere** — it goes stale silently.

**The delete test**: cover the comment and read the code under it. If the code tells you the same
thing, delete the comment. Apply this before you finish and again before committing.

Good — says something the code cannot:

```go
// Missing predictions count as uniform, so stopping early moves a score to the
// reference line instead of improving it (requirements: Scoring).
```

This rule **overrides consistency with surrounding code**. Replace these examples with real ones
from this codebase once it exists.

## Autonomous runs

Applies only while `.claude/run/PLAN.md` exists. A hook prints it and `.claude/run/PROGRESS.md` at
session start and after compaction; those files, not the conversation, are the state of the run.

- Do one PLAN.md step at a time in an `implementer` subagent. Keep the same one for the next step
  (`SendMessage`), with the step and the PROGRESS.md entries it needs. Start a fresh one only when
  its context is at or above 200k tokens at the end of a step, as the Agent result's usage shows; a
  fresh one shares no memory with you.
- After every step, run a fresh `reviewer` subagent on its commit. It changes nothing. Pass its
  report verbatim to the implementer, which evaluates each finding critically, fixes those it
  accepts, amends the commit, and gives a reason for each finding it rejects.
- Delegate searches that read more than a few files to the `Explore` agent. Do not read large files,
  logs or full test output in the main session.
- Keep history linear: one chain of commits, no side branches or stray heads. Never `jj new` off an
  older commit to work in parallel and never leave a divergent or abandoned head.
- Run `make precommit` before review and again after the review findings are incorporated. A step
  is done when it passes. If a check cannot run in the environment, say so in PROGRESS.md and in
  the commit message; never skip it silently.
- Never ignore or skip a failing or flaky test. A failure the current commit caused is fixed in that
  commit (squash). A failure from an older commit is fixed in its own separate commit.
- One commit per step. If a step is too big for one coherent commit, split it in PLAN.md first. In
  the step's own commit, replace the finished step in PLAN.md with a one-line summary and update
  PROGRESS.md (decisions, problems, next step).
- Keep both files small. Keep a PROGRESS.md entry only if a later step needs it.
- Only push if explicitly instructed. If pushing, push every commit as its own stacked PR: bookmark
  `<session branch>-NN` (01, 02, …) holding exactly that commit on top of the one before it. The
  first PR's base is `main` unless the commit below has an open PR. PR title and body are the
  commit message. Never push to `main`. Never rewrite a pushed commit; a fix to it is a new step.
- Blocked, or facing a decision the requirements, plan and ADRs do not settle: record it under
  "Questions" in PROGRESS.md, then continue with a step that does not depend on it.
- When no step is left: read the next steps named at the bottom of PLAN.md. If there are any, write
  a new PLAN.md from them and recreate PROGRESS.md, carrying over only open Questions and facts the
  new plan needs. Do this in one commit, then continue. If there are none, delete `.claude/run/` in
  a last commit and stop.
