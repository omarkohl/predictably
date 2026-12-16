# Progress (older entries: jj history)

Next: step 13.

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
- Step 13 (release readiness): the existing E2E specs already cover parts of the full flow
  (`results.spec.ts`: admin creates/opens, two phones answer and predict, end, reveal, results
  for participants and host; `screen.spec.ts`: beamer before/after the reveal). A full-flow test
  may extend one of them instead of duplicating it. E2E against the image: see the Docker facts
  above (`make test-e2e-docker`, CA/mirror workarounds). README needs configuration
  (`ADMIN_PASSWORD`, `PORT`, `DATA_DIR`) and a short admin guide (create, open, beamer view,
  end, reveal, hide). CHANGELOG `[Unreleased]` → ready for `v0.1.0`, do not tag.
- `make dev` still has no seed data ("one session in each state"); add it once participants exist.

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
- Web versions: TypeScript 6.0 (typescript-eslint does not support 7 yet), ESLint 9
  (jsx-a11y does not support 10), Vite 8, Vitest 5, Tailwind 4, React 19.
- Image: distroless `static-debian13:nonroot`, Node 24 for the web build (also in CI). No Docker
  HEALTHCHECK (no shell or curl in distroless). Image tags: `X.Y.Z`, `X.Y`, `latest`.
- `vulncheck`, `audit`, `linkcheck` are not in `precommit` (network, results change daily).
- CI link check uses lychee-action (pinned, installs lychee) instead of `make linkcheck`: lychee is
  no Go/npm tool; both read `lychee.toml` and pass only `--no-progress .`.
- The release tests the amd64 image only; arm64 is the same pure-Go cross-compile (no QEMU run).
- Dependabot ignores majors of typescript, eslint, @eslint/js, @types/node and the node image.
- actionlint was not added: in the shared tools module it does not compile (yaml version clash).
- Admin cookie: stateless HMAC token (expiry, 30 days), key = HMAC(random secret stored in
  SQLite, password): survives restarts, a password change logs everyone out. Logout only clears
  the cookie (a copied cookie stays valid until expiry). `Secure` when TLS or
  `X-Forwarded-Proto: https`. SameSite=Lax.
- No login rate limiting yet.
- Every non-GET route requires `Content-Type: application/json` (415 otherwise), so cross-site
  forms cannot trigger it (e.g. logout CSRF); the web client always sends a JSON body on POST.
- Unknown client paths show the start page until step 5 adds the code routes.
- Start page has a small "Admin" link to `/admin`.
- Start page for now: title, tagline and "open the link or scan the QR code". The code entry
  field comes with step 5.

- Session codes: 5 characters from `23456789abcdefghjkmnpqrstuvwxyz` (lower case only).
- Limits: title 120, question title 200, description 5000, option 80, name 50 characters.
  Names and option labels must be unique per list, ignoring case. A Draft may have no persons.
- Duplicate appends " (copy)" to the title and opens the copy in the editor.
- Persons are added one at a time (Enter keeps the focus for the next name); no bulk paste.
- A session can be opened without persons (they can be added while Open). Open persons can be
  renamed (counted as a text fix). Removing a saved person of an Open session asks first and is
  deleted on Save, not at once. State buttons are disabled while the form has unsaved changes.
  Every transition asks for confirmation; Revealing and going back use a red confirm button.
- A state change sends the state the admin saw (`from`); a stale page gets 409.
- Ending discards drafts, as the requirements say literally (Scoring: "Unlocked drafts are
  discarded when the session ends"): Open→Ended runs `domain.DiscardDrafts` in
  `app.ChangeState` (one transaction via `Store.UpdateSessionPredictions`). It deletes draft
  answers of persons without locked answers, all predictions of persons without a prediction
  lock, and drafts about persons who answered after the predictor's lock. A Reopen therefore
  starts with empty drafts; the Reopen dialog says so. Hiding results (Revealed→Ended) discards
  nothing.
- Overview: "predicted N of M" counts targets with at least one locked value (any question)
  out of all current targets, including late ones; shown only once predictions are locked.
  "Show values" is offered once a person answered; before the reveal it first asks with the
  participant warning, after the reveal it opens directly. Values open in a dialog and are not
  polled. A failed poll keeps the last overview with a "Not up to date" note.
- Joining: a phone holds one name per session and cannot switch by itself (the host releases);
  choosing a name asks "Are you X?" first. Names can be chosen only while Open; in Ended a phone
  without a name sees "ended". A participant sees all names with a "taken" mark (no answers).
  The code field accepts capitals, spaces and a pasted link. A Draft shows its title on the
  "not open yet" page and switches by itself when opened.
- The admin may release a name in any state (the API does not check; the UI shows the button
  only in Draft/Open), e.g. before reopening an ended session. The editor's Release buttons
  follow the polled overview (step 9).
- Answering: all questions on one page, draft saved per tap (no debounce), lock sends the full
  set of answers so a lost draft cannot change what was confirmed; a repeated identical lock
  succeeds (retries), a different one is 409. The description is collapsed ("Details") by
  default. Raw HTML in Markdown is dropped (its text remains), images are not shown.
- Predictions: §5 example 8 follows the §6 suggestion (clamp while typing), so 120 becomes
  100. "Likely X" = 80% on X, rest even, all touched; "No idea" = uniform, all touched. Order
  cut-off for "added at the end" is the predictor's own answer lock. A prediction lock with
  nothing set is allowed (all uniform). The step was split into 7a (domain + API) and 7b (UI).
- Prediction screen: "N left at default" counts person×question screens with nothing touched.
  The screen resumes at the first such screen after a reload. Lock (also "I'm tired") is
  disabled while any total is not 100%; a "Fix the total for X first" button jumps there. With
  no targets yet, no lock is offered (wait). Per-person "Clear" is a quick button.
- "Locked" is decided by timestamps from the injected clock (answer lock vs. prediction
  lock); this assumes the server clock does not step backwards. A lock sequence number
  would remove the assumption if it ever matters.
- New persons after the lock: a lock retry that arrives after another person answered also
  locks that person at default (rare; accepted). The waiting screen shows a table "Who is
  done" with Answered/Predicted for all names, also to persons who have not answered.
- Migration `0002_sessions.sql` was added instead of editing 0001, so dev databases migrate.

- Results (10): scores shown with 2 decimals (ranks come from exact values, so equal-looking
  scores may have different ranks). Ties share a rank (1, 2, 2, 4). Reference = mean over
  questions of (k-1)/k. "Best calls"/"Biggest misses" include predictions left at uniform; with
  fewer than 6 calls the better half are best calls, the rest misses, never both. A phone
  without a name sees the results with "no score for you here" on the Me tab. The "all own
  predictions" button on the Me tab comes with the person page in step 11.
- Group tab (11a): order Ranking, most/least predictable, answers (most engaging first). The
  "no idea" line (a separator, not a list item) sits before the first score at or above it. Unranked persons are listed under
  the ranking. With everyone tied for most predictable there is no "least" tile. Answer bars
  show counts only.
- People/person page (11b): tab and person live in the URL query (`?tab=people`, `?person=ID`);
  tab changes replace the history entry, opening a person pushes one, so the browser back button
  returns to the tab it was opened from; the in-page "Back to People/Me" button does the same
  (without history it replaces to the People tab). Unranked persons are listed after the ranked
  ones with "no score". The person page lists predictions per question, one card per target with
  bars for every option, the real answer outlined in green with a "real answer" tag. The group
  mean on an answer counts scored predictors only (uniform where they set nothing). Anyone who
  can open the results (also without a name) can open every person page.
- Admin results (11c): a "Results" section right under the state panel on the admin session page,
  only while Revealed (no admin exception in the requirements; before the reveal the admin keeps
  "Show values"). Default tab Group; the admin has no Me tab and no "(you)". The section has no
  heading of its own (labelled "Results"), so the tab headings stay h2 like Overview. Leaving
  Revealed clears `?tab=`/`?person=` from the admin URL. A person page scrolls its back button
  into view only when it is off-screen.
- Beamer (12): pages after the reveal: one per question, then most predictable (left out when
  nobody was predicted), then the ranking last as the climax. Next: →, ↓, PageDown, Space;
  back: ←, ↑, PageUp (presenter remotes send PageUp/PageDown); plus Previous/Next buttons.
  No wrap-around. White background, dark text (best on projectors in lit rooms); sizes scale
  with the viewport. Draft shows title, QR, code and "The session opens soon". The QR encodes
  `<origin>/<code>`; the page also shows "go to <host> and enter <code>". The admin page links
  to the beamer (not required, but how a host finds it). QR library `qrcode.react` (ISC, no
  dependencies, React 19 peer). 5–30 persons fit one page at 1280×720 and 1920×1080 (checked with
  30 mocked persons): "Who is done" uses 3 columns from `lg` and denser type above 20 persons,
  long names are truncated with "…"; the ranking uses 2 columns above 10 and 3 denser ones
  above 20. Keys with Alt/Ctrl/Meta are left to the browser. The poll skips a tick while a
  request is in flight.

## Not done, not fixed

None. (Pushing works again: step 1a is PR #1. The owner asked for a push after each reviewed
commit, as a stacked PR `claude/hopeful-hamilton-1n76cj-NN`.)
