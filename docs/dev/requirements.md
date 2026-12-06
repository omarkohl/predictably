# Predictably: requirements

A web app for meetups. Participants answer questions on their phone and predict
the answers of the other participants. After the reveal, everyone sees all
answers, all predictions, and how well each person predicted.

Origin: a meetup about Newcomb's paradox. The tool is general: one deployment
is used for many groups, sessions, and questions.

## Core user flow

### Concepts

- **Session**: one group on one evening. It has a title, 1–N questions
  (optimized for 1–3), and a list of person names.
- **Question**: single choice only. Title, optional Markdown description
  (collapsible on the phone), 2–8 options with short labels. Option order is
  fixed.
- **Session states**: Draft → Open → Ended → Revealed.

| State    | Participants                     | Admin                                                         |
| -------- | -------------------------------- | ------------------------------------------------------------- |
| Draft    | Link shows "not open yet"        | Edit everything                                               |
| Open     | Answer and predict               | Fix text of questions/options only. Add/delete persons        |
| Ended    | Read-only                        | Can go back to Open                                           |
| Revealed | See all answers and predictions  | Can go back to Ended (hides results again)                    |

### Admin

1. Log in with the password from env var `ADMIN_PASSWORD`. Signed session
   cookie. A login is refused ("Too many tries. Wait a minute and try
   again.") while there were 5 wrong passwords in the last minute; refused
   logins do not count. The limit is global, not per address, so a steady
   attacker blocks new logins as long as the attack goes on. Logged-in
   devices are not affected.
2. Home page: list of all sessions, newest first, with state and date.
   Actions: create, duplicate, delete (confirmation, cascade delete).
3. Duplicate copies questions, options, and names. It does not copy answers or
   predictions. Use it to change the structure of an Open session.
4. Create a session: title, questions, options, names. Then set it to Open.
5. Overview (live, polling every 2–3 s): per person two checks,
   "answered" and "predicted". A hint if a person predicted only some people
   ("predicted 8 of 19"). Values are hidden.
6. "Show values" per person shows the data, with the warning "You are a
   participant. This shows the data of X before the reveal."
7. Add persons at any time while Open. Delete a person with a confirmation
   dialog; cascade delete all related data. The overview shows the personal
   code of each claimed name (including a name that left its phone) after a
   "Show code" tap (the page may be on a projector). Release a claimed name
   (for example, the person forgot the code): this clears the device and the
   code, so the next claim is free and gets a new code.
8. End the session at any time, also if some persons are not done.
9. Reveal to all with one button.
10. Download a session in any state as JSON (title, code, state, questions
    with options, persons with their locked answers and their scored
    predictions, and after the reveal the score of each prediction, the
    reference, ranking, predictability and unranked persons) or as CSV (one
    row per predictor, target, question and option: probability in percent,
    whether the predictor set it, and whether it is the target's real answer).
    The predictions are those the scoring uses: every locked predictor about
    every other person with a locked answer to the question, with unset options
    sharing the rest and nothing set counting as uniform; values about persons
    without a locked answer are left out. Drafts, devices and PINs
    are never exported. CSV cells that start with `=`, `+`, `-`, `@`, tab or CR
    get a leading `'`, so spreadsheets do not run them as formulas.
11. The admin participates as a normal person: they open the participant link
    and claim their own name. The admin cookie and the participant cookie are
    separate.
12. Admin UI is mobile-first. In Ended and Revealed the read-only questions
    and persons are collapsed behind "Show questions and persons".

### Participant

1. Open the shared link. One link per session, shown as QR code and as a short
   code that is easy to type (for example `example.org/k7m2p`, no ambiguous
   characters such as `0/O`, `1/l/I`). The code is unique and never reused.
2. Welcome screen. It says: "After the reveal, all answers and predictions are
   visible to the group."
3. Select own name from the list. The server sets a cookie and the name is
   claimed. At the first claim the app creates a 4-digit PIN and shows it
   once prominently ("Remember it to continue on another device"), then in a
   small "You are X · PIN 1234" line on the participant screens. The UI says
   "PIN", never "code", so it is not confused with the session code, and
   "device", never "phone", since some people use a laptop or tablet.
   A claimed name can only be selected with its PIN, on any device; the
   correct PIN moves the name to the new device and the old one loses it.
   After 5 wrong PINs for a name within 10 minutes, that name refuses PINs
   until 10 minutes after the first of them. Names claimed before PINs
   existed get a PIN at their next page load. While the session is Open, a
   "Leave this device" action (confirmation: "Remember PIN 1234 to come back")
   frees the device from the name and shows the name list again; the name
   keeps its PIN and its locked data.
4. **Step 1, answer:** answer all questions. Edit freely, then lock ("this is
   final").
5. **Step 2, predict:** per question, one person per screen (prototype C,
   see [Prototypes](#prototypes)).
   - Header: question tabs, question title, one progress segment per person
     (current, changed, default). Tap a segment to jump to that person.
     A question tab opens that question at its first person still at default.
   - Body: large name, "How did X answer?", one large slider per option with
     the value as large text. Quick buttons: "Likely <option>" (80% on it, the
     rest split evenly) per option, and "No idea" (uniform, marked as
     changed).
   - Footer: "Back", "Next: <name>" (on the last person: "Next question", then
     "Lock predictions"), and "I'm tired, lock now (N left at default)".
   - "Next" is disabled while the total is not 100%.
   - All persons on the list appear, also those who did not answer yet. Own
     name is excluded.
   - Order: random per predictor, stable across reloads. Persons the admin
     adds after the predictor locked their answers are added at the end.
   - Default: uniform distribution.
   - Drafts are saved on the server (debounced, about 1 s), so a reload does
     not lose data.
   - Lock at any time. The predictor can stop early when tired; they are then
     marked as done, with a hint.
6. **After own lock:** a waiting screen shows "Waiting for the reveal" and the
   names with the two checks (same data as the beamer view, polling).
   If the admin adds persons after the predictor locked, a banner shows "2 new
   persons to predict". The predictor can add predictions only for the new
   persons. Locked predictions stay locked. This stops when the session is
   Ended.
7. **After the reveal:** results page (see Results UI).

### Prediction sliders

Follow [`PREDICTION-SLIDERS.md`](PREDICTION-SLIDERS.md). Summary of the rules:

- Each option has a slider and a number field (percent). Two or more sliders
  per person, also for binary questions. In the one-person layout, the large
  value text is the number field (tap to type), styled as text.
- Each value has a `touched` flag. After each edit, the rest
  (`100 − sum of touched`) is split evenly over the untouched values
  (auto-distribute, live during a drag).
- If the total is not 100% (tolerance 0.001), show a warning and a
  **Normalize** button. Never rescale without the click. Lock is not possible
  until all totals are 100%.
- Untouched values are faded.
- Use `decimal.js`. Do not round in state, only in the display.
- Use the "suggested change" column of section 6, not the quirks:
  apply on blur only if the text changed, auto-distribute after an option is
  removed, a per-person "clear" action, clamp during typing.
- Persist only touched values. Run auto-distribute after load.

### Scoring

- Multi-class Brier score per prediction: `Σ (p_option − outcome_option)²`,
  outcome 1 for the real answer, 0 for the others. Range 0 (perfect) to 2.
- Personal score: mean over all scored predictions, over all questions. Lower
  is better.
- Only **locked** data counts. Unlocked drafts are kept when the session ends
  (never scored, never shown in results or to the admin) and come back if the
  host reopens the session.
- Predictions about a person without a locked answer are not scored. No one
  is scored on them.
- A person without locked predictions has no score and is not ranked.
- A missing prediction about a target with a locked answer counts as
  **uniform**. This includes targets the admin added after the predictor
  locked.
- Reference line: the score of a uniform guess (for example 0.5 for 2 options).
- "Most predictable person": the mean score that others got on predictions
  about that person.

### Results UI

Summary first, details on request. This applies to participants and to the
admin. Three tabs (prototype B, see [Prototypes](#prototypes)):

- **Me** (default): score, rank, uniform reference; the 3 biggest misses and
  the 3 best calls; a button to all own predictions (opens own person page).
  A phone without a name (for example a visitor) asks "Who are you?" and
  shows the picked person's Me tab, without a code: all data is public after
  the reveal. The phone keeps the choice; "Not X?" changes it.
- **Group**: answer distribution per question, full ranking (own row
  highlighted, or the picked person's), most and least predictable person.
- **People**: list of all persons sorted by rank, with their answers, rank and
  score. Tap a person: their answers with the mean probability the group gave
  each real answer; their predictions about everyone, per question, as
  distribution bars with the real answer marked and the Brier score.

### Beamer view

- URL: `<session link>/screen`. No login.
- Before the reveal: title, large QR code, short code, names with the two
  checks. Polling.
- After the reveal: answer distribution per question, rank list with the
  reference line, "most predictable person". Change pages with arrow keys or
  click.
- No admin controls on this view.

## Technical requirements

- **Name:** repository, Go module, and Docker image are `predictably`.
- **Language:** UI in English only.
- **Size:** no limit on persons per session. Design the UI for 5–30 persons.

- **Backend:** Go, one binary. JSON API. React build embedded with `embed`.
- **Storage:** SQLite, one file in a Docker volume (`DATA_DIR`).
- **Frontend:** React, Vite, TypeScript (`strict`), Tailwind CSS, `decimal.js`.
  Mobile-first.
- **Live updates:** polling every 2–3 s. No WebSockets or SSE.
- **Deployment:** one multi-stage `Dockerfile`, one container. Env vars
  `ADMIN_PASSWORD`, `DATA_DIR`, `PORT`. No TLS in the app (reverse proxy does
  TLS).
- **Quality, CI, releases, dependencies:** follow
  [engineering-principles.md](engineering-principles.md). Catch as many errors
  as possible with automated checks.

## Edge cases

- Person arrives late: admin adds them while Open. Existing locks stay. Others
  can add predictions for them via the "new persons" banner; else uniform
  applies. To keep a latecomer out of scoring, the admin does not add them.
- Person changes device or clears cookies: they select their name and enter
  their PIN. If they forgot it, the admin reads it from the overview or
  releases the name.
- Several people share one phone: each one leaves the phone after their turn,
  and the next one selects their own name. Leave is possible only while Open.
- Person never answers: others can predict them, but no one is scored on them.
- Person answers but never locks predictions: not ranked; others are still
  scored on predictions about them.
- Admin ends the session while some persons are not done: only locked data
  counts.
- Admin fixes a typo in an Open session: allowed. Structural changes
  (add/remove question or option) are not allowed while Open; use duplicate.
- Admin deletes a person with data: confirmation dialog, then cascade delete.
- Session link not found or deleted: neutral "Session not found" page.
- Draft session link: "not open yet" page.
- Phone reload or sleep: drafts are on the server, no data loss.

## Explicit non-goals

- Personal links or per-person QR codes.
- Real authentication for participants (beyond the name-claim cookie and the
  4-digit PIN).
- Anonymous mode or hidden results after the reveal.
- Per-person reveal.
- An "exclude person from scoring" function.
- Question types other than single choice. Images or file uploads.
- Log score.
- Automatic data deletion, archive state.
- WebSockets or SSE.
- TLS in the app.
- An "I am participant X" setting in the admin view.

## Open questions

### Tag index

- [DEFERRED] Several hosts on one deployment (a super-admin creates events with their own
  admin). Today each group runs its own container.
- [DEFERRED] The same person across sessions (for example a long-term ranking).

## Prototypes

Design canvas (private, owner only):
https://claude.ai/code/artifact/714c70f0-f75f-490e-968a-7d160c5b6660

- Prediction entry: **C · One person at a time** chosen over full cards (A)
  and compact rows (B).
- Results: **B · Tabs** chosen over summary with sections (A) and leaderboard
  first (C).
