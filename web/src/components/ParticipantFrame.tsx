import type { ReactNode } from "react";

import type { ParticipantSession } from "../api/types.gen";

export function ParticipantFrame({
  title,
  session,
  children,
}: {
  title: string;
  session?: ParticipantSession;
  children: ReactNode;
}) {
  const me = session?.persons.find((p) => p.id === session.meId);
  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col gap-4 px-4 py-8 text-slate-900">
      <title>{`${title} · Predictably`}</title>
      <div className="flex items-baseline justify-between gap-3">
        <p className="font-bold text-indigo-600">Predictably</p>
        {me !== undefined && session?.myCode && (
          <p className="flex min-w-0 text-sm text-slate-600">
            <span className="truncate">You are {me.name}</span>
            <span className="shrink-0 whitespace-pre">{` · code ${session.myCode}`}</span>
          </p>
        )}
      </div>
      {children}
    </main>
  );
}
