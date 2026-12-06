import { useId, useState, type SyntheticEvent } from "react";
import { Link, useNavigate } from "react-router";

import { codeFrom } from "../domain/joinCode";

export function HomePage() {
  const navigate = useNavigate();
  const inputID = useId();
  const [code, setCode] = useState("");

  function join(event: SyntheticEvent) {
    event.preventDefault();
    const cleaned = codeFrom(code);
    if (cleaned !== "") {
      void navigate(`/${encodeURIComponent(cleaned)}`);
    }
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col gap-4 px-4 py-12 text-slate-900">
      <title>Predictably</title>
      <div className="flex flex-1 flex-col justify-center gap-4">
        <h1 className="text-4xl font-bold tracking-tight text-indigo-600">Predictably</h1>
        <p className="text-xl font-medium">How well can you predict your friends?</p>
        <p className="text-slate-600">
          To join a session, open the link or scan the QR code your host shows you, or type the
          code.
        </p>
        <form onSubmit={join} className="flex flex-col gap-1.5">
          <label htmlFor={inputID} className="font-medium">
            Session code
          </label>
          <div className="flex gap-2">
            <input
              id={inputID}
              required
              // eslint-disable-next-line jsx-a11y/no-autofocus -- typing the code is the only task here
              autoFocus
              autoComplete="off"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              enterKeyHint="go"
              placeholder="k7m2p"
              value={code}
              onChange={(e) => {
                setCode(e.target.value);
              }}
              className="h-12 min-w-0 flex-1 rounded-lg border border-slate-300 px-3 font-mono text-lg tracking-widest focus:border-indigo-600 focus:outline-none"
            />
            <button
              type="submit"
              className="h-12 rounded-lg bg-indigo-600 px-5 text-lg font-semibold text-white"
            >
              Join
            </button>
          </div>
        </form>
      </div>
      <footer className="text-center">
        <Link to="/admin" className="inline-block p-3 text-slate-500 underline">
          Admin
        </Link>
      </footer>
    </main>
  );
}
