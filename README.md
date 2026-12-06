# Predictably

How well can you predict your friends?

Predictably is a small web app for meetups. Participants answer a question on
their phone, for example [Newcomb's paradox](https://en.wikipedia.org/wiki/Newcomb%27s_paradox)
("one box or two boxes?"). Then they predict, with probabilities, how each
other participant answered. After the reveal, everyone sees all answers, all
predictions, and a ranking by
[Brier score](https://en.wikipedia.org/wiki/Brier_score).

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

Then open <http://localhost:8080> and log in as host at
<http://localhost:8080/admin>.

Image tags: `latest`, a version such as `0.1.0`, or a minor series such as
`0.1`. See the [changelog](CHANGELOG.md) for what changed.

### Configuration

| Variable         | Default | Meaning                                       |
| ---------------- | ------- | --------------------------------------------- |
| `ADMIN_PASSWORD` | none    | Password for the admin login. Required.       |
| `PORT`           | `8080`  | Port the app listens on inside the container. |
| `DATA_DIR`       | `/data` | Directory of the database file.               |

Changing `ADMIN_PASSWORD` logs out every host device. After 5 wrong passwords
within a minute, the login waits a minute for everyone. Someone who keeps
guessing can block new logins as long as they go on; hosts already logged in
are not affected.

All data is in one SQLite database, `predictably.db`, in `DATA_DIR` (the
`predictably-data` volume above). The container runs as user 65532. If you
mount a host directory instead of a volume, make it writable for that user
(`chown 65532 <dir>`).

### HTTPS and reverse proxy

The app speaks plain HTTP only. On a public server, put it behind a reverse
proxy that does HTTPS, for example [Caddy](https://caddyserver.com/):

```text
predictably.example.org {
	reverse_proxy localhost:8080
}
```

The proxy should set `X-Forwarded-Proto: https`, so that the login cookies are
sent over HTTPS only. Caddy does this by default.

### Backups

Back up the whole `DATA_DIR`. The database may have `predictably.db-wal` and
`predictably.db-shm` files next to it; copy them together. The simplest safe
backup is to stop the container for a moment:

```sh
docker stop predictably
docker run --rm -v predictably-data:/data -v "$PWD":/backup alpine \
  tar czf /backup/predictably-backup.tgz -C /data .
docker start predictably
```

To restore, stop the container, unpack the archive into the volume and start
it again:

```sh
docker stop predictably
docker run --rm -v predictably-data:/data -v "$PWD":/backup alpine \
  sh -c 'rm -rf /data/* && tar xzf /backup/predictably-backup.tgz -C /data'
docker start predictably
```

Sessions are never deleted automatically.

## Hosting a meetup

A short guide for the host. Everything works on a phone.

1. **Prepare.** Log in at `/admin` and tap **New session**. Give it a title,
   add one or more questions (one to three work best) with their options, and
   add the names of the people who will come, then tap **Create session**. The
   session is a **Draft**: its link only says "not open yet". To reuse an
   earlier evening, **Duplicate** it.
2. **Open.** When people arrive, tap **Open session**. Tap **Beamer view** and
   show that tab on the projector: it shows the QR code, the short code and
   who is done.
3. **Everyone joins.** People scan the QR code (or go to the site and type the
   code), choose their name, answer the questions and lock their answers.
   Then they guess, person by person, how the others answered, and lock their
   predictions. To take part yourself, open the link on your phone and choose
   your own name, like everyone else.
4. **Follow along.** The session page shows who has answered and predicted.
   The values stay hidden; **Show values** shows one person's data, which
   spoils the game if you play along. While the session is open you can fix
   typos and add or remove people, but not add or remove questions or
   options (duplicate the session for that). If someone changes phone,
   **Release** their name so they can choose it again.
5. **End.** Tap **End session** when everyone is done, or when time is up.
   Only locked answers and predictions count; unlocked drafts are kept but do
   not count, and come back if you reopen. A missing prediction counts as a
   "no idea" guess. **Reopen session** goes back if you ended too early.
6. **Reveal.** Tap **Reveal results**. Every phone shows the results, and the
   beamer shows the answers, the most predictable person and the ranking,
   page by page (arrow keys, a presenter remote, or the buttons). **Hide
   results** takes them back.
7. **Keep it.** **Download JSON** or **Download CSV** saves the locked answers
   and predictions (and the scores after the reveal) for your own analysis.

Scores are [Brier scores](https://en.wikipedia.org/wiki/Brier_score): lower is
better, 0 is perfect. The "no idea" line is the score of someone who gave
every option the same chance; scoring below it means you know the group better
than chance.

## Development

Needs Go and Node.js 22.12 or newer.

- `make dev`: API on port 8080 and the hot-reloading web app on
  <http://localhost:5173> (admin password `dev`). An empty `data/` first gets
  one example session in each state (`go run ./cmd/devseed`).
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
