import { createContext, use, useState, type ReactNode } from "react";

import { leaveSession } from "../api/client";
import type { ParticipantSession } from "../api/types.gen";
import type { SyncStatus } from "../domain/draftSync";
import { ConfirmDialog } from "./ConfirmDialog";

const widths = { phone: "", medium: "lg:max-w-3xl", wide: "lg:max-w-5xl" } as const;

export const LeftContext = createContext<(() => void) | null>(null);

interface Drafts {
  status: SyncStatus;
  flush: () => void;
}

export function ParticipantFrame({
  title,
  session,
  drafts,
  width = "phone",
  children,
}: {
  title: string;
  session?: ParticipantSession;
  drafts?: Drafts;
  width?: keyof typeof widths;
  children: ReactNode;
}) {
  const onLeft = use(LeftContext);
  const [leaving, setLeaving] = useState(false);
  const me = session?.persons.find((p) => p.id === session.meId);
  return (
    <main
      className={`@container mx-auto flex min-h-dvh max-w-md flex-col gap-4 px-4 py-8 text-slate-900 ${widths[width]}`}
    >
      <title>{`${title} · Predictably`}</title>
      <div className="flex items-baseline justify-between gap-3">
        <p className="font-bold text-indigo-600">Predictably</p>
        {me !== undefined && session?.myCode && (
          <p className="flex min-w-0 text-sm text-slate-600">
            <span className="truncate">You are {me.name}</span>
            <span className="shrink-0 whitespace-pre">{` · PIN ${session.myCode}`}</span>
          </p>
        )}
      </div>
      {me !== undefined && session?.state === "open" && onLeft !== null && (
        <button
          type="button"
          onClick={() => {
            drafts?.flush();
            setLeaving(true);
          }}
          className="-mt-3 self-end text-sm text-indigo-700 underline"
        >
          Leave this device
        </button>
      )}
      {children}
      {leaving && session !== undefined && onLeft !== null && (
        <LeaveDialog
          session={session}
          drafts={drafts?.status ?? "saved"}
          onLeft={onLeft}
          onCancel={() => {
            setLeaving(false);
          }}
        />
      )}
    </main>
  );
}

function LeaveDialog({
  session,
  drafts,
  onLeft,
  onCancel,
}: {
  session: ParticipantSession;
  drafts: SyncStatus;
  onLeft: () => void;
  onCancel: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function leave() {
    setBusy(true);
    setError(null);
    try {
      await leaveSession(session.code);
      onLeft();
    } catch {
      setBusy(false);
      setError("Could not leave. Try again.");
    }
  }

  return (
    <ConfirmDialog
      title="Leave this device?"
      confirmLabel="Leave"
      tone="primary"
      busy={busy || drafts !== "saved"}
      error={error}
      onConfirm={() => {
        void leave();
      }}
      onCancel={onCancel}
    >
      <p>Remember PIN {session.myCode} to come back.</p>
      {drafts !== "saved" && (
        <p className="mt-2 font-medium text-amber-800">
          {drafts === "offline"
            ? "Your last change is not saved yet. Check your connection."
            : "Saving your last change…"}
        </p>
      )}
      <p className="mt-2">
        The next person can then choose a name on this device. What you locked stays locked.
      </p>
    </ConfirmDialog>
  );
}
