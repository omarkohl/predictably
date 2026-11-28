import Decimal from "decimal.js";

export interface Value {
  probability: Decimal;
  touched: boolean;
}

// One value per option, in option order. Rules: docs/dev/PREDICTION-SLIDERS.md.
export type Distribution = readonly Value[];

export interface StoredValue {
  index: number;
  probability: Decimal;
}

const hundred = new Decimal(100);
const tolerance = new Decimal("0.001");

function clamp(p: Decimal): Decimal {
  return Decimal.min(hundred, Decimal.max(0, p));
}

export function autoDistribute(d: Distribution): Distribution {
  const untouched = d.filter((v) => !v.touched).length;
  if (untouched === 0) return d;
  const rest = hundred.minus(total(d.filter((v) => v.touched)));
  const share = rest.isPos() ? rest.div(untouched) : new Decimal(0);
  return d.map((v) => (v.touched ? v : { probability: share, touched: false }));
}

export function uniform(options: number): Distribution {
  return clear(
    Array.from({ length: options }, () => ({ probability: new Decimal(0), touched: false })),
  );
}

export function setValue(d: Distribution, index: number, probability: Decimal.Value): Distribution {
  const value = { probability: clamp(new Decimal(probability)), touched: true };
  return autoDistribute(d.map((v, i) => (i === index ? value : v)));
}

export function total(d: Distribution): Decimal {
  return d.reduce((sum, v) => sum.plus(v.probability), new Decimal(0));
}

export function isComplete(d: Distribution): boolean {
  return total(d).minus(hundred).abs().lessThan(tolerance);
}

export function normalize(d: Distribution): Distribution {
  const sum = total(d);
  if (sum.isZero()) return d;
  const scale = hundred.div(sum);
  return d.map((v) => ({ ...v, probability: v.probability.mul(scale) }));
}

export function clear(d: Distribution): Distribution {
  return autoDistribute(d.map((v) => ({ ...v, touched: false })));
}

export function likely(options: number, index: number): Distribution {
  const rest = new Decimal(20).div(options - 1);
  return Array.from({ length: options }, (_, i) => ({
    probability: i === index ? new Decimal(80) : rest,
    touched: true,
  }));
}

export function noIdea(options: number): Distribution {
  return uniform(options).map((v) => ({ ...v, touched: true }));
}

export function touchedValues(d: Distribution): StoredValue[] {
  return d.flatMap((v, index) => (v.touched ? [{ index, probability: v.probability }] : []));
}

export function fromTouched(options: number, stored: readonly StoredValue[]): Distribution {
  let d = uniform(options);
  for (const s of stored) {
    if (s.index >= 0 && s.index < options) {
      d = d.map((v, i) =>
        i === s.index ? { probability: clamp(s.probability), touched: true } : v,
      );
    }
  }
  return autoDistribute(d);
}

export function shown(p: Decimal): string {
  return p.toDecimalPlaces(2).toString();
}

export function parsePercent(text: string): Decimal | null {
  const trimmed = text.trim().replace(",", ".");
  if (!/^-?\d+(\.\d*)?$|^-?\.\d+$/.test(trimmed)) return null;
  return clamp(new Decimal(trimmed));
}

// Applying only a changed text keeps a tab through a field with 33.33… from
// marking it touched (§6, suggested change).
export function parseOnBlur(atFocus: string, draft: string): Decimal | null {
  if (draft === atFocus) return null;
  return parsePercent(draft) ?? new Decimal(0);
}

// decimal.js writes tiny values as exponents ("1e-8"), which the server refuses.
export function wire(p: Decimal): string {
  return p.toDecimalPlaces(20).toFixed();
}
