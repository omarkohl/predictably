import { useEffect, useId, useRef, useState } from "react";

import type {
  PersonAnswer,
  PersonResults,
  PredictionCall,
  QuestionPredictions,
  Results,
} from "../api/types.gen";
import { percent, rankText, score } from "../domain/results";

type Load = { kind: "loading" } | { kind: "failed" } | { kind: "ready"; person: PersonResults };

export function PersonPage({
  load: loadPerson,
  personId,
  results,
  meId,
  backLabel,
  onBack,
}: {
  load: (personId: number) => Promise<PersonResults>;
  personId: number;
  results: Results;
  meId?: number | undefined;
  backLabel: string;
  onBack: () => void;
}) {
  const [load, setLoad] = useState<Load>({ kind: "loading" });
  const [attempt, setAttempt] = useState(0);
  const heading = useRef<HTMLHeadingElement>(null);
  const top = useRef<HTMLButtonElement>(null);
  const row = results.people.find((p) => p.personId === personId);
  const name = `${row?.name ?? ""}${personId === meId ? " (you)" : ""}`;

  useEffect(() => {
    top.current?.scrollIntoView({ block: "nearest" });
    heading.current?.focus({ preventScroll: true });
  }, [personId]);

  const known = row !== undefined;
  useEffect(() => {
    if (!known) return;
    let current = true;
    loadPerson(personId).then(
      (person) => {
        if (current) setLoad({ kind: "ready", person });
      },
      () => {
        if (current) setLoad({ kind: "failed" });
      },
    );
    return () => {
      current = false;
    };
  }, [loadPerson, personId, attempt, known]);

  const back = (
    <button
      ref={top}
      type="button"
      onClick={onBack}
      className="-ml-2 flex h-12 items-center gap-1 self-start rounded-lg px-2 font-semibold text-indigo-700"
    >
      <span aria-hidden="true" className="text-2xl leading-none">
        ‹
      </span>
      {backLabel}
    </button>
  );

  if (row === undefined) {
    return (
      <>
        {back}
        <p className="text-slate-700">This person is not part of the session.</p>
      </>
    );
  }
  return (
    <>
      {back}
      <div className="flex flex-col gap-1">
        <h2 ref={heading} tabIndex={-1} className="text-3xl font-bold break-words outline-none">
          {name}
        </h2>
        <p className="text-slate-600 tabular-nums">
          {row.scored
            ? `${rankText(
                row.rank,
                results.ranking.map((r) => r.rank),
              )} · score ${score(row.score)}`
            : "No score, not ranked"}
        </p>
      </div>
      {load.kind === "loading" && <p className="text-slate-600">Loading…</p>}
      {load.kind === "failed" && (
        <>
          <p role="alert" className="font-medium text-red-700">
            Could not load {row.name}'s results. Check your connection.
          </p>
          <button
            type="button"
            onClick={() => {
              setLoad({ kind: "loading" });
              setAttempt((n) => n + 1);
            }}
            className="h-12 rounded-lg border border-slate-300 font-semibold text-slate-700"
          >
            Try again
          </button>
        </>
      )}
      {load.kind === "ready" && (
        <>
          <Answers name={row.name} answers={load.person.answers} />
          <Predictions name={row.name} questions={load.person.predictions} />
        </>
      )}
    </>
  );
}

function Answers({ name, answers }: { name: string; answers: readonly PersonAnswer[] }) {
  const id = useId();
  return (
    <section className="flex flex-col gap-2">
      <h3 id={id} className="text-lg font-bold">
        {name}'s answers
      </h3>
      <ul aria-labelledby={id} className="grid grid-cols-1 gap-2 @3xl:grid-cols-2 @4xl:grid-cols-3">
        {answers.map((a) => (
          <li key={a.questionId} className="flex flex-col gap-1 rounded-xl bg-slate-50 p-3">
            <span className="text-sm break-words text-slate-600">{a.questionTitle}</span>
            <span className="text-lg font-semibold break-words">
              {a.answered ? a.answer : "No answer"}
            </span>
            {a.answered && (
              <span className="text-sm text-slate-700">
                {a.predicted
                  ? `The group gave it ${percent(a.groupProbability)} on average`
                  : "Nobody predicted this answer"}
              </span>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

function Predictions({
  name,
  questions,
}: {
  name: string;
  questions: readonly QuestionPredictions[];
}) {
  return (
    <section className="flex flex-col gap-4">
      <h3 className="text-lg font-bold">{name}'s predictions</h3>
      {questions.length === 0 && (
        <p className="text-slate-600">{name} has no scored predictions.</p>
      )}
      {questions.map((q) => (
        <Question key={q.questionId} name={name} question={q} />
      ))}
    </section>
  );
}

function Question({ name, question }: { name: string; question: QuestionPredictions }) {
  const id = useId();
  return (
    <div className="flex flex-col gap-2">
      <h4 id={id} className="font-semibold break-words">
        {question.title}
      </h4>
      <ul aria-labelledby={id} className="grid grid-cols-1 gap-3 @3xl:grid-cols-2 @3xl:items-start">
        {question.calls.map((c) => (
          <Call key={c.targetId} name={name} question={question.title} call={c} />
        ))}
      </ul>
    </div>
  );
}

function Call({ name, question, call }: { name: string; question: string; call: PredictionCall }) {
  return (
    <li className="flex flex-col gap-2 rounded-xl border border-slate-200 p-3">
      <p className="flex items-baseline justify-between gap-3">
        <span className="min-w-0 break-words">
          <span className="font-semibold">{call.targetName}</span> answered{" "}
          <span className="font-semibold">{call.answer}</span>
        </span>
        <span className="shrink-0 text-sm text-slate-600 tabular-nums">
          score <span className="text-base font-bold text-slate-900">{score(call.score)}</span>
        </span>
      </p>
      <ul
        aria-label={`${name} about ${call.targetName} · ${question}`}
        className="flex flex-col gap-1"
      >
        {call.options.map((o) => {
          const real = o.optionId === call.answerId;
          return (
            <li
              key={o.optionId}
              className={`relative flex items-center justify-between gap-3 overflow-hidden rounded-lg px-3 py-1.5 ${
                real ? "bg-emerald-50 font-semibold ring-2 ring-emerald-500" : "bg-slate-100"
              }`}
            >
              <span
                aria-hidden="true"
                className={`absolute inset-y-0 left-0 ${real ? "bg-emerald-200" : "bg-slate-300"}`}
                style={{ width: `${String(o.probability)}%` }}
              />
              <span className="relative flex min-w-0 items-center gap-2">
                <span className="break-words">{o.label}</span>
                {real && (
                  <span className="shrink-0 rounded-full bg-emerald-600 px-2 text-xs font-bold text-white">
                    real answer
                  </span>
                )}
              </span>
              <span className="relative shrink-0 tabular-nums">{percent(o.probability)}</span>
            </li>
          );
        })}
      </ul>
    </li>
  );
}
