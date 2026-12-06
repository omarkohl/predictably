import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";

import {
  changeState,
  createSession,
  exportUrl,
  getAdminPersonResults,
  getAdminResults,
  getOverview,
  getSession,
  NotLoggedInError,
  RefusedError,
  releaseName,
  updateSession,
} from "../api/client";
import type { AdminOverview, Session } from "../api/types.gen";
import { Icon } from "../components/icons";
import {
  draftFromSession,
  emptyDraft,
  SessionForm,
  type FormLock,
} from "../components/SessionForm";
import { SessionOverview } from "../components/SessionOverview";
import { SessionStatePanel } from "../components/SessionStatePanel";
import { failureMessage, useAdmin, type AdminContext } from "./adminContext";
import { ResultsTabs } from "./ResultsTabs";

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

const pollMs = 2500;

// Polled apart from the session, so new names and checks show up without
// resetting a form the admin is editing.
function useOverview(admin: AdminContext, code: string, state: string | undefined) {
  const [polled, setPolled] = useState<{ overview: AdminOverview; seenIn: string } | null>(null);
  const [stale, setStale] = useState(false);
  const releases = useRef(0);

  useEffect(() => {
    if (state === undefined || state === "draft") return;
    let current = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const load = () => {
      const before = releases.current;
      getOverview(code).then(
        (o) => {
          if (!current) return;
          if (releases.current === before) setPolled({ overview: o, seenIn: state });
          setStale(false);
          timer = setTimeout(load, pollMs);
        },
        (err: unknown) => {
          if (!current) return;
          if (err instanceof NotLoggedInError) {
            admin.loggedOut();
            return;
          }
          setStale(true);
          timer = setTimeout(load, pollMs);
        },
      );
    };
    load();
    return () => {
      current = false;
      clearTimeout(timer);
    };
  }, [admin, code, state]);

  const released = useCallback((personId: number) => {
    releases.current += 1;
    setPolled(
      (p) =>
        p && {
          ...p,
          overview: {
            ...p.overview,
            persons: p.overview.persons.map((x) =>
              x.id === personId ? { ...x, claimed: false } : x,
            ),
          },
        },
    );
  }, []);

  return { polled, stale, released };
}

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
    <main className="flex flex-col gap-4 px-4 pt-2 pb-8">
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
      <div className="lg:max-w-2xl">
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
      </div>
    </EditorFrame>
  );
}

function AdminResults({ code }: { code: string }) {
  const loadResults = useCallback(() => getAdminResults(code), [code]);
  const loadPerson = useCallback((person: number) => getAdminPersonResults(code, person), [code]);
  return (
    <section aria-label="Results" className="flex flex-col gap-3">
      <ResultsTabs loadResults={loadResults} loadPerson={loadPerson} />
    </section>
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
  const { polled, stale, released } = useOverview(admin, code, session?.state);
  const overview = polled?.overview ?? null;
  // Another tab or phone changed the state: reload, so buttons and form lock follow.
  const changedElsewhere =
    polled !== null && polled.seenIn === session?.state && polled.overview.state !== session.state;
  useEffect(() => {
    if (!changedElsewhere) return;
    let current = true;
    getSession(code).then(
      (s) => {
        if (current) setSession(s);
      },
      () => undefined,
    );
    return () => {
      current = false;
    };
  }, [changedElsewhere, code]);
  const [params, setParams] = useSearchParams();
  // The next reveal starts on the first tab, not on a person page left open.
  const leftoverResults = session !== null && session.state !== "revealed" && params.size > 0;
  useEffect(() => {
    if (leftoverResults) setParams({}, { replace: true });
  }, [leftoverResults, setParams]);
  const claimed = (overview?.persons ?? session?.persons ?? []).filter((p) => p.claimed);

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

  const readOnly = session !== null && !(session.state in locks);
  const overviewPanel = session !== null && session.state !== "draft" && (
    <SessionOverview
      code={session.code}
      questions={session.questions}
      overview={overview}
      stale={stale}
      failure={(err) =>
        failureMessage(admin, err, "Could not load the values: the server is not reachable.")
      }
    />
  );
  const editor = session !== null && (
    <SessionForm
      key={`${session.code}-${session.state}`}
      initial={draftFromSession(session)}
      lock={locks[session.state] ?? "all"}
      onDirtyChange={onDirtyChange}
      claimed={new Set(claimed.map((p) => p.id))}
      onRelease={async (personId) => {
        try {
          setSession(await releaseName(session.code, personId));
          released(personId);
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
  );

  return (
    <EditorFrame heading={readOnly ? "Session" : "Edit session"} code={session?.code ?? code}>
      {error !== null && (
        <p role="alert" className="font-medium text-red-700">
          {error}
        </p>
      )}
      {session === null && error === null && <p className="text-slate-600">Loading…</p>}
      {session !== null && (
        <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_28rem] lg:items-start lg:gap-10">
          <div className="flex min-w-0 flex-col gap-4">
            <div className="flex flex-wrap items-center gap-x-5">
              <a
                href={`/${session.code}/screen`}
                target="_blank"
                rel="noreferrer"
                className="flex h-11 items-center gap-1 font-semibold text-indigo-700"
              >
                Beamer view<span aria-hidden="true"> ↗</span>
              </a>
              <CopyLink link={`${window.location.origin}/${session.code}`} />
            </div>
            <div className="-mt-4 flex flex-wrap gap-x-5">
              <a
                href={exportUrl(session.code, "json")}
                download
                className="flex h-11 items-center font-semibold text-indigo-700"
              >
                Download JSON
              </a>
              <a
                href={exportUrl(session.code, "csv")}
                download
                className="flex h-11 items-center font-semibold text-indigo-700"
              >
                Download CSV
              </a>
            </div>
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
            {session.state === "revealed" && <AdminResults code={session.code} />}
            {!readOnly && overviewPanel}
          </div>
          <div className="flex min-w-0 flex-col gap-4">
            {readOnly && overviewPanel}
            {readOnly ? (
              <details className="group">
                <summary className="flex h-12 cursor-pointer items-center gap-2 rounded-lg border border-slate-300 px-4 font-semibold text-slate-700 group-open:mb-4 [&::-webkit-details-marker]:hidden">
                  <span
                    aria-hidden="true"
                    className="text-xl leading-none transition-transform group-open:rotate-90"
                  >
                    ›
                  </span>
                  <span className="group-open:hidden">Show questions and persons</span>
                  <span className="hidden group-open:inline">Hide questions and persons</span>
                </summary>
                {editor}
              </details>
            ) : (
              editor
            )}
          </div>
        </div>
      )}
    </EditorFrame>
  );
}

function CopyLink({ link }: { link: string }) {
  const [result, setResult] = useState<string | null>(null);

  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      setResult("Link copied");
    } catch {
      setResult(`Could not copy. The link is ${link}`);
    }
  }

  return (
    <>
      <button
        type="button"
        onClick={() => {
          void copy();
        }}
        className="flex h-11 items-center font-semibold text-indigo-700"
      >
        Copy link
      </button>
      <p role="status" className="text-sm break-all text-slate-600">
        {result}
      </p>
    </>
  );
}
