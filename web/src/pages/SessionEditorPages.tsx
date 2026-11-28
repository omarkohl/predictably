import { useCallback, useEffect, useState, type ReactNode } from "react";
import { Link, useNavigate, useParams } from "react-router";

import {
  changeState,
  createSession,
  getSession,
  RefusedError,
  releaseName,
  updateSession,
} from "../api/client";
import type { Session } from "../api/types.gen";
import { Icon } from "../components/icons";
import {
  draftFromSession,
  emptyDraft,
  SessionForm,
  type FormLock,
} from "../components/SessionForm";
import { SessionStatePanel } from "../components/SessionStatePanel";
import { failureMessage, useAdmin, type AdminContext } from "./adminContext";

function saveFailure(admin: AdminContext, error: unknown): string | null {
  if (error instanceof RefusedError) {
    if (error.status === 404) return "This session no longer exists.";
    if (error.status === 409) return "This session has ended, so it can no longer be edited.";
    return error.message;
  }
  return failureMessage(admin, error, "Could not save: the server is not reachable. Try again.");
}

function stateFailure(admin: AdminContext, error: unknown): string | null {
  if (error instanceof RefusedError) {
    if (error.status === 404) return "This session no longer exists.";
    if (error.status === 409) return "The session was changed elsewhere. Reload the page.";
    return error.message;
  }
  return failureMessage(admin, error, "Could not change the state: the server is not reachable.");
}

const locks: Record<string, FormLock> = { draft: "none", open: "structure" };

function EditorFrame({
  heading,
  code,
  children,
}: {
  heading: string;
  code?: string;
  children: ReactNode;
}) {
  return (
    <main className="flex flex-col gap-4 px-4 pt-2">
      <title>{`${heading} · Predictably`}</title>
      <Link
        to="/admin"
        className="-ml-2 flex h-11 items-center gap-1 self-start px-2 font-medium text-indigo-700"
      >
        <Icon name="back" />
        Sessions
      </Link>
      <div>
        <h1 className="text-3xl font-bold tracking-tight">{heading}</h1>
        {code !== undefined && (
          <p className="text-slate-600">
            Code <span className="font-mono">{code}</span>
          </p>
        )}
      </div>
      {children}
    </main>
  );
}

export function NewSessionPage() {
  const admin = useAdmin();
  const navigate = useNavigate();
  const [initial] = useState(emptyDraft);

  return (
    <EditorFrame heading="New session">
      <SessionForm
        initial={initial}
        submitLabel="Create session"
        busyLabel="Creating…"
        onSubmit={async (input) => {
          try {
            await createSession(input);
          } catch (err) {
            return saveFailure(admin, err);
          }
          await navigate("/admin");
          return null;
        }}
      />
    </EditorFrame>
  );
}

export function EditSessionPage() {
  const admin = useAdmin();
  const navigate = useNavigate();
  const { code = "" } = useParams();
  const [session, setSession] = useState<Session | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [dirty, setDirty] = useState(false);
  const onDirtyChange = useCallback((d: boolean) => {
    setDirty(d);
  }, []);

  useEffect(() => {
    let current = true;
    getSession(code).then(
      (s) => {
        if (current) setSession(s);
      },
      (err: unknown) => {
        if (!current) return;
        setError(
          err instanceof RefusedError && err.status === 404
            ? "This session does not exist. It may have been deleted."
            : failureMessage(
                admin,
                err,
                "Could not load the session. Reload the page to try again.",
              ),
        );
      },
    );
    return () => {
      current = false;
    };
  }, [admin, code]);

  return (
    <EditorFrame
      heading={session === null || session.state in locks ? "Edit session" : "Session"}
      code={session?.code ?? code}
    >
      {error !== null && (
        <p role="alert" className="font-medium text-red-700">
          {error}
        </p>
      )}
      {session === null && error === null && <p className="text-slate-600">Loading…</p>}
      {session !== null && (
        <SessionStatePanel
          session={session}
          blocked={dirty}
          onChange={async (state) => {
            try {
              setSession(await changeState(session.code, session.state, state));
            } catch (err) {
              return stateFailure(admin, err);
            }
            return null;
          }}
        />
      )}
      {session !== null && (
        <SessionForm
          key={`${session.code}-${session.state}`}
          initial={draftFromSession(session)}
          lock={locks[session.state] ?? "all"}
          onDirtyChange={onDirtyChange}
          claimed={new Set(session.persons.filter((p) => p.claimed).map((p) => p.id))}
          onRelease={async (personId) => {
            try {
              setSession(await releaseName(session.code, personId));
            } catch (err) {
              return failureMessage(
                admin,
                err,
                "Could not release the name: the server is not reachable.",
              );
            }
            return null;
          }}
          submitLabel="Save changes"
          busyLabel="Saving…"
          onSubmit={async (input) => {
            try {
              await updateSession(session.code, input);
            } catch (err) {
              return saveFailure(admin, err);
            }
            await navigate("/admin");
            return null;
          }}
        />
      )}
    </EditorFrame>
  );
}
