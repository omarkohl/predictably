import { useEffect, useId, useRef, useState } from "react";

import { getPersonValues } from "../api/client";
import type { AdminOverview, PersonProgress, Question } from "../api/types.gen";
import { questionValues, type QuestionValues } from "../domain/personValues";
import { ConfirmDialog } from "./ConfirmDialog";

interface Props {
  code: string;
  questions: Question[];
  overview: AdminOverview | null;
  stale: boolean;
  failure: (error: unknown) => string | null;
}

function Status({ done, yes, no }: { done: boolean; yes: string; no: string }) {
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-sm font-medium ${
        done ? "bg-emerald-100 text-emerald-800" : "bg-slate-100 text-slate-600"
      }`}
    >
      <span aria-hidden="true">{done ? "✓" : "–"}</span>
      <span>{done ? yes : no}</span>
    </span>
  );
}

function hint(p: PersonProgress): string | null {
  return p.predicted && p.predictedTargets < p.targets
    ? `predicted ${String(p.predictedTargets)} of ${String(p.targets)}`
    : null;
}

export function SessionOverview({ code, questions, overview, stale, failure }: Props) {
  const headingId = useId();
  const [asking, setAsking] = useState<PersonProgress | null>(null);
  // Hidden by default: the host may show this page on a projector.
  const [codeOf, setCodeOf] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [shown, setShown] = useState<{ name: string; values: QuestionValues[] } | null>(null);

  if (overview === null) {
    return (
      <section aria-labelledby={headingId} className="flex flex-col gap-2">
        <h2 id={headingId} className="text-xl font-bold">
          Overview
        </h2>
        <p className="text-slate-600">
          {stale ? "Could not load the overview. Retrying…" : "Loading…"}
        </p>
      </section>
    );
  }
  const persons = overview.persons;
  const revealed = overview.state === "revealed";

  async function show(person: PersonProgress) {
    setBusy(true);
    setError(null);
    try {
      const v = await getPersonValues(code, person.id);
      setShown({
        name: person.name,
        values: questionValues(questions, persons, v.answers, v.predictions),
      });
      setAsking(null);
    } catch (err) {
      setError(failure(err));
    }
    setBusy(false);
  }

  return (
    <section aria-labelledby={headingId} className="flex flex-col gap-3">
      <div>
        <h2 id={headingId} className="text-xl font-bold">
          Overview
        </h2>
        <p className="text-sm text-slate-600">
          {String(persons.filter((p) => p.answered).length)} of {String(persons.length)} answered ·{" "}
          {String(persons.filter((p) => p.predicted).length)} of {String(persons.length)} predicted.
          Values stay hidden unless you ask.
        </p>
        {stale && (
          <p role="status" className="text-sm font-medium text-amber-700">
            Not up to date: the server is not reachable. Retrying…
          </p>
        )}
      </div>
      {error !== null && asking === null && (
        <p role="alert" className="font-medium text-red-700">
          {error}
        </p>
      )}
      {persons.length === 0 ? (
        <p className="text-slate-600">No persons yet. Add them below.</p>
      ) : (
        <ul className="flex flex-col divide-y divide-slate-200 rounded-xl border border-slate-200">
          {persons.map((p) => {
            const partial = hint(p);
            return (
              <li key={p.id} className="flex flex-col gap-2 p-3">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <p className="font-semibold break-words">{p.name}</p>
                    {!p.claimed && <p className="text-sm text-slate-500">Name not chosen yet</p>}
                    {p.code !== "" &&
                      (codeOf === p.id ? (
                        <p className="font-mono text-sm text-slate-600">{`Personal code ${p.code}`}</p>
                      ) : (
                        <button
                          type="button"
                          aria-label={`Show the code of ${p.name}`}
                          onClick={() => {
                            setCodeOf(p.id);
                          }}
                          className="text-sm font-medium text-indigo-700 underline"
                        >
                          Show code
                        </button>
                      ))}
                  </div>
                  {p.answered && (
                    <button
                      type="button"
                      aria-label={`Show values of ${p.name}`}
                      disabled={busy}
                      onClick={() => {
                        setError(null);
                        if (revealed) {
                          void show(p);
                        } else {
                          setAsking(p);
                        }
                      }}
                      className="h-10 shrink-0 rounded-lg border border-slate-300 px-3 text-sm font-medium text-slate-700"
                    >
                      Show values
                    </button>
                  )}
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <Status done={p.answered} yes="Answered" no="Not answered" />
                  <Status done={p.predicted} yes="Predicted" no="Not predicted" />
                  {partial !== null && (
                    <span className="text-sm font-medium text-amber-700">{partial}</span>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {asking !== null && (
        <ConfirmDialog
          title={`Show the values of ${asking.name}?`}
          confirmLabel="Show values"
          tone="primary"
          busy={busy}
          error={error}
          onConfirm={() => {
            void show(asking);
          }}
          onCancel={() => {
            setAsking(null);
          }}
        >
          You are a participant. This shows the data of {asking.name} before the reveal.
        </ConfirmDialog>
      )}
      {shown !== null && (
        <ValuesDialog
          name={shown.name}
          values={shown.values}
          onClose={() => {
            setShown(null);
          }}
        />
      )}
    </section>
  );
}

function ValuesDialog({
  name,
  values,
  onClose,
}: {
  name: string;
  values: QuestionValues[];
  onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();

  useEffect(() => {
    ref.current?.showModal();
  }, []);

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      onClose={onClose}
      className="m-auto max-h-[85vh] w-[calc(100%-2rem)] max-w-md rounded-2xl p-5 text-slate-900 shadow-xl backdrop:bg-slate-900/50"
    >
      <h2 id={titleId} className="text-xl font-bold break-words">
        Values of {name}
      </h2>
      <p className="mt-1 text-sm text-slate-600">Only locked answers and predictions.</p>
      <div className="mt-4 flex flex-col gap-4">
        {values.map((q) => (
          <QuestionBlock key={q.id} question={q} />
        ))}
      </div>
      <button
        type="button"
        onClick={() => ref.current?.close()}
        className="mt-5 h-12 w-full rounded-lg border border-slate-300 font-semibold text-slate-700"
      >
        Close
      </button>
    </dialog>
  );
}

function QuestionBlock({ question }: { question: QuestionValues }) {
  const titleId = useId();
  return (
    <div role="group" aria-labelledby={titleId} className="flex flex-col gap-1">
      <h3 id={titleId} className="font-semibold break-words">
        {question.title}
      </h3>
      <p>Answer: {question.answer ?? "not locked"}</p>
      {question.predictions.length === 0 ? (
        <p className="text-sm text-slate-600">
          No locked predictions (missing ones count as uniform).
        </p>
      ) : (
        <ul className="flex flex-col gap-1 text-sm">
          {question.predictions.map((p) => (
            <li key={p.targetId} className="break-words">
              <span className="font-medium">{p.name}:</span>{" "}
              {p.parts.map((part) => `${part.label} ${part.percent}%`).join(" · ")}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
