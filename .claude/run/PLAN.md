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
- [ ] 11b **People tab and person page.** List sorted by rank with answers, rank and score; person
      page with their answers, the group's mean probability on each real answer, and all their
      predictions per question as distribution bars with the real answer marked and the Brier
      score. Me tab button "All my predictions" opens the own person page.
- [ ] 11c **Admin results.** The admin session page shows the same results (tabs without Me) once
      Revealed, via the admin results route.
- [ ] 12 **Beamer view.** `/<code>/screen`, no login. Before the reveal: title, large QR code
      (generated locally, no external service), short code, names with checks (polling). After the
      reveal: answer distribution, ranking with reference line, most predictable person; arrow keys
      and click to change pages. No admin controls.
- [ ] 13 **Release readiness.** Full E2E flow test (admin creates and opens a session, two
      participants in two browser contexts answer and predict, admin ends and reveals, results and
      beamer correct). Run E2E against the Docker image. README: configuration and a short admin
      guide. Changelog ready for `v0.1.0` (do not tag).

## Next steps

None.
