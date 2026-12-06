# Plan: Predictably v0.2 (owner TODO and review)

Close the owner's TODO (2026-12-03) and the review findings, following
[docs/dev/requirements.md](../../docs/dev/requirements.md) (authoritative),
[docs/dev/engineering-principles.md](../../docs/dev/engineering-principles.md) and
[AGENTS.md](../../AGENTS.md). Each step changes requirements.md in its own commit where the
behaviour changes.

Rules for every step:

- One coherent commit per step. TDD where it has behaviour. `make precommit` passes.
  `CHANGELOG.md` entry under `[Unreleased]` only for changes people who run the app notice.
- No GitHub issues exist: no issue footer.
- If a tool cannot run in the environment, record it in PROGRESS.md and the commit message.
- Decisions the requirements, this plan and the ADRs do not settle: record under "Questions
  (owner)" in PROGRESS.md, choose the simplest option that is easy to change, and continue.

## Steps

- [x] 14 `make dev` seed data. 15 ADR 0004 scoring rules.
- [ ] 17 **Predict everyone**: targets are all persons except self (the predictor still locks own
  answers first). No "did not answer yet" warning at lock. Order: random per predictor; persons
  the admin adds after the predictor locked answers go at the end. "New persons" banner = persons
  added after the predictor locked predictions. Scoring unchanged: predictions about a person
  without a locked answer are not scored. Update requirements (participant step 5, 6, edge cases).
- [ ] 18 **Personal code**: at the first claim of a name the app creates a 4-digit code (injected
  `Random`) and shows it once prominently ("Remember it to continue on another phone") and later
  in a small "You are X · code 1234" line. A name that has a code can only be claimed with it,
  on any device; a correct code moves the name to the new device (the old one loses it). Wrong
  codes: at most 5 per name per 10 min (injected `Clock`, in memory). Admin overview shows each
  code. Admin "Release" clears device and code (next claim is free, new code). Persons claimed
  before the upgrade get a code at their next session load. Update requirements (participant 3,
  edge cases, non-goals).
- [ ] 19 **Leave**: participant action "Leave this phone" (confirmation shows the code) frees the
  device from the name, for shared phones. Locked data stays locked.
- [ ] 20 **Results for anyone**: after the reveal, a visitor without a name gets "Who are you?" on
  the Me tab and picks a name (no code, no claim: all data is public after the reveal). Choice is
  kept on the device (local storage) and can be changed.
- [ ] 21 **Admin login limit**: at most 5 failed logins per minute (global, in memory, injected
  `Clock`); then 429 with a "try again in a minute" message. Valid cookies are unaffected.
- [ ] 22 **Keep drafts when ending**: Ended keeps unlocked drafts (still never scored or shown in
  results); Reopen brings them back. Update requirements (Scoring) and ADR 0004 if it says so.
- [ ] 23 **Desktop layout**: admin shell wider (about `max-w-6xl`); session page in two columns
  from `lg` (state, overview, results left; editor right); sessions list as a grid; participant
  results and person pages wider from `lg` (Group: ranking and distributions side by side;
  People: grid). Join, answer and predict stay phone width, centred. Styling only: no tests.
- [ ] 24 **Collapse read-only editor**: in Ended and Revealed the admin page hides the disabled
  form behind "Show questions and persons".
- [ ] 25 **Export**: admin downloads a session as JSON (questions, persons, locked answers and
  predictions, scores when Revealed) and as CSV (one row per predictor, target, question, option:
  probability and real answer). Any state, locked data only. Remove [DEFERRED] from requirements.

## Blocked

- 16 Upgrade test with a seeded v0.1.0 database file that a test migrates and reads
  (engineering-principles §4, "from the first release on"). Waits for the owner to tag v0.1.0.

## Next steps

None.
