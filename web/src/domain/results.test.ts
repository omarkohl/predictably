import { describe, expect, it } from "vitest";

import {
  answerLine,
  extremes,
  names,
  percent,
  rankingRows,
  rankText,
  scaleMax,
  score,
  screenPages,
  verdict,
} from "./results";

describe("score", () => {
  it.each([
    [0, "0.00"],
    [7 / 24, "0.29"],
    [2, "2.00"],
  ])("shows %d as %j", (n, shown) => {
    expect(score(n)).toBe(shown);
  });
});

describe("percent", () => {
  it.each([
    [100, "100%"],
    [100 / 3, "33%"],
    [0, "0%"],
    [0.2, "<1%"],
    [99.7, ">99%"],
  ])("shows %d as %j", (p, shown) => {
    expect(percent(p)).toBe(shown);
  });
});

describe("verdict", () => {
  it("is better below the reference, by the shown difference", () => {
    expect(verdict(7 / 24, 7 / 12)).toEqual({ kind: "better", by: "0.29" });
  });
  it("is worse above the reference", () => {
    expect(verdict(0.75, 0.5)).toEqual({ kind: "worse", by: "0.25" });
  });
  it("is the same when the shown scores are equal", () => {
    expect(verdict(0.501, 0.5)).toEqual({ kind: "same", by: "0.00" });
  });
});

describe("rankText", () => {
  const ranks = [1, 2, 2, 4];
  it("names the rank out of all ranked persons", () => {
    expect(rankText(1, ranks)).toBe("Rank 1 of 4");
  });
  it("says when a rank is shared", () => {
    expect(rankText(2, ranks)).toBe("Rank 2 of 4 (shared)");
  });
});

describe("scaleMax", () => {
  it("is at least 1", () => {
    expect(scaleMax(0.29, 0.58)).toBe(1);
  });
  it("grows in steps of 0.5 to fit the largest value", () => {
    expect(scaleMax(1.2, 0.5)).toBe(1.5);
    expect(scaleMax(2, 0.5)).toBe(2);
  });
});

describe("extremes", () => {
  const p = (name: string, rank: number) => ({ name, rank });
  it("names the most and the least predictable persons", () => {
    expect(extremes([p("Ben", 1), p("Ana", 2), p("Cem", 3)])).toEqual({
      most: ["Ben"],
      least: ["Cem"],
    });
  });
  it("keeps everyone who shares the first or the last rank", () => {
    expect(extremes([p("Ben", 1), p("Ana", 2), p("Cem", 2)])).toEqual({
      most: ["Ben"],
      least: ["Ana", "Cem"],
    });
  });
  it("has no least predictable when everyone shares the first rank", () => {
    expect(extremes([p("Ben", 1), p("Ana", 1)])).toEqual({ most: ["Ben", "Ana"], least: [] });
    expect(extremes([])).toEqual({ most: [], least: [] });
  });
});

describe("names", () => {
  it.each([
    [["Ana"], "Ana"],
    [["Ana", "Ben"], "Ana and Ben"],
    [["Ana", "Ben", "Cem"], "Ana, Ben and Cem"],
  ])("joins %j as %j", (list, joined) => {
    expect(names(list)).toBe(joined);
  });
});

describe("answerLine", () => {
  it("joins the answers and skips unanswered questions", () => {
    expect(answerLine(["Tea", "", "One box"])).toBe("Tea · One box");
  });

  it("says so when nothing was answered", () => {
    expect(answerLine(["", ""])).toBe("No answers");
  });
});

describe("rankingRows", () => {
  const p = (name: string, s: number) => ({ personId: s, name, score: s, rank: 1 });

  it("puts the reference line before the first score at or above it", () => {
    expect(rankingRows([p("Ana", 0.2), p("Ben", 0.5), p("Cem", 0.9)], 0.5)).toEqual([
      { kind: "person", person: p("Ana", 0.2) },
      { kind: "reference" },
      { kind: "person", person: p("Ben", 0.5) },
      { kind: "person", person: p("Cem", 0.9) },
    ]);
  });

  it("puts it last when everyone beat it", () => {
    expect(rankingRows([p("Ana", 0.2)], 0.5).at(-1)).toEqual({ kind: "reference" });
  });
});

describe("screenPages", () => {
  const results = {
    questions: [{ questionId: 1 }, { questionId: 2 }],
    predictability: [{ personId: 1 }],
  };

  it("shows each question, then the most predictable person, then the ranking", () => {
    expect(screenPages(results).map((page) => page.kind)).toEqual([
      "answers",
      "answers",
      "predictable",
      "ranking",
    ]);
  });

  it("leaves out the most predictable person when nobody was predicted", () => {
    expect(screenPages({ ...results, predictability: [] }).map((page) => page.kind)).toEqual([
      "answers",
      "answers",
      "ranking",
    ]);
  });
});
