# 0003. Polling instead of push

- Status: accepted
- Date: 2026-11-28

## Context

Several screens show live data: the admin overview, the participant waiting
screen and the beamer view. The requirements ask for updates every 2–3 s and
rule out WebSockets and SSE.

## Decision

Clients poll plain JSON `GET` endpoints every 2–3 s. The server keeps no
connection state and pushes nothing.

## Consequences

- Every endpoint is an ordinary request/response, tested with `httptest`
  like any other; reverse proxies need no special configuration.
- Phones that sleep or lose the network recover on the next poll.
- Load is about 30 clients × one request per 2–3 s, which a single SQLite
  connection handles easily. If it ever does not, add caching or `ETag`
  responses before considering push.
- Updates appear with up to 3 s delay, which is acceptable for a meetup.
