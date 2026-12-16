# Progress (older entries: jj history)

Next: step 14 (see PLAN.md "Next steps"). Step 13 done: v0.1.0 is ready to tag.

## Facts for later steps

- Go module: `github.com/omarkohl/predictably`. Remote: `github.com/omarkohl/predictably`.
- Prototypes of the chosen layouts (prediction C, results B): see "Prototypes" in
  docs/dev/requirements.md. The canvas is private; build from the requirements text.
- Go 1.26 via `toolchain go1.26.11` in go.mod; the local Go 1.24 downloads it automatically
  (GOTOOLCHAIN=auto). Docker builder image in 1c must be Go 1.26.
- Dev tools are pinned in `tools/go.mod` (`go tool -modfile=tools/go.mod golangci-lint|tygo`).
- `golangci-lint fmt` runs gofumpt + goimports; no separate gofumpt binary.
- Ports: `app.Clock{Now}`, `app.Random{Bytes(n)}`, `app.Store{Ping, Secret}`. Real:
  `internal/system`; fakes: `internal/fake`. `app.New(ctx, app.Config{Store, Clock, Random,
  AdminPassword})`; App keeps `clock`; Random is used only in New so far (store it in step 3).
- Admin auth: `app.LogIn(password)`, admin use cases take the cookie token and call
  `a.requireAdmin(token)` first (returns `ErrNotLoggedIn` → 401 via `writeError`). Handlers get
  the token with `adminToken(r)`. Register routes in `server.routes()` with a method; admin routes
  under `/api/admin/` are checked by `TestEveryAdminRouteRefusesARequestWithoutTheAdminCookie`.
- Test env: `newTestEnv(t)` has `clock`; `adminCookie(t, h)` logs in; `send(t, h, method, path,
  body, cookies...)`. Table `secret` lives in `0001_init.sql`.
- Web: react-router 7 (`BrowserRouter` in `App.tsx`), pages in `web/src/pages/`, fetch wrappers
  in `web/src/api/client.ts`. `/admin` shows login or the (empty) Sessions page.
- Integration tests: `storetest.New(t)` gives a fresh migrated SQLite file; see
  `internal/httpapi/env_test.go` for building the handler.
- Migrations: `internal/store/migrations/NNNN_name.sql`, numbered without gaps, versions in
  `PRAGMA user_version`. `0001_init.sql` is empty; step 3 may replace it (no release yet).
- `make precommit` = format lint typecheck generate-check test test-e2e. `make test` fails below
  80 % lines: Go over `./internal/...` without `fake`/`storetest` (88.7 % now, minimum 85 %), and
  `web/src/domain/**` (Vitest v8). Raise `GO_COVERAGE_MIN` / `thresholds.lines`, never lower.
- CI-only targets (need the network): `vulncheck` (govulncheck in tools/go.mod), `audit`,
  `linkcheck` (lychee, `lychee.toml`). Not runnable here: vuln.go.dev is blocked, and running a
  downloaded lychee binary was refused; both run in CI only.
- Docker: `make docker` → `predictably:dev`; `make test-e2e-docker [E2E_IMAGE=…]` sets
  `E2E_SERVER_COMMAND` (Playwright `webServer.command`). Here the daemon must be started
  (`dockerd &`), Docker Hub is rate-limited (use `registry-mirrors: mirror.gcr.io` in
  /etc/docker/daemon.json), and a plain `make docker` fails because build containers do not trust
  the proxy CA: build a copy of the Dockerfile with the CA added and `--network host`.
- Release: tag `vX.Y.Z` → `make release-notes VERSION=X.Y.Z` (fails without a changelog
  section) → multi-arch image pushed by digest → E2E on that digest → tags → GitHub release.
- Frontend: `web/`, Vite builds into `internal/webui/dist/app` (gitignored; `dist/.gitkeep` keeps
  the embed compiling). Unbuilt binary answers 503 "Run make build". `web/go.mod` is a stub that
  keeps `web/node_modules` (flatted ships .go files) out of `go ./...`; the Dockerfile must copy it.
- API wire types: `internal/httpapi/types.go` only (tygo `include_files`), generated to
  `web/src/api/types.gen.ts` (Prettier-ignored). New wire types go in that file.
- SPA routing: `/api/*` unknown → JSON 404, known path with a wrong method → JSON 405 with
  `Allow` (the fallback probes the mux); paths with a file extension that do not exist → 404;
  other paths → `index.html` (no-cache); `/assets/*` immutable. No client router yet: add one
  (e.g. react-router) in step 2/5.
- E2E: Playwright 1.65 wants chromium 1255; this environment has 1243 at /opt/pw-browsers. Run
  with `PLAYWRIGHT_CHROMIUM_EXECUTABLE=/opt/pw-browsers/chromium-1243/chrome-linux64/chrome`
  (works). Without that variable `make test-e2e` runs `playwright install chromium` (CI in 1c may
  need `--with-deps`). Each run gets a fresh DATA_DIR (removed by `e2e/teardown.ts`); `E2E_PORT`
  (default 18080).
- `web/package.json` has no scripts on purpose: the Makefile is the single entry point.
- Sessions (step 3): `domain.Session` with `Normalize` (trim + validate, `InvalidError` → 400
  with its message), `Edit(current, input)` (refuses non-Draft with `ErrNotEditable` → 409;
  step 4 relaxes it for Open), `Duplicate`, `Code`. Items with an ID keep their row, items
  without one are inserted, missing ones deleted (`store.writeContent`). `Store.UpdateSession`
  runs load + change + write in one transaction. Codes live on in `session_code` after delete.
- Admin API: `/api/admin/sessions[/{code}[/duplicate]]`; admin web routes `/admin`,
  `/admin/new`, `/admin/sessions/:code` (editor) under `AdminLayout` (auth gate,
  `useAdmin().loggedOut()` on 401). E2E helper `logInAsAdmin` in `web/e2e/helpers.ts`.
- States (step 4): `domain.ChangeState`/`NextStates` (transition table), `ErrStateChange` → 409;
  `POST /api/admin/sessions/{code}/state {"from","state"}`; wire `Session.nextStates`. `domain.Edit`
  in Open refuses any change to question/option IDs or order (InvalidError pointing to
  Duplicate), Ended/Revealed → `ErrNotEditable`. Deleting a person deletes the `person` row:
  later tables must reference it `ON DELETE CASCADE`. Web: `SessionStatePanel` (region "Session
  state", confirm dialog per transition), `SessionForm` `lock` = none/structure/all.
- Join (step 5): device cookie `predictably_device` (random 32 bytes, 365 days, HttpOnly, Lax);
  only its SHA-256 is stored in `person.device` (migration 0003, unique per session).
  `domain.Claim/Release`, `Session.PersonOf(device)`; `domain.Edit` carries devices over.
  `app.ParticipantSession`/`Join` return `app.ParticipantView` (names, taken, meId; no names in
  Draft): the single place that decides what a participant sees. Public API
  `GET /api/sessions/{code}`, `POST /api/sessions/{code}/join {personId}`; admin
  `POST /api/admin/sessions/{code}/release {personId}`, admin `Person.claimed`. Web route `/:code`
  = `ParticipantPage` (polls every 3 s while Draft or Open without a name); "Hi <name>!" is the
  placeholder step 6 replaces (step 10 replaces the Revealed text). A failed poll keeps the last
  good view; only the first load or "Try again" shows the error. First web unit test:
  `web/src/domain/joinCode.test.ts` (`passWithNoTests` removed). E2E helpers `newPhone(browser)` (second phone context),
  `joinWithCode`; tests read the code from the admin page text ("Code xxxxx").
- Answers (step 6): `Person.Answers` (question ID → option ID) and `AnswersLockedAt` (zero =
  draft; use it to append late lockers in step 8), table `answer` (migration 0004, cascades on
  person/question/option). `domain.SaveAnswer`/`LockAnswers` (Open only, `ErrNotJoined` → 403,
  `ErrAnswersLocked` → 409); `domain.Edit` carries answers over. API
  `POST /api/sessions/{code}/answer {questionId, optionId}`, `.../lock-answers {answers}`; the
  participant view has `questions`, own `answers` only, `answersLocked`. The store rewrites a
  person's answers only when they changed (`maps.Equal`); do the same for predictions, never
  rewrite everyone's rows on each draft save.
- Web: `web/src/domain/draftSync.ts` (`DraftSync`: one save per key in flight, newest value
  wins, retries offline, stops on a refusal, `stop()` on unmount) — reuse it for prediction drafts in step 7 (add
  the 1 s debounce there). `components/Markdown.tsx` (react-markdown, no raw HTML, no images,
  links open in a new tab), `components/ParticipantFrame.tsx`, `pages/AnswerStep.tsx`
  (`AnswerStep`, `AnswersLocked` placeholder that step 7 replaces). The participant page polls
  while Draft or Open; a refused draft reloads the view and remounts `AnswerStep`.
- Predictions (7a): `domain.Predictions{Values map[PredictionKey]string, LockedAt}` (only
  touched values, decimal strings in percent, `^\d{1,3}(\.\d{1,30})?$`, 0-100). Not part of the
  Session aggregate: `Store.Predictions(personID)` and `Store.UpdatePredictions(code, device,
  change)`, which writes only that predictor's changed rows. Table `prediction` (migration 0005,
  cascades on both persons, question, option), `person.predictions_locked_at`,
  `person.order_seed` (16 random bytes set by `app.LockAnswers`). `domain.PredictionTargets`:
  others with locked answers; those locked at or before the predictor's own answer lock sorted
  by sha256(seed‖varint(id)), later ones appended in lock order. Errors: `ErrAnswersNotLocked`
  and `ErrPredictionsLocked` → 409. API `POST /api/sessions/{code}/prediction
  {targetId, questionId, values:[{optionId, probability}]}` (replaces that person+question;
  empty = clear), `POST .../lock-predictions {predictions}` (replaces all, checks every total
  with big.Rat and tolerance 0.001; same lock again = 200, different = 409). View fields
  `targets` (ordered IDs), `notAnswered`, `predictions` (own only), `predictionsLocked`.
- Web slider domain `web/src/domain/sliders.ts`: `Distribution` (one `{probability: Decimal,
  touched}` per option), `uniform`, `setValue` (clamps), `autoDistribute`, `normalize`, `clear`,
  `likely`, `noIdea`, `isComplete`, `total`, `touchedValues`/`fromTouched`, `shown` (2 decimals),
  `parsePercent` (while typing; null = not parsable), `parseOnBlur(atFocus, draft)` (null =
  unchanged, do not apply), `wire` (decimal string for the API; always send through it).
- Prediction screen (7b): `pages/PredictionStep.tsx` (`PredictionStep`, `PredictionsLocked`
  placeholder that step 8 replaces with the waiting screen), pure helpers in
  `domain/predictionBoard.ts` (board keyed by target+question, `lockPayload`, `atDefault`,
  `incomplete`, `firstAtDefault`). `DraftSync<K, V>` now has `debounce` and `flush()` (flushed on
  `visibilitychange`/`pagehide`). The participant page shows `AnswersLocked` while there are no
  targets yet, and remounts the step on a refused draft (`draftRound`).
- After the lock (8): `domain.Person.PredictionsLockedAt` is loaded with the session (read
  only; only `writePredictions` writes it). `domain.NewTargets(s, me, mine)`: targets who
  locked answers after `mine.LockedAt`, empty unless Open. While locked, drafts are allowed
  only for new targets; a new lock must repeat the earlier values exactly and moves
  `LockedAt` to now (locking all new targets, defaults as uniform). Drafts about new targets
  sit in the same `prediction` rows as locked values: **steps 9 ("predicted 8 of 19", "Show
  values") and 10 (scoring, results) must read predictions only through
  `domain.LockedPredictions(s, mine)`** (all values while unlocked are drafts). View:
  `persons[].answered/predicted`, `newTargets`. Web: `pages/WaitingScreen.tsx` (also for
  every named person once Ended; the page polls until Revealed), `PredictionStep` props
  `only` + `onLeave` ("Not now" waits until drafts are saved; unmount flushes, never drops
  drafts); the lock always sends the full set over all targets. E2E helpers
  `createTwoQuestionSession`, `answerAndLock` in `web/e2e/helpers.ts`.
- Admin overview (9): `Store.SessionPredictions(code)` loads the session and everyone's
  predictions in one transaction (reuse it for scoring in step 10). `domain.PredictedTargets`.
  `app.Overview` / `app.PersonValues` (locked data only, via `LockedPredictions`; unknown
  person → `ErrUnknownPerson` 404). API `GET /api/admin/sessions/{code}/overview` (checks and
  counts, no values) and `.../persons/{person}/values`. Web: `components/SessionOverview.tsx`
  on the editor page (not in Draft), polled every 2.5 s by `useOverview` apart from the
  session, so the form keeps its edits; the form's Release buttons follow the polled `claimed`.
  `web/src/domain/personValues.ts` turns stored values into full distributions for display.
  The page reloads the session when the polled state differs (changed on another device), and
  ignores polls that started before a Release. **Step 10:** after End all stored predictions
  and answers are locked data, but still read predictions through `domain.LockedPredictions`
  (and `SessionPredictions` for everyone's) so scoring stays right if drafts ever survive.
- Results (10): `domain.Score(s, all)` → `Results{Reference, Ranking, Predictability, Calls}`
  (`big.Rat`, `Standing{PersonID, Score, Rank}`). `app.Results`/`app.AdminResults` →
  `ResultsView` (409 `ErrNotRevealed` unless Revealed). API `GET /api/sessions/{code}/results`,
  `GET /api/admin/sessions/{code}/results` (no admin UI yet), wire `Results` in types.go.
  `pages/ResultsPage.tsx`. 11a added
  `domain.AnswerCounts` (answer.go), `Results.Unranked`, wire `questions` (option counts),
  `predictability`, `unranked`, and `pages/GroupTab.tsx`; `domain/results.ts` has `score`,
  `percent`, `verdict`, `rankText`, `scaleMax`, `extremes`, `names`. `ResultsView` (app) holds
  `Session`, `Results`, `MeID`, `Misses`/`Best`, `Counts` and `Answers` (`domain.LockedAnswers`);
  httpapi only maps it. 11b: wire `Results.people` (rank order, then unranked, answer labels);
  `domain.Call.Probabilities`, `domain.MeanOnAnswers`; `app.PersonResults`/`AdminPersonResults`;
  `GET /api/sessions/{code}/results/persons/{person}` and the admin twin. Web:
  `pages/ResultsTabs.tsx` (`loadResults`, `loadPerson`, `meId`, optional `me` render prop = Me
  tab; tab and person in the URL query `?tab=`/`?person=`, link state `from`), used by
  `ResultsPage` (participant) and `AdminResults` on the admin session page (11c, Group + People,
  shown only in Revealed). E2E `e2e/results.spec.ts` drives the flow
  to the reveal (Ana, Ben; extend it rather than add a new full flow).
- Beamer (12): `app.Screen` → public `GET /api/sessions/{code}/screen` (code, title, state,
  persons {name, answered, predicted}; no IDs; no names in Draft); results come from the public
  results endpoint. Web `pages/ScreenPage.tsx` (polls 2.5 s in every state), QR via
  `qrcode.react` (`QRCodeSVG`), domain `rankingRows`/`screenPages` in `domain/results.ts`.
  Admin session page has a "Beamer view" link (new tab). E2E `e2e/screen.spec.ts` (popup at
  1920×1080, opened in a fresh browser context without the admin cookie);
  `lockWhenTired`/`moveTo` now in `e2e/helpers.ts`.
- E2E `e2e/meetup.spec.ts` is the full-meetup journey (host takes part in a second tab of the
  admin context; Ana/Ben/Cleo; scores 0.08/0.50/1.28). `answerAndLock(browser, code, name,
  answers?)` and `answerAndLockOn(page, …)` in `e2e/helpers.ts`.
- Image build here: `docker build --network host --build-context ca=/root/.ccr -f <copy> -t
  predictably:dev .`, where the copy adds `COPY --from=ca ca-bundle.crt …` (node:
  `NODE_EXTRA_CA_CERTS`; go: over `/etc/ssl/certs/ca-certificates.crt`). Then
  `make test-e2e-docker E2E_IMAGE=predictably:dev` (passed in step 13, 18 tests).
- CHANGELOG has `## [0.1.0] - 2026-11-28` and an empty `## [Unreleased]`; no compare links
  (they 404 until the tag exists and would fail the CI link check).

## Questions (owner)

### Act on before or at the release (most important first)

1. CHANGELOG `0.1.0` is dated 2026-11-28 (when it was written): change the date if you tag later.
2. No login rate limiting on `/admin`: a public instance relies on a strong `ADMIN_PASSWORD`.
3. Logout only clears the cookie; a copied admin cookie stays valid 30 days (a password change ends all).
4. Enable Dependabot security updates and secret scanning in the GitHub settings (cannot be done in code).
5. `linkcheck`, `vulncheck`, `audit` run in CI only (blocked here); external links were not checked locally.
6. Admin results have no Me tab, though requirements say "three tabs" for both (the host plays on a phone).
7. Ending discards unlocked drafts (requirements, literally), so a Reopen starts with empty drafts.

### Known limits (accepted, change if they matter)

- "Locked" compares timestamps from the clock: assumes the server clock never steps backwards.
- A lock retry that arrives after someone else answered also locks that person at default (rare).
- Release tests run on the amd64 image only; arm64 is the same pure-Go cross-compile.
- Best calls/biggest misses include uniform predictions; ranks use exact scores, so equal-looking 2-decimal scores can differ in rank.

### Product decisions (FYI)

- Codes: 5 characters from `23456789abcdefghjkmnpqrstuvwxyz`; the field accepts capitals, spaces, a pasted link.
- Limits: title 120, question 200, description 5000, option 80, name 50; names/options unique ignoring case.
- Duplicate appends " (copy)" and opens the editor; persons are added one at a time (no bulk paste).
- A session can open without persons; renaming in Open counts as a text fix; removing a person asks and applies on Save.
- Every state change asks first (Reveal and going back in red) and sends the state the admin saw (stale page → 409).
- A phone holds one name per session, only the host releases it (any state via API, buttons in Draft/Open).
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

None. (Pushing works again: step 1a is PR #1. The owner asked for a push after each reviewed
commit, as a stacked PR `claude/hopeful-hamilton-1n76cj-NN`.)
