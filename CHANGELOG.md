# Changelog

All notable changes for people who run Predictably and host meetups. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions
follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Personal PINs**: each participant gets a 4-digit PIN when they pick their
  name, and can continue on another device with it or leave a shared device to
  the next person; the host sees every PIN.
- **Results for everyone**: after the reveal, anyone with the link can pick a
  name to see that person's score, even on a device that never joined.
- **Login limit**: after 5 wrong admin passwords within a minute, logins pause
  for a minute; hosts already logged in are not affected.
- **Download a session**: the host can save the answers, predictions and
  scores of a session as JSON or CSV.
- **Copy the session link**: a "Copy link" button on the session page puts the
  join link on the clipboard, for example to share it in a chat group.

### Changed

- **Reopen keeps drafts**: answers and predictions that were not locked are no
  longer deleted when a session ends.
- **Predict everyone**: participants predict every other person on the list
  right away, without waiting for them to answer; the "new persons" banner now
  shows only people the host adds later.
- **Desktop layout**: on a laptop the admin pages and the results use the full
  width, with the session editor beside the state and overview.
- **Shorter session page after the end**: the read-only questions and persons
  are folded away behind "Show questions and persons".
- **Device, not phone**: texts no longer assume a phone, since some
  participants use a laptop or tablet.
- **Pointer on everything clickable**: the mouse pointer now changes on every
  button, not only on links.
- **Trash icon for delete**: the buttons that remove a person, question or
  option show a trash can instead of an X.
- **Type right away**: the session code field on the home page and the admin
  password field are ready for typing when the page opens.
- **Question tabs continue where you left off**: switching to another question
  opens the first person not predicted yet there, not always the first person.
- **Desktop layout for participants**: on a laptop the questions show side by
  side and the prediction sliders are wider.

## [0.1.0] - 2026-11-28

The first release: everything a host needs to run a Predictably evening.

### Added

- **Docker image**: Predictably runs as one small container that keeps its data
  in one volume; releases are published for x86 and ARM servers.
- **Admin login**: the host logs in at `/admin` with the `ADMIN_PASSWORD` and
  stays logged in on that device for 30 days or until logging out.
- **Sessions**: the host creates, edits, duplicates and deletes sessions with
  questions, options and names on the phone; each session gets a short code.
- **Session states**: the host opens, ends and reveals a session, and can step
  back; while open, typos can be fixed and people added or removed.
- **Joining**: participants open the link or type the code, read the welcome
  note and pick their name; a name is kept for that phone until the host
  releases it.
- **Answering**: participants answer every question on their phone, read
  question descriptions on request, and lock their answers once they are sure;
  choices survive reloads and short connection drops.
- **Predicting**: after locking their answers, participants guess how each
  other person answered, one person per screen with sliders and quick buttons,
  and lock when done or tired; drafts survive reloads.
- **Waiting for the reveal**: after locking, participants see who has answered
  and predicted, and can still predict people who answer later until the
  session ends.
- **Live overview for the host**: the session page shows who has answered and
  predicted, updated every few seconds; one person's answers and predictions
  appear only when the host asks for them.
- **Results**: after the reveal, participants see their score against a "no
  idea" guess, best and worst calls, the ranking, the most predictable person,
  and each person's answers and predictions; the host sees the same.
- **Beamer view**: a projector screen, linked from the session page, shows the
  QR code, the code and who is done; after the reveal, the answers, the most
  predictable person and the ranking, page by page.
- **Guide for hosts**: the README explains the settings, HTTPS, backups and
  how to run an evening step by step.
