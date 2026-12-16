import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router";

import { deleteSession, duplicateSession, listSessions } from "../api/client";
import type { SessionSummary } from "../api/types.gen";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { failureMessage, useAdmin } from "./adminContext";

const stateLabels: Record<string, { label: string; style: string }> = {
  draft: { label: "Draft", style: "bg-slate-100 text-slate-700" },
  open: { label: "Open", style: "bg-green-100 text-green-800" },
  ended: { label: "Ended", style: "bg-amber-100 text-amber-800" },
  revealed: { label: "Revealed", style: "bg-indigo-100 text-indigo-800" },
};

function plural(n: number, word: string): string {
  return `${String(n)} ${word}${n === 1 ? "" : "s"}`;
}

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });

export function SessionsPage() {
  const admin = useAdmin();
  const navigate = useNavigate();
  const [sessions, setSessions] = useState<SessionSummary[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [busyCode, setBusyCode] = useState<string | null>(null);
  const [deleting, setDeleting] = useState<SessionSummary | null>(null);
  const [deleteError, setDeleteError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    listSessions().then(
      (list) => {
        if (current) setSessions(list);
      },
      (err: unknown) => {
        if (current)
          setError(failureMessage(admin, err, "Could not load the sessions. Try again."));
      },
    );
    return () => {
      current = false;
    };
  }, [admin, attempt]);

  async function duplicate(code: string) {
    setBusyCode(code);
    setError(null);
    try {
      const copy = await duplicateSession(code);
      await navigate(`/admin/sessions/${copy.code}`);
    } catch (err) {
      setError(failureMessage(admin, err, "Could not duplicate the session. Try again."));
      setBusyCode(null);
    }
  }

  async function confirmDelete(session: SessionSummary) {
    setBusyCode(session.code);
    setDeleteError(null);
    try {
      await deleteSession(session.code);
      setSessions((list) => list?.filter((s) => s.code !== session.code) ?? null);
      setDeleting(null);
    } catch (err) {
      setDeleteError(failureMessage(admin, err, "Could not delete the session. Try again."));
    }
    setBusyCode(null);
  }

  return (
    <main className="flex flex-col gap-4 px-4 py-6">
      <title>Sessions · Predictably</title>
      <h1 className="text-3xl font-bold tracking-tight">Sessions</h1>
      <Link
        to="/admin/new"
        className="flex h-12 items-center justify-center rounded-lg bg-indigo-600 text-lg font-semibold text-white"
      >
        New session
      </Link>
      {error !== null && (
        <div role="alert" className="flex items-center justify-between gap-3 text-red-700">
          <p className="font-medium">{error}</p>
          {sessions === null && (
            <button
              type="button"
              onClick={() => {
                setError(null);
                setAttempt((n) => n + 1);
              }}
              className="h-11 shrink-0 rounded-lg border border-red-300 px-3 font-medium"
            >
              Try again
            </button>
          )}
        </div>
      )}
      {sessions === null && error === null && <p className="text-slate-600">Loading…</p>}
      {sessions?.length === 0 && (
        <p className="text-slate-600">No sessions yet. Create one for your next meetup.</p>
      )}
      {sessions !== null && sessions.length > 0 && (
        <ul className="flex flex-col gap-3">
          {sessions.map((s) => {
            const state = stateLabels[s.state] ?? { label: s.state, style: "bg-slate-100" };
            return (
              <li key={s.code} className="rounded-xl border border-slate-200 p-4">
                <div className="flex items-start justify-between gap-3">
                  <Link
                    to={`/admin/sessions/${s.code}`}
                    className="min-w-0 py-1 text-lg leading-snug font-semibold break-words text-indigo-700 underline-offset-2 hover:underline"
                  >
                    {s.title}
                  </Link>
                  <span
                    className={`mt-1 shrink-0 rounded-full px-2.5 py-0.5 text-sm font-medium ${state.style}`}
                  >
                    {state.label}
                  </span>
                </div>
                <p className="mt-1 text-sm text-slate-600">
                  <span className="font-mono">{s.code}</span> ·{" "}
                  {dateFormat.format(new Date(s.createdAt))}
                </p>
                <p className="text-sm text-slate-600">
                  {plural(s.questionCount, "question")} · {plural(s.personCount, "person")}
                </p>
                <div className="mt-3 flex gap-2">
                  <button
                    type="button"
                    disabled={busyCode !== null}
                    onClick={() => {
                      void duplicate(s.code);
                    }}
                    className="h-11 flex-1 rounded-lg border border-slate-300 font-medium text-slate-700 disabled:opacity-60"
                  >
                    Duplicate
                  </button>
                  <button
                    type="button"
                    disabled={busyCode !== null}
                    onClick={() => {
                      setDeleteError(null);
                      setDeleting(s);
                    }}
                    className="h-11 flex-1 rounded-lg border border-red-200 font-medium text-red-700 disabled:opacity-60"
                  >
                    Delete
                  </button>
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {deleting !== null && (
        <ConfirmDialog
          title={`Delete “${deleting.title}”?`}
          confirmLabel="Delete session"
          busy={busyCode !== null}
          error={deleteError}
          onConfirm={() => {
            void confirmDelete(deleting);
          }}
          onCancel={() => {
            setDeleting(null);
          }}
        >
          This deletes its questions, persons, answers and predictions. It cannot be undone.
        </ConfirmDialog>
      )}
    </main>
  );
}
