import Decimal from "decimal.js";

import {
  fromTouched,
  isComplete,
  touchedValues,
  uniform,
  wire,
  type Distribution,
} from "./sliders";

export interface BoardQuestion {
  id: number;
  options: readonly { id: number }[];
}

export interface StoredPrediction {
  targetId: number;
  questionId: number;
  optionId: number;
  probability: string;
}

export interface Screen {
  question: number;
  target: number;
}

// Only screens the predictor changed or restored are stored; the rest are uniform.
export type Board = ReadonlyMap<string, Distribution>;

function key(questionId: number, targetId: number): string {
  return `${String(targetId)}:${String(questionId)}`;
}

export function loadBoard(
  questions: readonly BoardQuestion[],
  stored: readonly StoredPrediction[],
): Board {
  const board = new Map<string, Distribution>();
  for (const q of questions) {
    const targets = new Set(stored.filter((p) => p.questionId === q.id).map((p) => p.targetId));
    for (const target of targets) {
      const touched = stored
        .filter((p) => p.questionId === q.id && p.targetId === target)
        .map((p) => ({
          index: q.options.findIndex((o) => o.id === p.optionId),
          probability: new Decimal(p.probability),
        }));
      board.set(key(q.id, target), fromTouched(q.options.length, touched));
    }
  }
  return board;
}

export function distributionOf(board: Board, q: BoardQuestion, targetId: number): Distribution {
  return board.get(key(q.id, targetId)) ?? uniform(q.options.length);
}

export function withDistribution(
  board: Board,
  q: BoardQuestion,
  targetId: number,
  d: Distribution,
): Board {
  return new Map(board).set(key(q.id, targetId), d);
}

export function draftValues(
  q: BoardQuestion,
  d: Distribution,
): { optionId: number; probability: string }[] {
  return touchedValues(d).flatMap((v) => {
    const option = q.options[v.index];
    return option === undefined ? [] : [{ optionId: option.id, probability: wire(v.probability) }];
  });
}

interface Slot extends Screen {
  d: Distribution;
}

function slots(board: Board, questions: readonly BoardQuestion[], targets: readonly number[]) {
  return questions.flatMap((q, question) =>
    targets.map((t, target): Slot => ({ question, target, d: distributionOf(board, q, t) })),
  );
}

function screenOf(s: Slot): Screen {
  return { question: s.question, target: s.target };
}

function isDefault(d: Distribution): boolean {
  return d.every((v) => !v.touched);
}

export function atDefault(
  board: Board,
  questions: readonly BoardQuestion[],
  targets: readonly number[],
): number {
  return slots(board, questions, targets).filter((s) => isDefault(s.d)).length;
}

export function incomplete(
  board: Board,
  questions: readonly BoardQuestion[],
  targets: readonly number[],
): Screen[] {
  return slots(board, questions, targets)
    .filter((s) => !isComplete(s.d))
    .map(screenOf);
}

export function firstAtDefault(
  board: Board,
  questions: readonly BoardQuestion[],
  targets: readonly number[],
): Screen {
  const found = slots(board, questions, targets).find((s) => isDefault(s.d));
  return found === undefined ? { question: 0, target: 0 } : screenOf(found);
}

export function firstAtDefaultIn(
  board: Board,
  question: BoardQuestion,
  targets: readonly number[],
): number {
  return Math.max(
    0,
    targets.findIndex((t) => isDefault(distributionOf(board, question, t))),
  );
}

export function lockPayload(
  board: Board,
  questions: readonly BoardQuestion[],
  targets: readonly number[],
): StoredPrediction[] {
  return questions.flatMap((q) =>
    targets.flatMap((targetId) =>
      draftValues(q, distributionOf(board, q, targetId)).map((v) => ({
        targetId,
        questionId: q.id,
        ...v,
      })),
    ),
  );
}
