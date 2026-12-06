import { useCallback, useEffect, useMemo, useState } from "react";
import { Outlet } from "react-router";

import { isLoggedInAsAdmin, logOut } from "../api/client";
import type { AdminContext } from "./adminContext";
import { LoginForm } from "./LoginForm";

type State = "checking" | "logged-out" | "logged-in" | "unreachable";

export function AdminLayout() {
  const [state, setState] = useState<State>("checking");
  const [attempt, setAttempt] = useState(0);
  const loggedOut = useCallback(() => {
    setState("logged-out");
  }, []);

  useEffect(() => {
    let current = true;
    isLoggedInAsAdmin().then(
      (loggedIn) => {
        if (current) setState(loggedIn ? "logged-in" : "logged-out");
      },
      () => {
        if (current) setState("unreachable");
      },
    );
    return () => {
      current = false;
    };
  }, [attempt]);

  switch (state) {
    case "checking":
      return <title>Admin · Predictably</title>;
    case "unreachable":
      return (
        <main className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-4 px-4 py-12">
          <title>Admin · Predictably</title>
          <p role="alert" className="text-lg text-slate-900">
            Could not reach the server. Check the connection and try again.
          </p>
          <button
            type="button"
            onClick={() => {
              setState("checking");
              setAttempt((n) => n + 1);
            }}
            className="h-12 rounded-lg bg-indigo-600 text-lg font-semibold text-white"
          >
            Try again
          </button>
        </main>
      );
    case "logged-out":
      return (
        <LoginForm
          onLoggedIn={() => {
            setState("logged-in");
          }}
        />
      );
    case "logged-in":
      return <AdminFrame onLoggedOut={loggedOut} />;
  }
}

function AdminFrame({ onLoggedOut }: { onLoggedOut: () => void }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const context = useMemo<AdminContext>(() => ({ loggedOut: onLoggedOut }), [onLoggedOut]);

  async function leave() {
    setBusy(true);
    setError(null);
    try {
      await logOut();
      onLoggedOut();
    } catch {
      setError("Could not log out: the server is not reachable. Try again.");
      setBusy(false);
    }
  }

  return (
    <div className="mx-auto flex min-h-dvh max-w-md flex-col text-slate-900 md:max-w-3xl lg:max-w-6xl">
      <header className="flex items-center justify-between border-b border-slate-200 px-4 py-2">
        <span className="font-bold text-indigo-600">Predictably</span>
        <button
          type="button"
          disabled={busy}
          onClick={() => {
            void leave();
          }}
          className="h-11 rounded-lg px-3 font-medium text-slate-700 disabled:opacity-60"
        >
          Log out
        </button>
      </header>
      {error !== null && (
        <p role="alert" className="px-4 pt-4 font-medium text-red-700">
          {error}
        </p>
      )}
      <Outlet context={context} />
    </div>
  );
}
