import { useState, type SyntheticEvent } from "react";

import { logIn } from "../api/client";

export function LoginForm({ onLoggedIn }: { onLoggedIn: () => void }) {
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit(event: SyntheticEvent) {
    event.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const result = await logIn(password);
      if (result === "ok") {
        onLoggedIn();
        return;
      }
      setError(
        result === "too-many"
          ? "Too many tries. Wait a minute and try again."
          : "Wrong password. Try again.",
      );
    } catch {
      setError("Could not reach the server. Check the connection and try again.");
    }
    setBusy(false);
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-6 px-4 py-12 text-slate-900">
      <title>Admin login · Predictably</title>
      <h1 className="text-3xl font-bold tracking-tight">Admin login</h1>
      <form
        onSubmit={(event) => {
          void submit(event);
        }}
        className="flex flex-col gap-4"
      >
        <label htmlFor="admin-password" className="text-lg font-medium">
          Password
        </label>
        <div className="flex gap-2">
          <input
            id="admin-password"
            type={visible ? "text" : "password"}
            autoComplete="current-password"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            required
            // eslint-disable-next-line jsx-a11y/no-autofocus -- typing the password is the only task here
            autoFocus
            value={password}
            onChange={(event) => {
              setPassword(event.target.value);
            }}
            aria-invalid={error !== null}
            aria-describedby={error === null ? undefined : "login-error"}
            className="h-12 min-w-0 flex-1 rounded-lg border border-slate-300 px-3 text-lg focus:border-indigo-600 focus:outline-none"
          />
          <button
            type="button"
            aria-label={visible ? "Hide password" : "Show password"}
            onClick={() => {
              setVisible((v) => !v);
            }}
            className="h-12 rounded-lg border border-slate-300 px-4 font-medium text-slate-700"
          >
            {visible ? "Hide" : "Show"}
          </button>
        </div>
        {error !== null && (
          <p id="login-error" role="alert" className="font-medium text-red-700">
            {error}
          </p>
        )}
        <button
          type="submit"
          disabled={busy}
          className="h-12 rounded-lg bg-indigo-600 text-lg font-semibold text-white disabled:opacity-60"
        >
          {busy ? "Logging in…" : "Log in"}
        </button>
      </form>
    </main>
  );
}
