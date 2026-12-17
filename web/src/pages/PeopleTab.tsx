import { useId } from "react";
import { Link } from "react-router";

import type { Results } from "../api/types.gen";
import { answerLine, score } from "../domain/results";

export function PeopleTab({ results, meId }: { results: Results; meId?: number | undefined }) {
  const id = useId();
  return (
    <section className="flex flex-col gap-2">
      <h2 id={id} className="text-lg font-bold">
        People
      </h2>
      <p className="text-sm text-slate-600">Tap a person to see their answers and predictions.</p>
      <ol aria-labelledby={id} className="grid grid-cols-1 gap-2 @3xl:grid-cols-2 @4xl:grid-cols-3">
        {results.people.map((p) => (
          <li key={p.personId}>
            <Link
              to={{ search: `?person=${String(p.personId)}` }}
              state={{ from: "people" }}
              aria-current={p.personId === meId ? "true" : undefined}
              className={`flex min-h-14 items-center gap-3 rounded-xl border px-3 py-2 ${
                p.personId === meId ? "border-indigo-300 bg-indigo-50" : "border-slate-200"
              }`}
            >
              <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-sm font-bold tabular-nums">
                {p.scored ? p.rank : "–"}
              </span>
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="font-semibold break-words">
                  {p.name}
                  {p.personId === meId && " (you)"}
                </span>
                <span className="text-sm break-words text-slate-600">{answerLine(p.answers)}</span>
              </span>
              <span className="shrink-0 font-bold tabular-nums">
                {p.scored ? score(p.score) : "no score"}
              </span>
              <span aria-hidden="true" className="shrink-0 text-xl text-slate-400">
                ›
              </span>
            </Link>
          </li>
        ))}
      </ol>
    </section>
  );
}
