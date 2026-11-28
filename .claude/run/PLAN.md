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

- [ ] 1a **Backend skeleton.** Go module `github.com/omarkohl/predictably`. Layout `cmd/predictably`,
      `internal/domain`, `internal/app`, `internal/store` (SQLite, embedded SQL migrations, pure-Go
      driver so the image needs no CGO), `internal/httpapi`. Ports `Clock` and `Random` with real and
      fake implementations. Env `PORT`, `DATA_DIR`, `ADMIN_PASSWORD` (refuse to start without it).
      `GET /api/health`. `Makefile` with the Go targets and `precommit`. `gofumpt`, `golangci-lint`
      config as in engineering principles §2 (with `forbidigo`, `depguard` layer rules, `nolintlint`);
      verify each layer rule fails on a violating file. Integration test helper: fresh migrated SQLite
      per test. ADRs: 0001 tech stack, 0002 injected clock and randomness, 0003 polling instead of
      push.
- [ ] 1b **Frontend skeleton.** `web/`: React, Vite, TypeScript (strict flags of §2), Tailwind,
      ESLint `strictTypeChecked` + react-hooks + jsx-a11y, Prettier with the Tailwind plugin, Vitest,
      `dependency-cruiser` (web-domain-stays-pure, no-circular; verify they fail on a violation),
      `decimal.js`. Go embeds the build and serves the SPA (fallback to `index.html` for client
      routes). TS types generated from Go API structs (`tygo`), `make generate` / `generate-check`.
      Playwright with a 390 px viewport and one smoke test against the Go server. `make dev` runs
      both servers.
- [ ] 1c **CI, image, release.** Multi-stage `Dockerfile` (non-root, minimal base). GitHub Actions:
      one job per `make` target, lockfile installs, SHA-pinned actions, least-privilege permissions,
      `govulncheck`, `npm audit --audit-level=high`, Markdown link check. Release workflow on
      `vX.Y.Z`: multi-arch image to GHCR, E2E against the built image, GitHub release with the
      changelog section. Dependabot (gomod, npm, docker, github-actions; daily, grouped, 7-day
      cooldown). `CHANGELOG.md`. README: how to run with Docker.
- [ ] 2 **Admin login.** Login form, constant-time password check, signed session cookie, logout.
      Authorization in `internal/app`. Invariant test: every `/api/admin/*` route refuses a request
      without the admin cookie.
- [ ] 3 **Sessions: create and list.** Admin home (sessions newest first, state, date). Create a
      Draft session: title, questions (title, optional Markdown description, 2–8 options, fixed
      order), person names. Edit everything while Draft. Unique short code (unambiguous alphabet,
      never reused, also after delete). Delete with confirmation (cascade). Duplicate (questions,
      options, names; no answers).
- [ ] 4 **Session states.** Draft → Open → Ended → Revealed, and back Open ← Ended ← Revealed, as
      the requirements' state table says. While Open: text fixes only (no added/removed questions or
      options), add persons, delete a person (confirmation, cascade). Domain rules with unit tests;
      admin UI buttons.
- [ ] 5 **Participant join.** `/<code>` and a code entry field on `/`. Pages: not found, not open
      yet. Welcome screen with the "everything becomes visible after the reveal" note. Claim a name
      (device cookie; claimed names cannot be picked by another device). Admin: release a name.
- [ ] 6 **Answer step.** Answer all questions (Markdown description collapsible), draft saved on
      the server, lock with "this is final" confirmation. Only locked data counts.
- [ ] 7 **Prediction step.** Layout C of the requirements (one person per screen per question,
      progress segments, quick buttons, Back/Next, "I'm tired, lock now"). Slider domain in
      `web/src/domain` with the acceptance examples of PREDICTION-SLIDERS.md §5 as unit tests; the
      large value text is the number field. Only persons with a locked answer, random order per
      predictor from a stored seed (stable on reload), uniform default, debounced server drafts
      (about 1 s, only touched values stored). Lock needs all totals at 100%; warning when some
      persons have not answered yet.
- [ ] 8 **After the lock.** Waiting screen (names with two checks, polling). Persons who lock their
      answer later are appended to the order; a predictor who already locked sees the "N new
      persons to predict" banner and can predict only those. Stops when the session is Ended.
- [ ] 9 **Admin overview.** Per person: answered and predicted checks, "predicted 8 of 19" hint,
      polling every 2–3 s. "Show values" per person with the participant warning. End the session at
      any time; unlocked drafts are discarded for scoring.
- [ ] 10 **Scoring and the Me tab.** Domain: multi-class Brier, missing prediction about an
      available target = uniform, targets without a locked answer excluded, predictors without
      locked predictions unranked, mean per person, ranking, uniform reference, "most predictable".
      Table-driven unit tests. Results API only after Revealed (integration test that nothing leaks
      before). Results page with the tab bar and the **Me** tab.
- [ ] 11 **Group and People tabs.** Group: answer distribution, ranking, most/least predictable.
      People: list sorted by rank, person page with answers, the group's mean probability on each
      real answer, and all their predictions per question. Admin sees the same results.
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
