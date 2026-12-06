# 0004. Scoring rules

- Status: accepted
- Date: 2026-11-28

## Context

The requirements fix the score: the multi-class Brier score, the mean per
person, locked data only, and a missing prediction counts as uniform. Some
details are left open: how to compute the score without rounding errors, what
the reference line is when questions have different numbers of options, how
ties rank, and who is left out of the ranking. Participants compare scores
with each other, so these details must not change by accident.

## Decision

- **Exact arithmetic.** Probabilities are stored as the decimal strings the
  sliders send (percent, only touched values) and scored with `math/big.Rat`.
  Options without a value share the rest evenly, as the sliders show them.
  Rounding happens only in the display (2 decimals).
- **Brier per prediction:** `Σ (p_option − outcome_option)²` over all options
  of the question, from 0 (perfect) to 2.
- **Which predictions count.** Every predictor with locked predictions gets
  one prediction per target with locked answers, per question. Drafts never
  count, only the values of the predictor's lock (`domain.LockedPredictions`).
  Missing predictions, also about targets the admin added after that lock, are
  a uniform guess. So predicting nothing cannot beat the reference.
- **Personal score:** the mean Brier over all these predictions. A person
  without locked predictions, or with no target to predict, has no score and
  is listed as unranked.
- **Reference line:** the mean over questions of the uniform guess,
  `(k − 1) / k` for `k` options (0.5 for two options).
- **Ranking:** lower is better; equal exact scores share a rank and the next
  rank is skipped (1, 2, 2, 4). Two scores that look equal at 2 decimals may
  still rank differently.
- **Predictability of a person:** the mean Brier of all predictions others
  made about them, ranked the same way. Most predictable = lowest.
- All of this is the pure function `domain.Score`; the app runs it only for
  Revealed sessions.

## Consequences

- Scores are reproducible from the stored data and do not depend on float
  rounding or on the order of the rows.
- The rules are unit-tested in `internal/domain` without a database.
- Changing a rule (for example a log score, or leaving missing predictions
  out) changes every past result shown after a reveal; it needs a new ADR
  that supersedes this one.
