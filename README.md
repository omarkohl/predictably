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

## Development

Needs Go and Node.js 22.12 or newer.

- `make dev`: API on port 8080 and the hot-reloading web app on
  <http://localhost:5173> (admin password `dev`).
- `make precommit`: all formatters, linters, type checks and tests.
- `make test-e2e` uses the Playwright Chromium; to use another Chromium, set
  `PLAYWRIGHT_CHROMIUM_EXECUTABLE` to its path.

## Documentation

- [Requirements](docs/dev/requirements.md)
- [Prediction slider behaviour](docs/dev/PREDICTION-SLIDERS.md)
- [Engineering principles](docs/dev/engineering-principles.md)

## License

[MIT](LICENSE)
