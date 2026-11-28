import type { ReactNode } from "react";

export function ParticipantFrame({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col gap-4 px-4 py-8 text-slate-900">
      <title>{`${title} · Predictably`}</title>
      <p className="font-bold text-indigo-600">Predictably</p>
      {children}
    </main>
  );
}
