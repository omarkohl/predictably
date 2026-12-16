# Plan: Predictably v1 follow-ups

Close the gaps left after v1 between what is built and
[docs/dev/requirements.md](../../docs/dev/requirements.md) (authoritative) and
[docs/dev/engineering-principles.md](../../docs/dev/engineering-principles.md), following
[AGENTS.md](../../AGENTS.md).

Rules for every step:

- One coherent commit per step. TDD where it has behaviour. `make precommit` passes.
  `CHANGELOG.md` entry under `[Unreleased]` only for changes people who run the app notice.
- No GitHub issues exist: no issue footer.
- If a tool cannot run in the environment, record it in PROGRESS.md and the commit message.
- Decisions the requirements, this plan and the ADRs do not settle: record under "Questions
  (owner)" in PROGRESS.md, choose the simplest option that is easy to change, and continue.

## Steps

- [ ] 14 `make dev` seed data: one session in each state (engineering-principles §1),
      deterministic, created through the app's use cases, dev only (never in the image or the
      production binary).
- [ ] 15 ADR 0004 scoring rules (engineering-principles §8 lists it among the first ADRs), and
      tick the engineering-principles checklist where it holds.

## Blocked

- 16 Upgrade test with a seeded v0.1.0 database file that a test migrates and reads
  (engineering-principles §4, "from the first release on"). Waits for the owner to tag v0.1.0.

## Next steps

None.
