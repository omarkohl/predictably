import Decimal from "decimal.js";

import type { StoredPrediction } from "./predictionBoard";
import { fromTouched, shown } from "./sliders";

export interface ValuesQuestion {
  id: number;
  title: string;
  options: readonly { id: number; label: string }[];
}

export interface QuestionValues {
  id: number;
  title: string;
  answer: string | null;
  predictions: {
    targetId: number;
    name: string;
    parts: { label: string; percent: string }[];
  }[];
}

export function questionValues(
  questions: readonly ValuesQuestion[],
  persons: readonly { id: number; name: string }[],
  answers: readonly { questionId: number; optionId: number }[],
  predictions: readonly StoredPrediction[],
): QuestionValues[] {
  return questions.map((q) => {
    const chosen = answers.find((a) => a.questionId === q.id);
    return {
      id: q.id,
      title: q.title,
      answer: q.options.find((o) => o.id === chosen?.optionId)?.label ?? null,
      predictions: persons.flatMap((p) => {
        const set = predictions.filter((v) => v.questionId === q.id && v.targetId === p.id);
        if (set.length === 0) return [];
        const d = fromTouched(
          q.options.length,
          set.map((v) => ({
            index: q.options.findIndex((o) => o.id === v.optionId),
            probability: new Decimal(v.probability),
          })),
        );
        return [
          {
            targetId: p.id,
            name: p.name,
            parts: q.options.map((o, i) => ({
              label: o.label,
              percent: shown(d[i]?.probability ?? new Decimal(0)),
            })),
          },
        ];
      }),
    };
  });
}
