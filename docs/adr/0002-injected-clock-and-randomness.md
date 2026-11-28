# 0002. Injected clock, randomness and configuration

- Status: accepted
- Date: 2026-11-28

## Context

Short codes, cookie tokens and the per-predictor prediction order are random;
timestamps decide the order of sessions. Code that reads the clock, a random
source or the environment directly gives tests that are flaky or cannot check
exact values.

## Decision

- `internal/app` declares the ports `Clock` (`Now`) and `Random` (`Bytes`).
- `internal/system` implements them with the real clock (UTC) and
  `crypto/rand`. `internal/fake` implements them deterministically for tests
  and dev seed data: a settable clock and a seeded generator.
- `cmd/predictably` is the composition root: it reads the environment, creates
  the real implementations and passes them down.
- Lint enforces it:
  - `forbidigo` bans `time.Now`, `time.Since`, `time.Until` and
    `os.Getenv`/`LookupEnv`/`Environ` outside `cmd/` and `internal/system/`.
  - `depguard` bans importing `math/rand`, `math/rand/v2` and `crypto/rand`
    outside `internal/system/`.
  - ESLint bans `Date.now()`, `new Date()` without arguments and
    `Math.random()` in `web/src/domain`.
- An exception is one line with `//nolint:<linter> // reason`; `nolintlint`
  rejects it without a reason.

## Consequences

- Tests set the time and the random sequence and can assert exact codes,
  tokens and orders.
- Values derived from randomness that must be stable (the prediction order)
  are stored as a seed, not recomputed from fresh randomness.
