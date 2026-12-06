import Decimal from "decimal.js";
import { describe, expect, it } from "vitest";

import {
  atDefault,
  distributionOf,
  draftValues,
  firstAtDefault,
  firstAtDefaultIn,
  incomplete,
  loadBoard,
  lockPayload,
  withDistribution,
} from "./predictionBoard";
import { setValue, shown } from "./sliders";

const tea = { id: 1, options: [{ id: 11 }, { id: 12 }] };
const box = { id: 2, options: [{ id: 21 }, { id: 22 }, { id: 23 }] };
const questions = [tea, box];
const targets = [7, 8];

function shownOf(board: ReturnType<typeof loadBoard>, q: typeof tea, target: number) {
  return distributionOf(board, q, target).map((v) => [shown(v.probability), v.touched]);
}

describe("prediction board", () => {
  it("starts uniform for every person and question", () => {
    const board = loadBoard(questions, []);

    expect(shownOf(board, box, 7)).toEqual([
      ["33.33", false],
      ["33.33", false],
      ["33.33", false],
    ]);
    expect(atDefault(board, questions, targets)).toBe(4);
  });

  it("restores saved values as touched and auto-distributes the rest", () => {
    const board = loadBoard(questions, [
      { targetId: 8, questionId: 2, optionId: 22, probability: "40" },
    ]);

    expect(shownOf(board, box, 8)).toEqual([
      ["30", false],
      ["40", true],
      ["30", false],
    ]);
    expect(shownOf(board, box, 7)[0]).toEqual(["33.33", false]);
    expect(atDefault(board, questions, targets)).toBe(3);
  });

  it("ignores saved values for options the question no longer has", () => {
    const board = loadBoard(questions, [
      { targetId: 7, questionId: 1, optionId: 99, probability: "40" },
    ]);

    expect(shownOf(board, tea, 7)).toEqual([
      ["50", false],
      ["50", false],
    ]);
  });

  it("sends only the touched values of one person and question as a draft", () => {
    const d = setValue(distributionOf(loadBoard(questions, []), box, 7), 2, "1e-8");

    expect(draftValues(box, d)).toEqual([{ optionId: 23, probability: "0.00000001" }]);
  });

  it("finds the screens whose total is not 100%", () => {
    let board = loadBoard(questions, []);
    const over = setValue(setValue(distributionOf(board, tea, 8), 0, 70), 1, 70);
    board = withDistribution(board, tea, 8, over);

    expect(incomplete(board, questions, targets)).toEqual([{ question: 0, target: 1 }]);
  });

  it("locks every touched value of the current persons and nothing else", () => {
    let board = loadBoard(questions, [
      { targetId: 9, questionId: 1, optionId: 11, probability: "90" },
    ]);
    board = withDistribution(board, tea, 7, setValue(distributionOf(board, tea, 7), 0, 60));

    expect(lockPayload(board, questions, targets)).toEqual([
      { targetId: 7, questionId: 1, optionId: 11, probability: "60" },
    ]);
  });

  it("opens a question at its first person still at default", () => {
    let board = loadBoard(questions, []);
    expect(firstAtDefaultIn(board, tea, targets)).toBe(0);

    board = withDistribution(board, tea, 7, setValue(distributionOf(board, tea, 7), 0, 60));
    expect(firstAtDefaultIn(board, tea, targets)).toBe(1);
    expect(firstAtDefaultIn(board, box, targets)).toBe(0);

    board = withDistribution(board, tea, 8, setValue(distributionOf(board, tea, 8), 0, 60));
    expect(firstAtDefaultIn(board, tea, targets)).toBe(0);
  });

  it("resumes at the first screen still at default, question by question", () => {
    let board = loadBoard(questions, []);
    expect(firstAtDefault(board, questions, targets)).toEqual({ question: 0, target: 0 });

    for (const t of targets) {
      board = withDistribution(board, tea, t, setValue(distributionOf(board, tea, t), 0, 60));
    }
    expect(firstAtDefault(board, questions, targets)).toEqual({ question: 1, target: 0 });

    for (const t of targets) {
      board = withDistribution(board, box, t, setValue(distributionOf(board, box, t), 0, 60));
    }
    expect(firstAtDefault(board, questions, targets)).toEqual({ question: 0, target: 0 });
  });

  it("keeps decimals exactly as stored", () => {
    const board = loadBoard(questions, [
      { targetId: 7, questionId: 1, optionId: 11, probability: "33.333333333333333333" },
    ]);

    expect(
      distributionOf(board, tea, 7)[0]?.probability.equals(new Decimal("33.333333333333333333")),
    ).toBe(true);
  });
});
