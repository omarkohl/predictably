# 0001. Tech stack

- Status: accepted
- Date: 2026-11-28

## Context

Predictably is a small app for one meetup at a time: 5–30 phones, one admin,
one beamer. It must be easy to self-host, and it is built mostly by AI agents,
so the stack should catch as many errors as possible at build time.

## Decision

- **Backend:** Go (current supported release, pinned with the `toolchain`
  directive in `go.mod`), standard library `net/http` routing, one binary that
  embeds the frontend build.
- **Storage:** SQLite in one file under `DATA_DIR`, through the pure-Go driver
  `modernc.org/sqlite`, so the binary and image need no CGO. Schema changes are
  numbered SQL files in `internal/store/migrations`, embedded in the binary and
  applied at start-up; `PRAGMA user_version` records the applied number.
- **Frontend:** React, Vite, TypeScript (strict), Tailwind CSS, `decimal.js`
  for probabilities.
- **Layers:** `internal/domain` (pure rules) ← `internal/app` (use cases,
  ports) ← adapters (`internal/store`, `internal/httpapi`, `internal/system`,
  `cmd/predictably`). `depguard` and `dependency-cruiser` enforce the
  direction.
- **Tooling:** dev tools such as `golangci-lint` are pinned in the separate
  module `tools/go.mod` and run with `go tool -modfile=tools/go.mod`, so their
  dependencies stay out of the app's module and a fresh clone needs only Go.
- **Deployment:** one Docker container; configuration through `PORT`,
  `DATA_DIR` and `ADMIN_PASSWORD`. TLS is the reverse proxy's job.

## Consequences

- One process and one file to back up; no database server.
- SQLite has a single writer. The store uses one connection, which serialises
  all access; this is enough for the expected load and avoids `SQLITE_BUSY`.
- A database written by a newer release is refused at start-up instead of
  being used with an unknown schema.
