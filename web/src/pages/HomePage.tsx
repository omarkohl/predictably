import { Link } from "react-router";

export function HomePage() {
  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col gap-4 px-4 py-12 text-slate-900">
      <div className="flex flex-1 flex-col justify-center gap-4">
        <h1 className="text-4xl font-bold tracking-tight text-indigo-600">Predictably</h1>
        <p className="text-xl font-medium">How well can you predict your friends?</p>
        <p className="text-slate-600">
          To join a session, open the link or scan the QR code your host shows you.
        </p>
      </div>
      <footer className="text-center">
        <Link to="/admin" className="inline-block p-3 text-slate-500 underline">
          Admin
        </Link>
      </footer>
    </main>
  );
}
