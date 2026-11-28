# Prediction sliders: behaviour and re-implementation guide

How a participant distributes 100% over several outcomes. This describes what the
code does today, so that another project can build the same UX.

Sources: `src/domain/predictions.ts`, `src/components/PredictionsGrid.tsx`,
`src/components/NumberInput.tsx`.

## 1. Core idea

- Each outcome has one slider and one number field. Both show the same value.
- **Sliders are not linked.** A value that the user set never moves by itself.
- Each value has a `touched` flag:
  - `touched = false`: placeholder. The app can rewrite it at any time.
  - `touched = true`: the user set it. Only the user (or Normalize) changes it.
- After each edit, the unassigned rest (`100 − sum of touched`) is split evenly
  over the untouched values (**auto-distribute**).
- If the total is not 100%, show a warning and a **Normalize** button. Never
  rescale without that click.

## 2. Data model

```ts
interface Prediction {
  participantId: string
  outcomeId: string
  probability: Decimal // percent, 0-100, not rounded in state
  touched: boolean
}
```

State is a flat list with one entry per participant × outcome. All rules apply
to one participant at a time. All math uses
[decimal.js](https://github.com/MikeMcl/decimal.js) with default settings
(20 significant digits).

## 3. Rules

### Set a value (slider or number field)

1. Store the value and set `touched = true`.
2. Auto-distribute for that participant.

```ts
function setPrediction(all, participantId, outcomeId, probability) {
  const updated = { participantId, outcomeId, probability, touched: true }
  const index = all.findIndex(p => p.participantId === participantId && p.outcomeId === outcomeId)
  const next = index >= 0 ? all.map((p, i) => (i === index ? updated : p)) : [...all, updated]
  return autoDistribute(next, participantId)
}
```

### Auto-distribute

```ts
function autoDistribute(all, participantId) {
  const own = all.filter(p => p.participantId === participantId)
  const untouched = own.filter(p => !p.touched)
  if (untouched.length === 0) return all

  const touchedTotal = own
    .filter(p => p.touched)
    .reduce((sum, p) => sum.plus(p.probability), new Decimal(0))
  const remaining = new Decimal(100).minus(touchedTotal)
  const share = remaining.isPos() ? remaining.div(untouched.length) : new Decimal(0)

  return all.map(p =>
    p.participantId === participantId && !p.touched ? { ...p, probability: share } : p
  )
}
```

- It runs on every change, so the other sliders move live during a drag.
- The old values of untouched entries do not matter. They are overwritten.
- If the touched values reach or exceed 100, untouched values become 0.
- If all values are touched, nothing moves.

### Complete total

A total is complete if `|total − 100| < 0.001`. The tolerance absorbs results
such as `3 × 33.333333333333333333`. User input such as `3 × 33.33 = 99.99` is
**not** complete.

### Normalize

Scales all values of one participant by `100 / total`.

```ts
function normalize(all, participantId, outcomes) {
  const ids = new Set(outcomes.map(o => o.id))
  const isOwn = p => p.participantId === participantId && ids.has(p.outcomeId)
  const total = all.filter(isOwn).reduce((sum, p) => sum.plus(p.probability), new Decimal(0))
  if (total.isZero()) return all

  const scale = new Decimal(100).div(total)
  return all.map(p => (isOwn(p) ? { ...p, probability: p.probability.mul(scale) } : p))
}
```

- Proportions stay the same. `25 / 25 / 25` becomes three times `33.33…`.
- `touched` flags do not change. An untouched value is still overwritten by the
  next auto-distribute.
- Values are not rounded; only the display is. The original function also has a
  step that spreads a rounding rest in 0.01 steps. It runs only if the rest
  exceeds 0.001, which does not happen at this precision, so it is omitted here.
- If the total is 0, the button does nothing.

### Add or remove participants and outcomes

| Event              | Result                                                                                                           |
| ------------------ | ---------------------------------------------------------------------------------------------------------------- |
| Initial state      | Even split, all untouched                                                                                        |
| Add participant    | Even split for the new participant, all untouched                                                                |
| Add outcome        | New entry is untouched; every participant is auto-distributed. If the touched values already give 100, it gets 0 |
| Remove outcome     | Its entries are deleted. **No auto-distribute** (see quirks)                                                     |
| Remove participant | Its entries are deleted                                                                                          |

After each change of participants or outcomes, create the missing entries
(`probability = 0`, `touched = false`). Only if something was missing, run
auto-distribute for all participants (`fillMissingPredictions`). Return the same
list if nothing was missing, to prevent an update loop.

Removing an outcome asks for confirmation if the user renamed it or set a value
for it. The app allows 2 to 8 outcomes and participants.

## 4. UI

One card per participant:

```
Name
Yes   ───────●──────────  [ 40    ] %
No    ──────●───────────  [ 30    ] %
Maybe ──────●───────────  [ 30    ] %     (faded = untouched)
Total: 100%            [warning text] [Normalize]
```

### Slider

- Native `<input type="range" min="0" max="100" step="1">`, controlled, default
  browser styling.
- Updates on each `input` event (React `onChange`), not on release.
- Untouched: 40% opacity.
- A fractional state value such as 33.33… stays in state. The browser snaps only
  the thumb to 33.
- A click that does not move the thumb fires no event, so the value stays
  untouched.
- Height 32 px (touch target), takes all free width, pointer cursor.

### Number field

`<input type="number" min="0" max="100" step="1">`. It accepts decimals.

| Event       | Behaviour                                                                                                 |
| ----------- | --------------------------------------------------------------------------------------------------------- |
| Not focused | Shows the value rounded to 2 decimals, without trailing zeros                                             |
| Focus       | Copies that text into a local draft and selects all                                                       |
| Typing      | Shows the draft. Each parsable draft is applied at once (touched + auto-distribute). No clamping          |
| Blur        | Empty or invalid becomes 0. Clamp to 0-100. Apply only if it differs from the state value. Drop the draft |

The local draft is necessary. Without it, auto-formatting disturbs typing.

Untouched: gray text.

### Total and warning

- `Total: X%`, rounded to 2 decimals.
- If not complete: amber, bold total, the text "Probabilities must sum to 100%"
  and a **Normalize** button. This applies below and above 100.

### Layout and accessibility

- Row: label (80 px, 128 px from the 640 px breakpoint, wraps), slider
  (flexible), number field (48 px / 96 px), `%`.
- Slider and number field have the accessible name
  `<participant> probability for <outcome>`. The role (`slider`, `spinbutton`)
  tells them apart.

## 5. Acceptance examples

Three outcomes A / B / C. `*` = touched. Examples 1-5 are one sequence.

| #   | Action                                        | Result                   | Total                                       |
| --- | --------------------------------------------- | ------------------------ | ------------------------------------------- |
| 1   | Start                                         | 33.33 / 33.33 / 33.33    | 100                                         |
| 2   | Set A = 40                                    | 40* / 30 / 30            | 100                                         |
| 3   | Set B = 35                                    | 40* / 35* / 25           | 100                                         |
| 4   | Set C = 20                                    | 40* / 35* / 20*          | 95, warning                                 |
| 5   | Set A = 60                                    | 60* / 35* / 20*          | 115, warning                                |
| 6   | Normalize                                     | 52.17* / 30.43* / 17.39* | 100 (shows rounded parts that add to 99.99) |
| 7   | From start: set A = 100                       | 100* / 0 / 0             | 100                                         |
| 8   | From start: set A = 120 (typing, before blur) | 120* / 0 / 0             | 120, warning                                |

## 6. Quirks of the current implementation

For an identical UX, keep them. Otherwise, use the suggested change.

| Quirk                                                                                                                                                                               | Suggested change                                                     |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| Tabbing through a field with a fraction (33.33…) applies the rounded 33.33 and marks it touched, with no edit by the user. The blur compares the rounded draft with the exact value | On blur, apply only if the draft text differs from the text at focus |
| Removing an outcome does not redistribute. Even an all-untouched distribution then shows a warning                                                                                  | Auto-distribute after removal                                        |
| A touched value cannot become untouched again                                                                                                                                       | Add a per-participant "clear" action                                 |
| Typing a value above 100 is applied until blur                                                                                                                                      | Clamp during typing                                                  |
| `SPECIFICATION.md` says "auto-distribute on blur". The code does it on each change                                                                                                  | Follow the code                                                      |

If you persist state, store only touched values and run auto-distribute after
load, as the share URL here does.

## 7. Variant: linked sliders

Not used for data entry. The "Why report honestly?" explorer uses it
(`shiftPrediction`): one slider moves, and the **other** values are scaled so the
total stays 100.

```
other_new = other_old × (100 − moved) / sum(others_old)
```

If all others are 0, split `100 − moved` evenly. This ignores `touched`.
