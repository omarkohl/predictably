import { useId, useState } from "react";

import type { Session } from "../api/types.gen";
import { ConfirmDialog } from "./ConfirmDialog";
import { stateLabel } from "./sessionStates";

const explanations: Record<string, string> = {
  draft:
    "Participants who open the link see “not open yet”. You can change everything: questions, options and persons.",
  open: "Participants can join with the code, answer and predict. You can fix wording and add or remove persons.",
  ended:
    "Participants can no longer answer or predict and see their entries read-only. Results stay hidden.",
  revealed:
    "Everyone sees all answers, all predictions and the scores, on their phone and on the beamer.",
};

interface Transition {
  button: string;
  title: (title: string) => string;
  body: string;
  confirm: string;
  back: boolean;
}

const transitions: Record<string, Transition> = {
  "draft>open": {
    button: "Open session",
    title: (t) => `Open “${t}”?`,
    body: "Participants can then join with the code and start answering. From then on you can only fix the wording of questions and options and add or remove persons. There is no way back to Draft.",
    confirm: "Open session",
    back: false,
  },
  "open>ended": {
    button: "End session",
    title: (t) => `End “${t}”?`,
    body: "Participants can no longer answer or predict. Only locked answers and predictions count; unlocked drafts are discarded. You can reopen the session later.",
    confirm: "End session",
    back: false,
  },
  "ended>revealed": {
    button: "Reveal results",
    title: (t) => `Reveal the results of “${t}”?`,
    body: "Everyone in the session sees all answers, all predictions and the scores. You can hide them again, but people may already have seen them.",
    confirm: "Reveal to everyone",
    back: false,
  },
  "ended>open": {
    button: "Reopen session",
    title: (t) => `Reopen “${t}”?`,
    body: "Participants can answer and predict again. Answers and predictions that are already locked stay locked; drafts were discarded when the session ended.",
    confirm: "Reopen session",
    back: true,
  },
  "revealed>ended": {
    button: "Hide results",
    title: () => "Hide the results again?",
    body: "The results disappear from phones and the beamer until you reveal them again. Anyone who already looked has seen them.",
    confirm: "Hide results",
    back: true,
  },
};

interface Props {
  session: Session;
  blocked: boolean;
  /** Resolves to the message to show, or null when the change worked. */
  onChange: (state: string) => Promise<string | null>;
}

export function SessionStatePanel({ session, blocked, onChange }: Props) {
  const headingID = useId();
  const [pending, setPending] = useState<{ to: string; transition: Transition } | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const state = stateLabel(session.state);
  const next = session.nextStates.flatMap((to) => {
    const transition = transitions[`${session.state}>${to}`];
    return transition === undefined ? [] : [{ to, transition }];
  });

  async function confirm(to: string) {
    setBusy(true);
    setError(null);
    const message = await onChange(to);
    setBusy(false);
    if (message === null) {
      setPending(null);
    } else {
      setError(message);
    }
  }

  return (
    <section
      aria-labelledby={headingID}
      className="flex flex-col gap-3 rounded-xl border border-slate-200 p-4"
    >
      <h2 id={headingID} className="sr-only">
        Session state
      </h2>
      <p className="flex items-center gap-2">
        <span className="text-slate-600">State</span>
        <span className={`rounded-full px-3 py-1 font-semibold ${state.style}`}>{state.label}</span>
      </p>
      <p className="text-slate-700">{explanations[session.state]}</p>
      {next.length > 0 && (
        <div className="flex flex-col gap-2">
          {next.map(({ to, transition }) => (
            <button
              key={to}
              type="button"
              disabled={blocked}
              onClick={() => {
                setError(null);
                setPending({ to, transition });
              }}
              className={
                transition.back
                  ? "h-12 rounded-lg border border-slate-300 font-semibold text-slate-700 disabled:opacity-50"
                  : "h-12 rounded-lg bg-indigo-600 font-semibold text-white disabled:opacity-50"
              }
            >
              {transition.button}
            </button>
          ))}
          {blocked && (
            <p className="text-sm text-slate-600">
              Save your changes first, or reload the page to discard them.
            </p>
          )}
        </div>
      )}
      {pending !== null && (
        <ConfirmDialog
          title={pending.transition.title(session.title)}
          confirmLabel={pending.transition.confirm}
          tone={pending.transition.back || pending.to === "revealed" ? "danger" : "primary"}
          busy={busy}
          error={error}
          onConfirm={() => {
            void confirm(pending.to);
          }}
          onCancel={() => {
            setPending(null);
          }}
        >
          {pending.transition.body}
        </ConfirmDialog>
      )}
    </section>
  );
}
