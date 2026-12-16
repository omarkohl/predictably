# Engineering principles

How we build Predictably, with humans and AI agents. Adapted from general
principles to this project: a small Go + React app, one container, SQLite.

> **Move every rule out of people's heads into a check the machine runs, and
> make the failure message explain the fix.**

Keep the tooling in proportion: this is a small app. Each check must catch a
real class of errors. If a check costs more than the errors it catches, drop
it. The "Not adopted" section lists what we dropped and why.

| #   | Principle                          | In this project                                                         |
| --- | ---------------------------------- | ----------------------------------------------------------------------- |
| 1   | One command, everywhere            | `Makefile`; `make precommit` is the gate; CI calls the same targets.    |
| 2   | Make wrong code fail to build      | Strict Go and TS linting, formatters, generated TS types from Go.       |
| 3   | Layers, checked by the build       | `domain` → `app` → adapters; `depguard` and `dependency-cruiser`.       |
| 4   | Test behaviour                     | Go HTTP integration tests on real SQLite; few Playwright tests; TDD.    |
| 5   | Determinism                        | Clock and randomness injected; lint bans direct calls.                  |
| 6   | Dependencies, security, releases   | Dependabot daily, grouped, cooldown; vuln scans; tagged image releases. |
| 7   | Small coherent commits             | `jj`, conventional commits, never push without permission.              |
| 8   | Docs with the code                 | `docs/dev/`, ADRs, `AGENTS.md` as index, user-facing changelog.         |
| 9   | Instructions agents follow         | Hard limits, real examples, named failure modes.                        |

---

## 1. One command, everywhere

- A `Makefile` holds every routine task: `install`, `dev`, `build`, `format`,
  `format-check`, `lint`, `typecheck`, `generate`, `generate-check`, `test`,
  `test-e2e`, `docker`.
- Gate:

  ```make
  precommit: format lint typecheck generate-check test test-e2e
  ```

- CI runs the same targets, one job per check. Installs use lockfiles only
  (`npm ci`, `go mod download` with `go.sum`).
- Targets declare their prerequisites, so a fresh clone can run any target.
- `make dev` starts the Go server and the Vite dev server with seed data (one
  session in each state).
- Document how to run one test: `go test ./internal/app -run TestReveal`,
  `npx vitest run src/domain/sliders.test.ts -t "normalize"`,
  `npx playwright test e2e/predict.spec.ts:12`.
- `PORT` and `DATA_DIR` are configurable, so parallel checkouts (agent
  worktrees) do not collide.

## 2. Make wrong code fail to build

### Go

- `gofumpt` for formatting, checked in CI.
- `golangci-lint` with a broad explicit set of linters (at least `govet`,
  `staticcheck`, `errcheck`, `gosec`, `revive`, `errorlint`, `wrapcheck`,
  `exhaustive`, `forbidigo`, `depguard`, `sqlclosecheck`, `bodyclose`,
  `contextcheck`, `nilerr`). All findings are errors.

### TypeScript

- `tsconfig`: `strict`, `noUncheckedIndexedAccess`,
  `exactOptionalPropertyTypes`, `noImplicitOverride`,
  `noFallthroughCasesInSwitch`.
- ESLint with `typescript-eslint` `strictTypeChecked` and
  `stylisticTypeChecked`, `eslint-plugin-react-hooks`, `jsx-a11y`. All rules
  are errors.
- Prettier with the Tailwind class-sorting plugin, checked in CI.

### Project conventions as rules

- A custom rule is a selector or pattern plus a message that says what to do
  instead, and which ADR explains why. Example (`forbidigo`):

  ```yaml
  forbidigo:
    forbid:
      - pattern: ^time\.Now$
        msg: "Use the injected clock (app.Clock). See ADR 0002."
  ```

- Exempt a line, not a file, and give a reason
  (`//nolint:forbidigo // reason`, `// eslint-disable-next-line rule -- reason`).
  `nolintlint` enforces the reason.
- Check that each new rule fails on a violating file before you trust it.

### Generated artifacts

- The API types are defined once, as Go structs. TypeScript types are generated
  from them (for example with `tygo`) and committed. `make generate-check`
  regenerates and fails on a diff. This catches client/server drift, the most
  likely bug between two languages.
- Markdown links are validated in CI (for example with `lychee`).

## 3. Layers, checked by the build

Dependencies point inward only:

```
internal/httpapi, internal/store, web/   (adapters)
   └─> internal/app                       (use cases, ports)
          └─> internal/domain             (pure rules)
```

- **`internal/domain`**: session states and allowed transitions, lock rules,
  scoring (Brier, ranking, "most predictable"), validation. No I/O, no clock,
  no randomness, no SQL, no HTTP.
- **`internal/app`**: one function per user intention (`LockAnswer`,
  `SavePredictionDraft`, `RevealSession`, …). Takes the actor and `now` as
  inputs. Uses ports (`Store`, `Clock`, `Random`) as interfaces. Runs its
  writes in one transaction.
- **Adapters**: `internal/store` (SQLite), `internal/httpapi` (JSON handlers,
  auth cookies), `cmd/predictably` (composition root: wires adapters,
  reads env).
- **Frontend**: `web/src/domain/` is pure (slider math, display helpers).
  Components and API calls are outside it.
- Authorization (admin vs. participant, claimed name, session state) lives in
  `app`, so one rule serves every handler.

Checks:

| Rule                     | Tool                  | Forbids                                                 |
| ------------------------ | --------------------- | ------------------------------------------------------- |
| domain-stays-pure        | `depguard`            | `internal/domain` importing `app`, `store`, `httpapi`, `database/sql`, `net/http` |
| app-uses-ports           | `depguard`            | `internal/app` importing `store`, `httpapi`, `database/sql`, `net/http` |
| web-domain-stays-pure    | `dependency-cruiser`  | `web/src/domain` importing React, components, or API code |
| no-circular (web)        | `dependency-cruiser`  | import cycles (Go forbids them already)                 |

**Invariant test:** a Go test enumerates all registered routes and fails if an
`/api/admin/*` route accepts a request without the admin cookie.

## 4. Test behaviour

| Tier            | Share    | Scope                                                                                         |
| --------------- | -------- | --------------------------------------------------------------------------------------------- |
| **Integration** | the bulk | Go tests through the HTTP handlers (`httptest`) against a real SQLite file per test.          |
| **Unit**        | some     | Scoring in `internal/domain`; slider math in `web/src/domain` (use the acceptance examples of [PREDICTION-SLIDERS.md](PREDICTION-SLIDERS.md) section 5). |
| **E2E**         | few      | Playwright: participant answers and predicts; admin creates, ends, reveals; beamer view.      |

- Each integration test gets a fresh, migrated SQLite file in `t.TempDir()`.
  Run migrations once into a template file and copy it, if the suite gets slow.
- Assert through the API read endpoints first, raw rows last.
- E2E tests act like a user: semantic locators (role, label, text), no CSS
  selectors, no URLs built from internal IDs. Use a phone viewport, because the
  app is mobile-first. One test uses two browser contexts (two participants).
- Bad tests: tests that break on an internal rename, assert call counts, or
  reach into private fields. Rewrite or delete them.
- Factories build minimal valid sessions; tests override only what they need.
- Coverage thresholds in CI: Go and frontend domain code, start at 80 % lines.
  Raise them, never lower them.
- **Test what you ship:** before each release, CI runs the E2E suite against
  the built Docker image.
- **Upgrade test** (from the first release on): store a seeded database file
  per release; a test migrates each one to the current schema and reads it.

### TDD (mandatory for agents)

1. Write the failing test.
2. Run it and confirm the failure output.
3. Implement the minimum to pass.
4. Run again; confirm green.
5. Refactor without changing the test.

Exceptions: pure styling changes; refactors that are already covered. Write no
tests for layout or spacing.

## 5. Determinism

- Time (`Clock`) and randomness (`Random`: short codes, cookie tokens,
  prediction order) enter at the composition root and are passed down.
- `depguard` bans importing `math/rand` and `crypto/rand` outside
  `internal/system/`; `forbidigo` bans `time.Now`/`Since`/`Until` and
  `os.Getenv`/`LookupEnv`/`Environ` outside `cmd/` and `internal/system/`. ESLint bans
  `Date.now()`, `new Date()` without arguments, and `Math.random()` in
  `web/src/domain`.
- The random prediction order is derived from a stored per-participant seed,
  so it is stable across reloads and testable.
- Few moving parts: one binary, one SQLite file, polling instead of
  WebSockets.

## 6. Dependencies, security, releases

- Dependabot for `gomod`, `npm`, `docker`, `github-actions`: daily, grouped
  into one PR per ecosystem, 7-day cooldown.
- Each ignored or pinned version has a comment with the blocking issue.
- GitHub Actions are pinned to commit SHAs (Dependabot updates them).
  Workflows use least-privilege `permissions:`.
- CI runs `govulncheck` and `npm audit --audit-level=high`. Enable Dependabot
  security updates and secret scanning in the repository settings.
- Releases: a `vX.Y.Z` tag builds a multi-arch image (`linux/amd64`,
  `linux/arm64`) and pushes it to GHCR, with a GitHub release that contains
  the changelog section.
- The image runs as a non-root user on a minimal base (for example
  distroless).

## 7. Small coherent commits

- Use `jj`. One commit = one coherent change, end-to-end for the user (schema,
  API, and UI of one feature together). Each commit passes `make precommit`.
- Conventional commits; subject ≤ 72 characters; the body explains **why**.
- Issue footer when an issue exists: `fixes #12` or `issue #12`.
- Self-review the diff before you ask for review.
- **Never push without explicit permission**, each time.
- `jj` gotchas for agents: always pass `-m` (no editor), use `--git` for a
  familiar diff format.

## 8. Docs with the code

- Developer docs are in `docs/dev/`. Change them in the same commit as the
  code.
- ADRs in `docs/adr/NNNN-title.md`: status, date, context, decision,
  consequences. Never delete; supersede. Lint messages link to them. First
  ADRs: tech stack, injected clock, polling instead of push, scoring rules.
- `AGENTS.md` is an index: the rules agents break most, in short form, plus
  links to this file and the requirements. `CLAUDE.md` links to `AGENTS.md`.
- Record a gotcha where it bites, after it happens twice.
- `CHANGELOG.md` for admins who run the app: one bullet per change, issue
  reference, at most one line each.

## 9. Instructions agents follow

- Hard limits, not adjectives: "at most one comment per ~50 lines of new
  code, two lines each. These are limits, not targets. No comment is a normal
  outcome."
- Name the failure modes and forbid them: comments that narrate code, doc
  comments that repeat the signature, E2E tests that build URLs, changelog
  entries that tell a story.
- Show bad and good examples from this codebase, with a one-line reason.
- The rules override consistency with surrounding code.
- When a rule can be a lint check, make it one and shorten the prose.

## Not adopted

| Original idea                                  | Why not here                                                                   |
| ---------------------------------------------- | ------------------------------------------------------------------------------ |
| OpenAPI schema and generated client            | Generated TS types from Go structs give the same safety with much less tooling. |
| Use-case catalogue with IDs enforced by build  | Too much process for about 20 use cases. The requirements doc is the catalogue. |
| One public entry file per module, package isolation, monorepo | Go `internal/` packages already give this.                     |
| Architecture diagrams as code                  | Three layers; the table in §3 is sufficient.                                   |
| Fake clock on a deployed demo instance         | No time-dependent behaviour (no deadlines or schedules).                       |
| Time zone rules for the domain                 | The app shows almost no times; the browser shows local time.                   |
| Background-job testing rules                   | There are no background jobs.                                                  |

## Checklist

- [x] `Makefile` with all targets and `precommit`; how to run one test documented
- [x] `gofumpt`, `golangci-lint` (strict, `forbidigo`, `depguard`, `nolintlint`)
- [x] `tsconfig` strict flags; ESLint `strictTypeChecked`; Prettier + Tailwind plugin
- [x] Generated TS types from Go, checked by `generate-check`
- [x] Layer rules verified to fail on a violation; admin-route invariant test
- [x] Integration tests on real SQLite; slider and scoring unit tests; few Playwright tests
- [x] Coverage thresholds; E2E against the Docker image before release
- [x] Injected `Clock` and `Random` with lint bans on direct access
- [x] Dependabot (4 ecosystems, daily, grouped, cooldown); SHA-pinned actions; vuln scans
- [ ] Tagged multi-arch releases to GHCR; non-root minimal image
- [x] `AGENTS.md`, `docs/adr/`, `CHANGELOG.md`, link check in CI
