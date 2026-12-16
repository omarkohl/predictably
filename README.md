# Predictably

How well can you predict your friends?

Predictably is a small web app for meetups. Participants answer a question on
their phone, for example [Newcomb's paradox](https://en.wikipedia.org/wiki/Newcomb%27s_paradox)
("one box or two boxes?"). Then they predict, with probabilities, how each
other participant answered. After the reveal, everyone sees all answers, all
predictions, and a ranking by
[Brier score](https://en.wikipedia.org/wiki/Brier_score).

> Status: in development. Not usable yet.

## Features

- Admin creates sessions with one or more single-choice questions and a list of
  names.
- Participants join with one shared link, QR code, or short code. No accounts.
- Probability sliders that auto-distribute the rest to 100%.
- Live admin overview of who is done, with values hidden by default, so the
  admin can participate too.
- Beamer view for the room: QR code before, results after the reveal.
- Mobile-first.
- One Docker container with SQLite.

## Run with Docker

```sh
docker run -d --name predictably --restart unless-stopped \
  -p 8080:8080 \
  -e ADMIN_PASSWORD='choose-a-password' \
  -v predictably-data:/data \
  ghcr.io/omarkohl/predictably:latest
```

Then open <http://localhost:8080>. All data is in one SQLite file in the
`predictably-data` volume. Put the app behind a reverse proxy for HTTPS.

| Variable         | Default | Meaning                                       |
| ---------------- | ------- | --------------------------------------------- |
| `ADMIN_PASSWORD` | none    | Password for the admin login. Required.       |
| `PORT`           | `8080`  | Port the app listens on inside the container. |
| `DATA_DIR`       | `/data` | Directory of the database file.               |

The container runs as user 65532. If you mount a host directory instead of a
volume, make it writable for that user (`chown 65532 <dir>`).

Image tags: `latest`, a version such as `0.1.0`, or a minor series such as
`0.1`. See the [changelog](CHANGELOG.md) for what changed.

## Development

Needs Go and Node.js 22.12 or newer.

- `make dev`: API on port 8080 and the hot-reloading web app on
  <http://localhost:5173> (admin password `dev`).
- `make precommit`: all formatters, linters, type checks and tests.
- `make test-e2e` uses the Playwright Chromium; to use another Chromium, set
  `PLAYWRIGHT_CHROMIUM_EXECUTABLE` to its path.
- `make docker` builds the image `predictably:dev`; `make test-e2e-docker`
  runs the E2E tests against it (or against `E2E_IMAGE=<image>`).
- CI also runs `make vulncheck`, `make audit` and a Markdown link check
  (locally: `make linkcheck`, needs [lychee](https://lychee.cli.rs/)).
- Release: add a `## [X.Y.Z]` section to the changelog, then push the tag
  `vX.Y.Z`. CI builds the image for amd64 and arm64, runs the E2E tests
  against it, pushes it to GHCR and creates the GitHub release.

## Documentation

- [Requirements](docs/dev/requirements.md)
- [Prediction slider behaviour](docs/dev/PREDICTION-SLIDERS.md)
- [Engineering principles](docs/dev/engineering-principles.md)

## License

[MIT](LICENSE)
