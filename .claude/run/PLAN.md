# Plan: Predictably v1

Build the app described in [docs/dev/requirements.md](../../docs/dev/requirements.md) (authoritative),
following [AGENTS.md](../../AGENTS.md) and
[docs/dev/engineering-principles.md](../../docs/dev/engineering-principles.md). Slider rules:
[docs/dev/PREDICTION-SLIDERS.md](../../docs/dev/PREDICTION-SLIDERS.md) (use the "suggested change"
column of section 6, not the quirks).

Rules for every step:

- One coherent commit per step, end-to-end for the user where the step has a UI. TDD. `make precommit`
  passes. `CHANGELOG.md` entry for user-facing changes (from step 1c on).
- No GitHub issues exist: no issue footer.
- Mobile first: check each new screen at 390 px in the E2E test viewport.
- If a tool cannot run in the environment (Playwright browsers, Docker), record it in PROGRESS.md
  and the commit message, never skip silently.
- Decisions the requirements, this plan and the ADRs do not settle: record under "Questions" in
  PROGRESS.md, choose the simplest option that is easy to change, and continue.

## Steps

- [x] 1a Backend skeleton: Go module, layers, SQLite store with migrations, health, lint rules, ADRs 0001–0003.
- [x] 1b Frontend skeleton: web/ (React, Vite, TS strict, Tailwind, ESLint, Prettier, Vitest, depcruise), SPA served by Go, tygo types, Playwright smoke test, make dev.
- [x] 1c CI (one job per make target), Dockerfile, release workflow (GHCR, E2E on the image), Dependabot, CHANGELOG, README.
- [x] 2 Admin login: `/admin` form, HMAC-signed 30-day cookie, logout, admin-route invariant test, react-router.
- [x] 3 Sessions: admin list, create/edit (Draft), short codes never reused, delete, duplicate.
- [x] 4 Session states: transitions and back, open sessions take text fixes and person changes only.
- [x] 5 Participant join: code field, not-found/not-open pages, welcome, name claim per device, release.
- [x] 6 Answer step: draft answers on the server, Markdown descriptions, lock with confirmation.
- [x] 7a Prediction domain and API: slider math in `web/src/domain/sliders.ts`, stored order seed, drafts and lock on the server.
- [x] 7b Prediction screen: Layout C, debounced drafts, lock with confirmation and the "not answered" warning.
- [x] 8 After the lock: waiting screen with checks, "N new persons" banner, add-only lock for late persons.
- [x] 9 Admin overview: live checks and "predicted N of M", "Show values" with the warning, end at any time.
- [x] 10 Scoring (big.Rat Brier, ranking, reference, predictability), results API after Revealed only, results page with tabs and the Me tab.
- [x] 11a Group tab: answer counts, ranking with the reference line, most/least predictable.
- [x] 11b People tab and person page (answers, group mean on each answer, all predictions), "All my predictions".
- [x] 11c Admin results: Group and People tabs and person pages on the admin session page once Revealed.
- [x] 12 Beamer view `/<code>/screen`: QR code, code, who is done (polling); results pages after the reveal.
- [x] 13 Release readiness: full-meetup E2E journey, E2E against the Docker image, README configuration and host guide, changelog section 0.1.0 (not tagged).

## Next steps

Gaps between the requirements/engineering principles and what is built:

- 14 `make dev` seed data: one session in each state (engineering-principles §1).
- 15 ADR 0004 scoring rules (engineering-principles §8 lists it among the first ADRs), and tick
  the engineering-principles checklist where it holds.
- 16 After the owner tags v0.1.0: upgrade test with a seeded v0.1.0 database file that a test
  migrates and reads (engineering-principles §4, "from the first release on").
