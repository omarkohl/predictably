import { useState } from "react";

import { logOut } from "../api/client";

export function AdminHome({ onLoggedOut }: { onLoggedOut: () => void }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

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
    <div className="mx-auto flex min-h-dvh max-w-md flex-col text-slate-900">
      <title>Sessions · Predictably</title>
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
      <main className="flex flex-col gap-4 px-4 py-6">
        {error !== null && (
          <p role="alert" className="font-medium text-red-700">
            {error}
          </p>
        )}
        <h1 className="text-3xl font-bold tracking-tight">Sessions</h1>
        <p className="text-slate-600">No sessions yet.</p>
      </main>
    </div>
  );
}
