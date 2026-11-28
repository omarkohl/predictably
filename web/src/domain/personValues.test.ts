import { describe, expect, it } from "vitest";

import { questionValues } from "./personValues";

const questions = [
  {
    id: 1,
    title: "Tea or coffee?",
    options: [
      { id: 11, label: "Tea" },
      { id: 12, label: "Coffee" },
      { id: 13, label: "Neither" },
    ],
  },
  {
    id: 2,
    title: "One box or two?",
    options: [
      { id: 21, label: "One box" },
      { id: 22, label: "Two boxes" },
    ],
  },
];
const persons = [
  { id: 7, name: "Ana" },
  { id: 8, name: "Ben" },
  { id: 9, name: "Cem" },
];

describe("questionValues", () => {
  it("shows the answer and each prediction as a full distribution, in person order", () => {
    const got = questionValues(
      questions,
      persons,
      [{ questionId: 1, optionId: 12 }],
      [
        { targetId: 9, questionId: 1, optionId: 13, probability: "33.333333333333333333" },
        { targetId: 8, questionId: 1, optionId: 11, probability: "50" },
      ],
    );

    expect(got).toEqual([
      {
        id: 1,
        title: "Tea or coffee?",
        answer: "Coffee",
        predictions: [
          {
            targetId: 8,
            name: "Ben",
            parts: [
              { label: "Tea", percent: "50" },
              { label: "Coffee", percent: "25" },
              { label: "Neither", percent: "25" },
            ],
          },
          {
            targetId: 9,
            name: "Cem",
            parts: [
              { label: "Tea", percent: "33.33" },
              { label: "Coffee", percent: "33.33" },
              { label: "Neither", percent: "33.33" },
            ],
          },
        ],
      },
      { id: 2, title: "One box or two?", answer: null, predictions: [] },
    ]);
  });

  it("leaves out predictions about persons no longer in the list", () => {
    const got = questionValues(
      questions,
      persons,
      [],
      [{ targetId: 99, questionId: 2, optionId: 21, probability: "10" }],
    );

    expect(got[1]?.predictions).toEqual([]);
  });
});
