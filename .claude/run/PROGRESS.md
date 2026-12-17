# Progress (older entries: jj history)

Next: no open step (16 is blocked). Step 16 waits for the v0.1.0 tag.

## Facts for later steps

- Go 1.26 via `toolchain` in go.mod (local Go downloads it). Dev tools in `tools/go.mod`
  (`go tool -modfile=tools/go.mod golangci-lint|tygo`).
- Layers: `internal/domain` (pure) → `internal/app` (use cases, ports `Clock`, `Random`,
  `Store`) → adapters (`internal/store`, `internal/httpapi`, `cmd/predictably`). Real clock and
  randomness in `internal/system`, deterministic ones in `internal/fake` (`NewClock`,
  `NewRandom(seed)`). `depguard`/`forbidigo` ban direct time, randomness and env access elsewhere.
- Use cases: `app.New(ctx, app.Config{Store, Clock, Random, AdminPassword})`, `LogIn(password)` →
  admin token; `CreateSession(ctx, token, domain.Session)`, `ChangeState(ctx, token, code, from,
  to)`; participant `Join(ctx, code, deviceToken, personID)` (empty token → new one returned),
  `LockAnswers(ctx, code, device, map[questionID]optionID)`, `LockPredictions(ctx, code, device,
  map[domain.PredictionKey]string)` (percent decimal strings). `ListSessions`, `Overview`,
  `Results`/`AdminResults` read back.
- Store: `store.Open(ctx, path)`; the app uses `<DATA_DIR>/predictably.db`. Tests:
  `storetest.New(t)` gives a fresh migrated SQLite file.
- `make precommit` = format lint typecheck generate-check test test-e2e. Go coverage over
  `./internal/...` (minimum 85 %, 92 % now); web domain coverage via Vitest. Raise, never lower.
- `make dev` runs `cmd/devseed` (seeds an empty `DATA_DIR` through `internal/devseed`), then the
  Go API (`ADMIN_PASSWORD=dev`, `DATA_DIR=data`) and Vite.
  The seed uses a fixed clock (2026-01-01 18:00 UTC) and `fake.NewRandom(1)`, so codes repeat;
  the cookie secret is created with real randomness first. Seeded names are held by devices
  nobody has (enter a name's code from the admin overview, or release it, to play as it).
- The Dockerfile builds only `./cmd/predictably`.
- E2E: run with `PLAYWRIGHT_CHROMIUM_EXECUTABLE=/home/omar/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell`.
- Targets (step 17): all others once own answers are locked; `Person.AddedAt` (migration 0006,
  older rows take the session's `created_at`) orders late additions and defines "new persons"
  (added after the predictions lock). `domain.Edit` takes `now` for new persons.
- Codes (step 18): `Person.Code` (migration 0007, clear text), `domain.Claim(s, id, device, code,
  newCode)`, `domain.GiveCode` on load for names claimed before codes. `App.Join` takes the code;
  errors: code needed 401, wrong 403, too many 429 (`app.codeTries`, in memory, only joins that
  send a code). A phone that holds another name gets 409 even with a right code (step 19 adds
  Leave). The big "Remember your code" screen is client state after a fresh claim (a reload skips
  it; the small "You are X · code 1234" line stays). Admin overview hides each code behind a
  "Show code" tap (projector), then shows "Personal code 1234".
- Leave (step 19): `domain.Leave`, `App.Leave`, `POST /api/sessions/{code}/leave`; Open only
  (409 otherwise, like Claim), 403 without a name. Clears the device, keeps code and data.
  `Person.Claimed()` (device or code) drives "taken" and the admin's Claimed/Release. The frame
  calls `LeftContext` (ParticipantPage remounts its screens); Leave waits for unsaved drafts
  (`drafts` prop of ParticipantFrame).
- Results for anyone (step 20): `GET /api/sessions/{code}/results?as=<personId>` gives that
  person's Me data (404 unknown, 409 before the reveal); a phone with a name ignores `as`. The
  pick is in localStorage `predictably.results-as.<code>` (ResultsPage.tsx).
- Docker here: start `dockerd`; build a copy of the Dockerfile with the proxy CA
  (`docker build --network host --build-context ca=/root/.ccr -f <copy> -t predictably:dev .`,
  the copy adds `COPY --from=ca ca-bundle.crt` for node via `NODE_EXTRA_CA_CERTS` and over
  `/etc/ssl/certs/ca-certificates.crt` for go), then `make test-e2e-docker E2E_IMAGE=predictably:dev`.
- CI-only: `vulncheck`, `audit`, `linkcheck` (network blocked here).
- ADRs: 0001 tech stack, 0002 injected clock and randomness, 0003 polling, 0004 scoring. Scoring is
  `domain.Score` (`internal/domain`, `big.Rat`): Brier per prediction, mean per person, missing
  = uniform, reference = mean over questions of (k-1)/k, ties share a rank, predictability =
  mean score others got on a person; only locked data (`domain.LockedPredictions`).

- Desktop (step 23): admin shell `md:max-w-3xl lg:max-w-6xl`; session page from `lg` is a grid
  (left: beamer link, state, results, overview; right: editor, 28rem). Results use container
  queries (`@container` on ParticipantFrame), so Group/People/person grids spread out only on
  the wide participant page; admin results stay one column. Join, answer, predict keep `max-w-md`.
- Collapse (step 24): in Ended/Revealed the overview moves to the right column, above a closed
  `<details>` "Show questions and persons" with the disabled form (E2E opens it via `getByText`).

## Questions (owner)

### Act on before or at the release (most important first)

1. Tag v0.1.0 to unblock step 16 (upgrade test, PLAN.md "Blocked").
2. CHANGELOG `0.1.0` is dated 2026-11-28 (when it was written): change the date if you tag later.
3. Logout only clears the cookie; a copied admin cookie stays valid 30 days (a password change ends all).
4. Enable Dependabot security updates and secret scanning in the GitHub settings (cannot be done in code).
5. `linkcheck`, `vulncheck`, `audit` run in CI only (blocked here); external links were not checked locally.
6. Admin results have no Me tab, though requirements say "three tabs" for both (the host plays on a phone).

### Assumptions in the v0.2 plan (owner decided 2026-12-03; revisit if wrong)

- Owner chose: personal 4-digit codes, predict everyone on the list, defer super-admin and
  cross-session identity (now [DEFERRED] in requirements), plus login limit, collapsed read-only
  editor, keep drafts on End, export.
- Codes: created at first claim; needed for every later claim; a correct code moves the name;
  5 wrong codes per name per 10 min; admin sees codes; Release clears device and code.
- Results name picker after the reveal needs no code (all data is public then).
- Login limit is global (not per IP: behind a proxy every request has the proxy's IP), so an
  attacker can block new admin logins for as long as the attack goes on (5 guesses a minute keep
  the sliding window full); existing admin cookies keep working. Implemented in step 21
  (`app.tries`, shared with the code limit; a right password is not counted). Owner confirmed
  it on 2026-12-03.
- Export: JSON and CSV, any state, locked data only.

### Known limits (accepted, change if they matter)

- "Locked" compares timestamps from the clock: assumes the server clock never steps backwards.
- A lock retry that arrives after the admin added someone also locks that person at default (rare).
- A name claimed before codes existed asks for a code nobody knows (409) until its phone loads
  the page again and gets one.
- Do not upgrade to the step 17 schema (migration 0006) during an Open session: old late-answer
  drafts would count as locked.
- Release tests run on the amd64 image only; arm64 is the same pure-Go cross-compile.
- Best calls/biggest misses include uniform predictions; ranks use exact scores, so equal-looking 2-decimal scores can differ in rank.

### Product decisions (FYI)

- Codes: 5 characters from `23456789abcdefghjkmnpqrstuvwxyz`; the field accepts capitals, spaces, a pasted link.
- Limits: title 120, question 200, description 5000, option 80, name 50; names/options unique ignoring case.
- Duplicate appends " (copy)" and opens the editor; persons are added one at a time (no bulk paste).
- A session can open without persons; renaming in Open counts as a text fix; removing a person asks and applies on Save.
- Every state change asks first (Reveal and going back in red) and sends the state the admin saw (stale page → 409).
- A phone holds one name per session; the host releases it (any state via API, buttons in Draft/Open). Step 18 adds codes.
- Answers: one page, saved per tap, description collapsed, no raw HTML or images in Markdown.
- Predictions: clamp while typing (120 → 100); "Likely X" = 80 % on X; lock with nothing set is allowed (uniform).
- Prediction screen resumes at the first untouched screen; lock disabled while a total is off, with a "Fix the total" jump.
- Overview: "predicted N of M" counts targets with a locked value; "Show values" warns before the reveal only.
- Results: ties share a rank (1, 2, 2, 4); reference = mean of (k-1)/k; anyone with the link sees every person page.
- Admin results: Group and People tabs under the state panel, only while Revealed.
- Beamer: pages per question, most predictable, ranking last; arrows/PageUp/PageDown/Space or buttons; white background.
- Start page has a small "Admin" link; the admin page links to the beamer view.

### Tooling decisions (FYI)

- Go 1.26 (1.24 is out of support; deps need ≥ 1.25); TypeScript 6, ESLint 9, Vite 8, Vitest 5, Tailwind 4, React 19.
- revive doc-comment rules off (AGENTS.md "zero comments"); randomness ban is a `depguard` rule (exempt: `internal/system/`).
- SQLite: one connection, WAL, foreign keys, busy timeout, immediate transactions.
- Defaults `PORT=8080`, `DATA_DIR=data` (image: `/data`); empty `ADMIN_PASSWORD` counts as missing.
- Admin cookie: stateless HMAC token (30 days), key from a stored secret and the password; `Secure` behind HTTPS.
- Every non-GET route needs `Content-Type: application/json` (blocks cross-site form posts).
- Image: distroless `static-debian13:nonroot`, no HEALTHCHECK (no shell); tags `X.Y.Z`, `X.Y`, `latest`.
- CI link check uses lychee-action; Dependabot ignores majors of typescript, eslint, @eslint/js, @types/node, node image.
- actionlint not added (does not compile in the shared tools module).

## Not done, not fixed

None.
