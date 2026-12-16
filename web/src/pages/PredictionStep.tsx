import Decimal from "decimal.js";
import { useEffect, useState, type ReactNode } from "react";

import { lockPredictions, RefusedError, savePrediction } from "../api/client";
import type { ParticipantSession, PredictionDraft, Question } from "../api/types.gen";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { Markdown } from "../components/Markdown";
import { ParticipantFrame } from "../components/ParticipantFrame";
import { DraftSync, type SyncStatus } from "../domain/draftSync";
import {
  atDefault,
  distributionOf,
  draftValues,
  firstAtDefault,
  incomplete,
  loadBoard,
  lockPayload,
  withDistribution,
  type Board,
  type Screen,
} from "../domain/predictionBoard";
import {
  clear,
  isComplete,
  likely,
  noIdea,
  normalize,
  parseOnBlur,
  parsePercent,
  setValue,
  shown,
  total,
  type Distribution,
} from "../domain/sliders";

const retryMs = 3000;
const debounceMs = 1000;

const statusText: Record<SyncStatus, string> = {
  saved: "Saved.",
  saving: "Saving…",
  offline:
    "No connection. Keep this page open: your predictions are saved once you are back online.",
};

function persons(n: number): string {
  return `${String(n)} ${n === 1 ? "person" : "persons"}`;
}

function after(screen: Screen, questions: number, targets: number): Screen | null {
  if (screen.target < targets - 1) return { ...screen, target: screen.target + 1 };
  if (screen.question < questions - 1) return { question: screen.question + 1, target: 0 };
  return null;
}

function before(screen: Screen, targets: number): Screen | null {
  if (screen.target > 0) return { ...screen, target: screen.target - 1 };
  if (screen.question > 0) return { question: screen.question - 1, target: targets - 1 };
  return null;
}

export function PredictionStep({
  session,
  onLocked,
  onStale,
  onDraftRefused,
  only,
  onLeave,
}: {
  session: ParticipantSession;
  onLocked: (s: ParticipantSession) => void;
  onStale: () => void;
  onDraftRefused: () => void;
  only?: number[];
  onLeave?: () => void;
}) {
  const { code, questions } = session;
  const targets = only ?? session.targets;
  const [board, setBoard] = useState<Board>(() => loadBoard(questions, session.predictions));
  const [wanted, setWanted] = useState<Screen>(() => firstAtDefault(board, questions, targets));
  const [status, setStatus] = useState<SyncStatus>("saved");
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [refusals, setRefusals] = useState(0);
  const [sync] = useState(
    () =>
      new DraftSync<string, PredictionDraft>({
        save: (_, draft) => savePrediction(code, draft),
        isRefusal: (err) => err instanceof RefusedError,
        onRefused: () => {
          setRefusals((n) => n + 1);
        },
        onStatus: setStatus,
        wait: () =>
          new Promise((resolve) => {
            setTimeout(resolve, retryMs);
          }),
        debounce: () =>
          new Promise((resolve) => {
            setTimeout(resolve, debounceMs);
          }),
      }),
  );

  useEffect(() => {
    if (refusals > 0) onDraftRefused();
  }, [refusals, onDraftRefused]);
  useEffect(() => {
    const flush = () => {
      sync.flush();
    };
    document.addEventListener("visibilitychange", flush);
    window.addEventListener("pagehide", flush);
    return () => {
      document.removeEventListener("visibilitychange", flush);
      window.removeEventListener("pagehide", flush);
      flush();
    };
  }, [sync]);
  const [leaving, setLeaving] = useState(false);
  useEffect(() => {
    if (leaving && status === "saved") onLeave?.();
  }, [leaving, status, onLeave]);

  const names = new Map(session.persons.map((p) => [p.id, p.name]));
  const nameOf = (id: number | undefined) => names.get(id ?? 0) ?? "";
  const screen = {
    question: Math.min(wanted.question, questions.length - 1),
    target: Math.min(wanted.target, targets.length - 1),
  };
  const question = questions[screen.question];
  const targetId = targets[screen.target];
  if (question === undefined || targetId === undefined) return null;

  const name = nameOf(targetId);
  const d = distributionOf(board, question, targetId);
  const leftAtDefault = atDefault(board, questions, targets);
  const notComplete = incomplete(board, questions, targets);
  const next = after(screen, questions.length, targets.length);
  const back = before(screen, targets.length);

  function go(s: Screen) {
    setWanted(s);
    window.scrollTo({ top: 0 });
  }

  function change(q: Question, target: number, next: Distribution) {
    setBoard((b) => withDistribution(b, q, target, next));
    sync.set(`${String(target)}:${String(q.id)}`, {
      targetId: target,
      questionId: q.id,
      values: draftValues(q, next),
    });
  }

  function openLock() {
    setError(null);
    setConfirming(true);
  }

  async function lock() {
    setBusy(true);
    setError(null);
    try {
      const locked = await lockPredictions(code, lockPayload(board, questions, session.targets));
      sync.stop();
      onLocked(locked);
    } catch (err) {
      setBusy(false);
      if (err instanceof RefusedError) {
        setError(err.message);
        onStale();
        return;
      }
      setError("Could not reach the server. Your predictions are not locked yet. Try again.");
    }
  }

  const firstIncomplete = notComplete[0];

  return (
    <ParticipantFrame title={session.title}>
      <header className="flex flex-col gap-3">
        {onLeave !== undefined && (
          <button
            type="button"
            onClick={() => {
              sync.flush();
              setLeaving(true);
            }}
            className="self-start font-medium text-indigo-700 underline"
          >
            Not now
          </button>
        )}
        {questions.length > 1 && (
          <nav aria-label="Questions" className="-mx-4 flex gap-2 overflow-x-auto px-4">
            {questions.map((q, i) => (
              <button
                key={q.id}
                type="button"
                aria-current={i === screen.question ? "true" : undefined}
                onClick={() => {
                  go({ question: i, target: 0 });
                }}
                className="max-w-[60%] shrink-0 truncate rounded-full border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-700 aria-[current]:border-indigo-600 aria-[current]:bg-indigo-600 aria-[current]:text-white"
              >
                {q.title}
              </button>
            ))}
          </nav>
        )}
        <h1 className="text-lg font-semibold break-words text-slate-700">{question.title}</h1>
        {question.description !== "" && (
          <details className="rounded-lg bg-slate-50 px-3 text-slate-700">
            <summary className="cursor-pointer py-2 font-medium text-indigo-700">Details</summary>
            <div className="pb-3">
              <Markdown text={question.description} />
            </div>
          </details>
        )}
        <nav aria-label="Persons">
          <ol className="flex gap-1">
            {targets.map((t, i) => {
              const dist = distributionOf(board, question, t);
              const changed = dist.some((v) => v.touched);
              const current = i === screen.target;
              const state = !isComplete(dist) ? "total not 100%" : changed ? "changed" : "default";
              const tone = current
                ? "bg-indigo-600"
                : !isComplete(dist)
                  ? "bg-amber-500"
                  : changed
                    ? "bg-slate-600"
                    : "bg-slate-200";
              return (
                <li key={t} className="min-w-0 flex-1">
                  <button
                    type="button"
                    aria-label={`${nameOf(t)}, ${state}`}
                    aria-current={current ? "step" : undefined}
                    onClick={() => {
                      go({ question: screen.question, target: i });
                    }}
                    className="flex h-11 w-full items-center"
                  >
                    <span className={`h-2 w-full rounded-full ${tone}`} />
                  </button>
                </li>
              );
            })}
          </ol>
        </nav>
      </header>

      <section
        key={`${String(targetId)}:${String(question.id)}`}
        aria-labelledby="target-name"
        className="flex flex-col gap-4"
      >
        <div>
          <h2 id="target-name" className="text-4xl font-bold tracking-tight break-words">
            {name}
          </h2>
          <p className="text-slate-600">How did {name} answer?</p>
        </div>
        {question.options.map((o, i) => {
          const v = d[i];
          if (v === undefined) return null;
          const label = `${name} probability for ${o.label}`;
          return (
            <div key={o.id} className="flex flex-col gap-1">
              <div className="flex items-end justify-between gap-3">
                <span className="min-w-0 pb-1 text-lg font-medium break-words">{o.label}</span>
                <span
                  className={`flex shrink-0 items-baseline font-bold ${v.touched ? "text-slate-900" : "text-slate-400"}`}
                >
                  <PercentField
                    label={label}
                    value={v.probability}
                    onChange={(p) => {
                      change(question, targetId, setValue(d, i, p));
                    }}
                  />
                  <span className="text-2xl">%</span>
                </span>
              </div>
              <input
                type="range"
                min={0}
                max={100}
                step={1}
                aria-label={label}
                aria-valuetext={`${shown(v.probability)}%`}
                value={v.probability.toNumber()}
                onChange={(e) => {
                  change(question, targetId, setValue(d, i, e.target.value));
                }}
                className={`prediction-slider ${v.touched ? "" : "opacity-40"}`}
              />
            </div>
          );
        })}
        <div className="flex flex-wrap gap-2">
          {question.options.map((o, i) => (
            <QuickButton
              key={o.id}
              onClick={() => {
                change(question, targetId, likely(question.options.length, i));
              }}
            >
              Likely {o.label}
            </QuickButton>
          ))}
          <QuickButton
            onClick={() => {
              change(question, targetId, noIdea(question.options.length));
            }}
          >
            No idea
          </QuickButton>
          <QuickButton
            disabled={d.every((v) => !v.touched)}
            onClick={() => {
              change(question, targetId, clear(d));
            }}
          >
            Clear
          </QuickButton>
        </div>
        {isComplete(d) ? (
          <p className="text-slate-600">Total: {shown(total(d))}%</p>
        ) : (
          <div className="flex items-center justify-between gap-3 rounded-xl bg-amber-50 p-3 text-amber-900">
            <p>
              <span className="font-bold">Total: {shown(total(d))}%</span>
              <br />
              Probabilities must sum to 100%
            </p>
            <button
              type="button"
              onClick={() => {
                change(question, targetId, normalize(d));
              }}
              className="h-11 shrink-0 rounded-lg bg-amber-600 px-4 font-semibold text-white"
            >
              Normalize
            </button>
          </div>
        )}
      </section>

      <div className="sticky bottom-0 -mx-4 mt-auto flex flex-col gap-2 border-t border-slate-200 bg-white px-4 pt-3 pb-4">
        <p
          aria-live="polite"
          className={`text-sm ${status === "offline" ? "text-amber-800" : "text-slate-600"}`}
        >
          {statusText[status]}
        </p>
        <div className="flex gap-2">
          <button
            type="button"
            disabled={back === null}
            onClick={() => {
              if (back !== null) go(back);
            }}
            className="h-14 shrink-0 rounded-xl border border-slate-300 px-5 text-lg font-semibold text-slate-700 disabled:text-slate-300"
          >
            Back
          </button>
          <button
            type="button"
            disabled={!isComplete(d) || (next === null && firstIncomplete !== undefined)}
            onClick={() => {
              if (next === null) openLock();
              else go(next);
            }}
            className="h-14 min-w-0 flex-1 truncate rounded-xl bg-indigo-600 px-4 text-lg font-semibold text-white disabled:bg-slate-300 disabled:text-slate-600"
          >
            {next === null
              ? "Lock predictions"
              : next.question === screen.question
                ? `Next: ${nameOf(targets[next.target])}`
                : "Next question"}
          </button>
        </div>
        {firstIncomplete === undefined ? (
          leftAtDefault > 0 && (
            <button
              type="button"
              onClick={openLock}
              className="h-11 rounded-lg font-medium text-indigo-700 underline"
            >
              I&apos;m tired, lock now ({leftAtDefault} left at default)
            </button>
          )
        ) : (
          <button
            type="button"
            onClick={() => {
              go(firstIncomplete);
            }}
            className="h-11 rounded-lg font-medium text-amber-800 underline"
          >
            Fix the total for {nameOf(targets[firstIncomplete.target])} first
          </button>
        )}
      </div>

      {confirming && (
        <ConfirmDialog
          title="Lock your predictions?"
          confirmLabel="Yes, lock my predictions"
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
          {leftAtDefault > 0 && (
            <p className="mt-2">{leftAtDefault} left at default count as &ldquo;no idea&rdquo;.</p>
          )}
          {session.notAnswered > 0 && (
            <p className="mt-3 rounded-lg bg-amber-50 p-3 text-amber-900">
              {persons(session.notAnswered)} did not answer yet. Your predictions about them will be
              missing. We recommend waiting.
            </p>
          )}
        </ConfirmDialog>
      )}
    </ParticipantFrame>
  );
}

function QuickButton({
  children,
  disabled = false,
  onClick,
}: {
  children: ReactNode;
  disabled?: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onClick}
      className="min-h-11 rounded-full border border-slate-300 px-4 py-2 font-medium break-words text-slate-800 disabled:text-slate-300"
    >
      {children}
    </button>
  );
}

function PercentField({
  label,
  value,
  onChange,
}: {
  label: string;
  value: Decimal;
  onChange: (p: Decimal) => void;
}) {
  const [draft, setDraft] = useState<{ atFocus: string; text: string } | null>(null);
  const text = shown(value);
  return (
    <input
      type="text"
      inputMode="decimal"
      role="spinbutton"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={value.toNumber()}
      aria-valuetext={`${text}%`}
      aria-label={label}
      value={draft?.text ?? text}
      onFocus={(e) => {
        setDraft({ atFocus: text, text });
        e.currentTarget.select();
      }}
      onChange={(e) => {
        const typed = e.target.value;
        setDraft((d) => ({ atFocus: d?.atFocus ?? text, text: typed }));
        const p = parsePercent(typed);
        if (p !== null) onChange(p);
      }}
      onBlur={() => {
        const p = draft === null ? null : parseOnBlur(draft.atFocus, draft.text);
        if (p !== null && !p.equals(value)) onChange(p);
        setDraft(null);
      }}
      className="w-40 rounded-lg bg-transparent text-right text-5xl tabular-nums focus:bg-indigo-50 focus:outline-2 focus:outline-indigo-600"
    />
  );
}
