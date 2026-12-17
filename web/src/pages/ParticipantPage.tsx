import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router";

import { joinSession, RefusedError, viewSession } from "../api/client";
import type { ParticipantPerson, ParticipantSession } from "../api/types.gen";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { ParticipantFrame as Frame, LeftContext } from "../components/ParticipantFrame";
import { AnswersLocked, AnswerStep } from "./AnswerStep";
import { PredictionStep } from "./PredictionStep";
import { ResultsPage } from "./ResultsPage";
import { WaitingScreen } from "./WaitingScreen";

const pollMs = 3000;

type Load =
  | { kind: "loading" }
  | { kind: "not-found" }
  | { kind: "failed" }
  | { kind: "ready"; session: ParticipantSession };

async function fetchLoad(code: string): Promise<Load> {
  try {
    return { kind: "ready", session: await viewSession(code) };
  } catch (err) {
    return err instanceof RefusedError && err.status === 404
      ? { kind: "not-found" }
      : { kind: "failed" };
  }
}

// Remounting after a leave drops every bit of state that belonged to the old name.
export function ParticipantPage() {
  const [round, setRound] = useState(0);
  const left = useCallback(() => {
    setRound((n) => n + 1);
  }, []);
  return (
    <LeftContext value={left}>
      <ParticipantScreens key={round} />
    </LeftContext>
  );
}

function ParticipantScreens() {
  const { code = "" } = useParams();
  const [load, setLoadNow] = useState<Load>({ kind: "loading" });
  const [attempt, setAttempt] = useState(0);
  const loads = useRef(0);
  const [adding, setAdding] = useState(false);
  const [newCode, setNewCode] = useState<string | null>(null);
  const setLoad = useCallback((next: Load) => {
    loads.current += 1;
    setLoadNow(next);
    if (next.kind !== "ready" || next.session.newTargets.length === 0) setAdding(false);
  }, []);
  // A poll that started before a lock answered would bring back the old step.
  const fetchFresh = useCallback(
    async (apply: (next: Load) => void) => {
      const before = loads.current;
      const next = await fetchLoad(code);
      if (loads.current === before) apply(next);
    },
    [code],
  );

  useEffect(() => {
    let current = true;
    void fetchLoad(code).then((next) => {
      if (current) setLoad(next);
    });
    return () => {
      current = false;
    };
  }, [code, attempt, setLoad]);

  // Revealed is polled too: the host can hide the results again.
  const live = load.kind === "ready";
  // After the first load, a failed poll keeps the last view: phones on patchy
  // wifi would otherwise lose an open dialog.
  const refreshQuietly = useCallback(() => {
    void fetchFresh((next) => {
      if (next.kind !== "failed") setLoad(next);
    });
  }, [fetchFresh, setLoad]);

  // A refused draft means the step got locked elsewhere, the session ended
  // or the name was released: start over from the server's view.
  const [draftRound, setDraftRound] = useState(0);
  const reloadDrafts = useCallback(() => {
    void fetchFresh((next) => {
      if (next.kind !== "failed") setLoad(next);
      setDraftRound((n) => n + 1);
    });
  }, [fetchFresh, setLoad]);

  const leaveAdding = useCallback(() => {
    setAdding(false);
  }, []);

  useEffect(() => {
    if (!live) return;
    const timer = setInterval(refreshQuietly, pollMs);
    return () => {
      clearInterval(timer);
    };
  }, [live, refreshQuietly]);

  if (load.kind === "loading") {
    return (
      <Frame title="Loading">
        <p className="text-slate-600">Loading…</p>
      </Frame>
    );
  }
  if (load.kind === "not-found") {
    return (
      <Frame title="Session not found">
        <h1 className="text-3xl font-bold tracking-tight">Session not found</h1>
        <p className="text-slate-700">
          There is no session with the code <span className="font-mono">{code}</span>. Check the
          code with your host.
        </p>
        <Link
          to="/"
          className="flex h-12 items-center justify-center rounded-lg border border-slate-300 font-semibold text-slate-700"
        >
          Enter another code
        </Link>
      </Frame>
    );
  }
  if (load.kind === "failed") {
    return (
      <Frame title="Not reachable">
        <p role="alert" className="font-medium text-red-700">
          Could not reach the server. Check your connection.
        </p>
        <button
          type="button"
          onClick={() => {
            setAttempt((n) => n + 1);
          }}
          className="h-12 rounded-lg border border-slate-300 font-semibold text-slate-700"
        >
          Try again
        </button>
      </Frame>
    );
  }

  const session = load.session;
  const me = session.persons.find((p) => p.id === session.meId);
  if (session.state === "draft") {
    return (
      <Frame title="Not open yet">
        <h1 className="text-3xl font-bold tracking-tight">Not open yet</h1>
        <p className="text-lg font-medium break-words">{session.title}</p>
        <p className="text-slate-700">
          The host has not opened this session yet. Keep this page open: it continues by itself once
          the session starts.
        </p>
      </Frame>
    );
  }
  if (me !== undefined && newCode !== null) {
    return (
      <Frame title={session.title}>
        <h1 className="text-3xl font-bold tracking-tight">Remember your code</h1>
        <p className="text-slate-700">You are {me.name}. Your personal code is</p>
        <p className="text-center font-mono text-6xl font-bold tracking-widest">{newCode}</p>
        <p className="text-slate-700">
          Remember it to continue on another phone. You also see it at the top of the page.
        </p>
        <button
          type="button"
          onClick={() => {
            setNewCode(null);
          }}
          className="h-12 rounded-lg bg-indigo-600 font-semibold text-white"
        >
          Got it
        </button>
      </Frame>
    );
  }
  if (me !== undefined && session.state === "open") {
    const onLocked = (s: ParticipantSession) => {
      setAdding(false);
      setLoad({ kind: "ready", session: s });
    };
    if (!session.answersLocked) {
      return (
        <AnswerStep
          key={draftRound}
          session={session}
          me={me}
          onLocked={onLocked}
          onStale={refreshQuietly}
          onDraftRefused={reloadDrafts}
        />
      );
    }
    if (session.predictionsLocked && adding && session.newTargets.length > 0) {
      return (
        <PredictionStep
          key={draftRound}
          session={session}
          only={session.newTargets}
          onLocked={onLocked}
          onStale={refreshQuietly}
          onDraftRefused={reloadDrafts}
          onLeave={leaveAdding}
        />
      );
    }
    if (session.predictionsLocked) {
      return (
        <WaitingScreen
          session={session}
          onPredictNew={() => {
            void fetchLoad(code).then((next) => {
              if (next.kind !== "failed") setLoad(next);
              if (
                next.kind === "failed" ||
                (next.kind === "ready" && next.session.newTargets.length > 0)
              ) {
                setAdding(true);
              }
            });
          }}
        />
      );
    }
    if (session.targets.length === 0) return <AnswersLocked session={session} />;
    return (
      <PredictionStep
        key={draftRound}
        session={session}
        onLocked={onLocked}
        onStale={refreshQuietly}
        onDraftRefused={reloadDrafts}
      />
    );
  }
  if (me !== undefined && session.state === "ended") {
    return <WaitingScreen session={session} />;
  }
  if (session.state === "revealed") return <ResultsPage session={session} />;
  if (session.state !== "open") {
    return (
      <Frame title={session.title}>
        <h1 className="text-3xl font-bold tracking-tight break-words">{session.title}</h1>
        <p className="text-slate-700">
          This session has ended, so you can no longer join it. Ask the host if you think this is
          wrong.
        </p>
      </Frame>
    );
  }
  return (
    <Welcome
      session={session}
      onJoined={(s, fresh) => {
        if (fresh) setNewCode(s.myCode);
        setLoad({ kind: "ready", session: s });
      }}
      onStale={refreshQuietly}
    />
  );
}

function Welcome({
  session,
  onJoined,
  onStale,
}: {
  session: ParticipantSession;
  onJoined: (s: ParticipantSession, fresh: boolean) => void;
  onStale: () => void;
}) {
  const [choosing, setChoosing] = useState<ParticipantPerson | null>(null);
  const [needsCode, setNeedsCode] = useState(false);
  const [personal, setPersonal] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function choose(person: ParticipantPerson) {
    setError(null);
    setPersonal("");
    setNeedsCode(person.taken);
    setChoosing(person);
  }

  async function confirm(person: ParticipantPerson) {
    setBusy(true);
    setError(null);
    try {
      const joined = await joinSession(session.code, person.id, needsCode ? personal.trim() : "");
      onJoined(joined, !needsCode);
    } catch (err) {
      setBusy(false);
      if (err instanceof RefusedError && err.status === 401) {
        setNeedsCode(true);
        setError(`Someone chose ${person.name} meanwhile. Enter the code to continue.`);
        onStale();
        return;
      }
      if (err instanceof RefusedError && err.status === 403) {
        setError("This code is wrong.");
        return;
      }
      if (err instanceof RefusedError && err.status === 429) {
        setError("Too many wrong codes. Wait 10 minutes and try again.");
        return;
      }
      if (err instanceof RefusedError && (err.status === 404 || err.status === 409)) {
        setError(`${person.name} can no longer be chosen. The list of names has been updated.`);
        onStale();
        return;
      }
      setError("Could not reach the server. Try again.");
    }
  }

  return (
    <Frame title={session.title}>
      <h1 className="text-3xl font-bold tracking-tight break-words">{session.title}</h1>
      <p className="text-lg">
        Welcome! You answer a few questions and guess how the others answered.
      </p>
      <p className="rounded-xl bg-amber-50 p-4 text-amber-900">
        After the reveal, all answers and predictions are visible to the group.
      </p>
      <h2 className="mt-2 text-xl font-bold">Who are you?</h2>
      {session.persons.length === 0 ? (
        <p className="text-slate-600">
          No names yet. Ask the host to add yours; this page updates by itself.
        </p>
      ) : (
        <ul className="flex flex-col gap-2">
          {session.persons.map((p) => (
            <li key={p.id}>
              <button
                type="button"
                onClick={() => {
                  choose(p);
                }}
                className="flex h-14 w-full items-center justify-between rounded-xl border border-slate-300 px-4 text-left text-lg font-semibold text-slate-900"
              >
                <span className="truncate">{p.name}</span>
                {p.taken && <span className="text-sm font-normal">taken</span>}
              </button>
            </li>
          ))}
        </ul>
      )}
      <p className="text-sm text-slate-600">
        Your name is not listed, or you forgot your code? Ask the host.
      </p>
      {choosing !== null && needsCode && (
        <ConfirmDialog
          title={`Enter ${choosing.name}’s code`}
          confirmLabel={`Continue as ${choosing.name}`}
          tone="primary"
          busy={busy}
          error={error}
          onConfirm={() => {
            void confirm(choosing);
          }}
          onCancel={() => {
            setChoosing(null);
          }}
        >
          <p>
            {choosing.name} was already chosen. Enter {choosing.name}’s 4-digit code. A phone that
            holds the name then loses it.
          </p>
          <label className="mt-3 flex flex-col gap-1.5 font-medium">
            Code
            <input
              value={personal}
              onChange={(e) => {
                setPersonal(e.target.value);
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter") void confirm(choosing);
              }}
              inputMode="numeric"
              autoComplete="one-time-code"
              maxLength={4}
              className="h-12 rounded-lg border border-slate-300 px-3 text-center font-mono text-2xl tracking-widest"
            />
          </label>
        </ConfirmDialog>
      )}
      {choosing !== null && !needsCode && (
        <ConfirmDialog
          title={`Are you ${choosing.name}?`}
          confirmLabel={`Yes, I am ${choosing.name}`}
          tone="primary"
          busy={busy}
          error={error}
          onConfirm={() => {
            void confirm(choosing);
          }}
          onCancel={() => {
            setChoosing(null);
          }}
        >
          This phone then answers and predicts as {choosing.name}. You get a code to continue on
          another phone.
        </ConfirmDialog>
      )}
    </Frame>
  );
}
