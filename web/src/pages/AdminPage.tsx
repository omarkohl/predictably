import { useEffect, useState } from "react";

import { isLoggedInAsAdmin } from "../api/client";
import { AdminHome } from "./AdminHome";
import { LoginForm } from "./LoginForm";

type State = "checking" | "logged-out" | "logged-in" | "unreachable";

export function AdminPage() {
  const [state, setState] = useState<State>("checking");
  const [attempt, setAttempt] = useState(0);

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
      return (
        <AdminHome
          onLoggedOut={() => {
            setState("logged-out");
          }}
        />
      );
  }
}
