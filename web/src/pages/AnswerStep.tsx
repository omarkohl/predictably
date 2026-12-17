import { useEffect, useState } from "react";

import { lockAnswers, RefusedError, saveAnswer } from "../api/client";
import type { ParticipantPerson, ParticipantSession, Question } from "../api/types.gen";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { Markdown } from "../components/Markdown";
import { ParticipantFrame } from "../components/ParticipantFrame";
import { DraftSync, type SyncStatus } from "../domain/draftSync";

const retryMs = 3000;

type Choices = Partial<Record<number, number>>;

function chosenLabel(q: Question, choices: Choices): string {
  return q.options.find((o) => o.id === choices[q.id])?.label ?? "";
}

const statusText: Record<SyncStatus, string> = {
  saved: "Your choices are saved.",
  saving: "Saving…",
  offline:
    "No connection. Your choices stay on this device and are saved once you are back online.",
};

export function AnswerStep({
  session,
  me,
  onLocked,
  onStale,
  onDraftRefused,
}: {
  session: ParticipantSession;
  me: ParticipantPerson;
  onLocked: (s: ParticipantSession) => void;
  onStale: () => void;
  onDraftRefused: () => void;
}) {
  const [choices, setChoices] = useState<Choices>(() =>
    Object.fromEntries(session.answers.map((a) => [a.questionId, a.optionId])),
  );
  const [status, setStatus] = useState<SyncStatus>("saved");
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [refusals, setRefusals] = useState(0);
  const code = session.code;
  const [sync] = useState(
    () =>
      new DraftSync<number, number>({
        save: (questionId, optionId) => saveAnswer(code, { questionId, optionId }),
        isRefusal: (err) => err instanceof RefusedError,
        onRefused: () => {
          setRefusals((n) => n + 1);
        },
        onStatus: setStatus,
        wait: () =>
          new Promise((resolve) => {
            setTimeout(resolve, retryMs);
          }),
      }),
  );

  useEffect(() => {
    if (refusals > 0) onDraftRefused();
  }, [refusals, onDraftRefused]);
  useEffect(
    () => () => {
      sync.stop();
    },
    [sync],
  );

  const left = session.questions.filter((q) => choices[q.id] === undefined).length;

  function choose(questionId: number, optionId: number) {
    setChoices((c) => ({ ...c, [questionId]: optionId }));
    sync.set(questionId, optionId);
  }

  async function lock() {
    setBusy(true);
    setError(null);
    try {
      onLocked(
        await lockAnswers(
          code,
          session.questions.map((q) => ({ questionId: q.id, optionId: choices[q.id] ?? 0 })),
        ),
      );
    } catch (err) {
      setBusy(false);
      if (err instanceof RefusedError) {
        setError(err.message);
        onStale();
        return;
      }
      setError("Could not reach the server. Your answers are not locked yet. Try again.");
    }
  }

  const drafts = {
    status,
    flush: () => {
      sync.flush();
    },
  };

  return (
    <ParticipantFrame title={session.title} session={session} drafts={drafts} width="wide">
      <p className="break-words text-slate-600">{session.title}</p>
      <h1 className="text-3xl font-bold tracking-tight">Your answers</h1>
      <p className="text-slate-700">
        Hi {me.name}! Pick one answer per question. You can change them until you lock them.
      </p>
      <div
        className={`flex flex-col gap-4 ${session.questions.length > 1 ? "lg:grid lg:grid-cols-2 lg:items-start" : "lg:max-w-2xl"}`}
      >
        {session.questions.map((q) => (
          <fieldset key={q.id} className="flex flex-col gap-3 rounded-2xl bg-slate-50 p-4">
            <legend className="float-left w-full text-xl font-bold break-words">{q.title}</legend>
            {q.description !== "" && (
              <details className="rounded-lg bg-white px-3 text-slate-700">
                <summary className="cursor-pointer py-3 font-medium text-indigo-700">
                  Details
                </summary>
                <div className="pb-3">
                  <Markdown text={q.description} />
                </div>
              </details>
            )}
            {q.options.map((o) => (
              <label
                key={o.id}
                className="flex min-h-14 cursor-pointer items-center gap-3 rounded-xl border-2 border-slate-200 bg-white px-4 py-3 text-lg font-medium has-checked:border-indigo-600 has-checked:bg-indigo-50"
              >
                <input
                  type="radio"
                  name={`question-${String(q.id)}`}
                  checked={choices[q.id] === o.id}
                  onChange={() => {
                    choose(q.id, o.id);
                  }}
                  className="size-5 shrink-0 accent-indigo-600"
                />
                <span className="break-words">{o.label}</span>
              </label>
            ))}
          </fieldset>
        ))}
      </div>
      <div className="sticky bottom-0 -mx-4 mt-auto flex flex-col gap-2 border-t border-slate-200 bg-white px-4 pt-3 pb-4 lg:flex-row lg:items-center lg:justify-between lg:gap-6">
        <p
          aria-live="polite"
          className={status === "offline" ? "text-amber-800" : "text-slate-600"}
        >
          {left > 0
            ? `${String(left)} ${left === 1 ? "question" : "questions"} left. ${statusText[status]}`
            : statusText[status]}
        </p>
        <button
          type="button"
          disabled={left > 0}
          onClick={() => {
            setError(null);
            setConfirming(true);
          }}
          className="h-14 rounded-xl bg-indigo-600 text-lg font-semibold text-white disabled:bg-slate-300 disabled:text-slate-600 lg:w-72"
        >
          Lock answers
        </button>
      </div>
      {confirming && (
        <ConfirmDialog
          title="Lock your answers?"
          confirmLabel="Yes, lock my answers"
          tone="primary"
          busy={busy}
          error={error}
          onConfirm={() => {
            void lock();
          }}
          onCancel={() => {
            setConfirming(false);
          }}
        >
          <p className="font-medium">This is final: you cannot change them afterwards.</p>
          <AnswerList questions={session.questions} choices={choices} />
        </ConfirmDialog>
      )}
    </ParticipantFrame>
  );
}

function AnswerList({ questions, choices }: { questions: Question[]; choices: Choices }) {
  return (
    <dl className="mt-3 flex flex-col gap-2">
      {questions.map((q) => (
        <div key={q.id}>
          <dt className="text-sm break-words text-slate-600">{q.title}</dt>
          <dd className="font-semibold break-words text-slate-900">{chosenLabel(q, choices)}</dd>
        </div>
      ))}
    </dl>
  );
}

export function AnswersLocked({ session }: { session: ParticipantSession }) {
  const choices = Object.fromEntries(session.answers.map((a) => [a.questionId, a.optionId]));
  return (
    <ParticipantFrame title={session.title} session={session}>
      <p className="break-words text-slate-600">{session.title}</p>
      <h1 className="text-3xl font-bold tracking-tight">Answers locked</h1>
      <p className="text-slate-700">
        Your answers are final. Nobody else is on the list yet. Once the host adds someone, you
        guess how they answered here. This page updates by itself.
      </p>
      <section aria-label="Your answers" className="rounded-2xl bg-slate-50 p-4">
        <AnswerList questions={session.questions} choices={choices} />
      </section>
    </ParticipantFrame>
  );
}
