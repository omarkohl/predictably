# Progress (older entries: jj history)

Next: step 1b.

## Facts for later steps

- Go module: `github.com/omarkohl/predictably`. Remote: `github.com/omarkohl/predictably`.
- Prototypes of the chosen layouts (prediction C, results B): see "Prototypes" in
  docs/dev/requirements.md. The canvas is private; build from the requirements text.
- Go 1.26 via `toolchain go1.26.11` in go.mod; the local Go 1.24 downloads it automatically
  (GOTOOLCHAIN=auto). Docker builder image in 1c must be Go 1.26.
- Dev tools are pinned in `tools/go.mod` (`go tool -modfile=tools/go.mod golangci-lint`). Add
  `tygo` there in 1b (`go get -tool -modfile=tools/go.mod ...`).
- `golangci-lint fmt` runs gofumpt + goimports; no separate gofumpt binary.
- Ports: `app.Clock{Now}`, `app.Random{Bytes(n)}`, `app.Store{Ping}`. Real: `internal/system`;
  fakes: `internal/fake` (`NewClock`, `Advance`, `NewRandom(seed)`). Clock/Random are not wired
  into `app.New` yet (the `unused` linter rejects unread fields); wire them in the first step that
  needs them (step 2 tokens, step 3 timestamps/codes).
- Integration tests: `storetest.New(t)` gives a fresh migrated SQLite file; see
  `internal/httpapi/env_test.go` for building the handler.
- Migrations: `internal/store/migrations/NNNN_name.sql`, numbered without gaps, versions in
  `PRAGMA user_version`. `0001_init.sql` is empty; step 3 may replace it (no release yet).
- `make precommit` = format lint typecheck test for now; 1b adds generate-check and test-e2e,
  1c adds the coverage threshold (80 %).

## Questions (owner)

- Go 1.26 instead of the installed 1.24: 1.24 is out of support and current deps (modernc sqlite,
  golangci-lint) need ≥ 1.25/1.26.
- revive's doc-comment rules are off (golangci `comments` exclusion preset), matching AGENTS.md
  "default to zero comments".
- The randomness ban is a `depguard` import rule (forbidigo missed `math/rand/v2`); it applies in
  `cmd/` too, only `internal/system/` is exempt.
- SQLite uses a single connection (WAL, foreign keys, busy timeout, immediate transactions).
- Defaults: `PORT=8080`, `DATA_DIR=data` (relative); the image in 1c should set `DATA_DIR=/data`.
  An empty `ADMIN_PASSWORD` counts as missing; no minimum length.

## Not done, not fixed

None yet.
