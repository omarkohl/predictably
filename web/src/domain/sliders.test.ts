import Decimal from "decimal.js";
import { describe, expect, it } from "vitest";

import {
  clear,
  fromTouched,
  isComplete,
  likely,
  noIdea,
  normalize,
  parseOnBlur,
  parsePercent,
  setValue,
  shown,
  total,
  touchedValues,
  uniform,
  wire,
  type Distribution,
} from "./sliders";

function view(d: Distribution): string {
  return d.map((v) => `${shown(v.probability)}${v.touched ? "*" : ""}`).join(" / ");
}

describe("sliders: acceptance examples (PREDICTION-SLIDERS.md §5)", () => {
  it("runs examples 1-6 as one sequence", () => {
    const start = uniform(3);
    expect(view(start)).toBe("33.33 / 33.33 / 33.33");
    expect(isComplete(start)).toBe(true);

    const a40 = setValue(start, 0, 40);
    expect(view(a40)).toBe("40* / 30 / 30");
    expect(total(a40).toNumber()).toBe(100);

    const b35 = setValue(a40, 1, 35);
    expect(view(b35)).toBe("40* / 35* / 25");
    expect(isComplete(b35)).toBe(true);

    const c20 = setValue(b35, 2, 20);
    expect(view(c20)).toBe("40* / 35* / 20*");
    expect(total(c20).toNumber()).toBe(95);
    expect(isComplete(c20)).toBe(false);

    const a60 = setValue(c20, 0, 60);
    expect(view(a60)).toBe("60* / 35* / 20*");
    expect(total(a60).toNumber()).toBe(115);
    expect(isComplete(a60)).toBe(false);

    const normalized = normalize(a60);
    expect(view(normalized)).toBe("52.17* / 30.43* / 17.39*");
    expect(isComplete(normalized)).toBe(true);
  });

  it("example 7: setting A to 100 leaves 0 for the untouched rest", () => {
    expect(view(setValue(uniform(3), 0, 100))).toBe("100* / 0 / 0");
  });

  it("example 8, with the suggested change: a value above 100 is clamped while typing", () => {
    const d = setValue(uniform(3), 0, 120);
    expect(view(d)).toBe("100* / 0 / 0");
    expect(isComplete(d)).toBe(true);
  });
});

describe("sliders: totals", () => {
  it("does not count 3 × 33.33 typed by the user as complete", () => {
    const d = setValue(setValue(setValue(uniform(3), 0, 33.33), 1, 33.33), 2, 33.33);
    expect(isComplete(d)).toBe(false);
  });

  it("leaves a total of 0 alone on normalize", () => {
    const zero = setValue(setValue(uniform(2), 0, 0), 1, 0);
    expect(normalize(zero)).toEqual(zero);
  });

  it("keeps fractions in state and rounds only the display", () => {
    const d = uniform(3);
    expect(d[0]?.probability.toString()).toBe("33.333333333333333333");
    expect(shown(new Decimal("12.5"))).toBe("12.5");
    expect(shown(new Decimal("40"))).toBe("40");
  });
});

describe("sliders: quick actions", () => {
  it("'Likely' puts 80% on one option and splits the rest, all touched", () => {
    expect(view(likely(3, 1))).toBe("10* / 80* / 10*");
    expect(view(likely(2, 0))).toBe("80* / 20*");
  });

  it("'No idea' is uniform and marked as changed", () => {
    const d = noIdea(3);
    expect(view(d)).toBe("33.33* / 33.33* / 33.33*");
    expect(isComplete(d)).toBe(true);
  });

  it("'Clear' makes every value untouched again", () => {
    expect(view(clear(setValue(uniform(4), 0, 70)))).toBe("25 / 25 / 25 / 25");
  });
});

describe("sliders: persistence", () => {
  it("stores only touched values and auto-distributes after load", () => {
    const d = setValue(uniform(4), 2, 40);
    const stored = touchedValues(d);
    expect(stored.map((v) => [v.index, v.probability.toString()])).toEqual([[2, "40"]]);

    expect(view(fromTouched(4, stored))).toBe("20 / 20 / 40* / 20");
  });

  it("ignores stored values for options that no longer exist", () => {
    expect(view(fromTouched(2, [{ index: 5, probability: new Decimal(10) }]))).toBe("50 / 50");
  });
});

describe("sliders: number field", () => {
  it("applies each parsable draft while typing, clamped to 0-100", () => {
    expect(parsePercent("42.5")?.toString()).toBe("42.5");
    expect(parsePercent("150")?.toString()).toBe("100");
    expect(parsePercent("-3")?.toString()).toBe("0");
    expect(parsePercent("")).toBeNull();
    expect(parsePercent("4x")).toBeNull();
  });

  it("on blur applies only a changed text; empty or invalid becomes 0", () => {
    expect(parseOnBlur("33.33", "33.33")).toBeNull();
    expect(parseOnBlur("33.33", "50")?.toString()).toBe("50");
    expect(parseOnBlur("33.33", "")?.toString()).toBe("0");
    expect(parseOnBlur("33.33", "abc")?.toString()).toBe("0");
    expect(parseOnBlur("10", "250")?.toString()).toBe("100");
  });
});

describe("sliders: wire format", () => {
  it("sends plain decimals the server accepts, never exponents", () => {
    expect(wire(new Decimal("1e-8"))).toBe("0.00000001");
    expect(wire(new Decimal(100).div(3))).toBe("33.333333333333333333");
    expect(wire(new Decimal(40))).toBe("40");
    expect(wire(new Decimal("1e-25"))).toBe("0");
  });
});
