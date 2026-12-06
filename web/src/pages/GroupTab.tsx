import { useId } from "react";

import type { QuestionResult, RankedPerson, Results } from "../api/types.gen";
import { extremes, names, rankingRows, score } from "../domain/results";

export function GroupTab({ results, meId }: { results: Results; meId?: number | undefined }) {
  return (
    <div className="grid grid-cols-1 gap-5 @3xl:grid-cols-2 @3xl:items-start @3xl:gap-10">
      <div className="flex min-w-0 flex-col gap-5">
        <Ranking results={results} meId={meId} />
        <Predictability ranked={results.predictability} />
      </div>
      <section aria-label="Answers" className="flex min-w-0 flex-col gap-4">
        <h2 className="text-lg font-bold">How the group answered</h2>
        {results.questions.map((q) => (
          <Answers key={q.questionId} question={q} />
        ))}
      </section>
    </div>
  );
}

function Ranking({ results, meId }: { results: Results; meId?: number | undefined }) {
  const id = useId();
  const reference = (
    <li
      key="reference"
      role="separator"
      aria-label={`“No idea” guess ${score(results.reference)}`}
      className="flex items-center justify-between gap-3 border-y-2 border-dashed border-slate-300 px-3 py-2 text-sm text-slate-500"
    >
      <span aria-hidden="true">“No idea” guess</span>
      <span aria-hidden="true" className="tabular-nums">
        {score(results.reference)}
      </span>
    </li>
  );
  const rows = rankingRows(results.ranking, results.reference).map((row) =>
    row.kind === "reference" ? (
      reference
    ) : (
      <RankRow key={row.person.personId} person={row.person} me={row.person.personId === meId} />
    ),
  );
  return (
    <section className="flex flex-col gap-2">
      <h2 id={id} className="text-lg font-bold">
        Ranking
      </h2>
      {results.ranking.length === 0 ? (
        <p className="text-slate-600">Nobody has a score, so nobody is ranked.</p>
      ) : (
        <ol aria-labelledby={id} className="flex flex-col gap-1">
          {rows}
        </ol>
      )}
      {results.unranked.length > 0 && (
        <p className="text-sm text-slate-600">
          Not ranked, no scored predictions: {names(results.unranked.map((p) => p.name))}
        </p>
      )}
      <p className="text-sm text-slate-600">Lower scores are better.</p>
    </section>
  );
}

function RankRow({ person, me }: { person: RankedPerson; me: boolean }) {
  return (
    <li
      aria-current={me ? "true" : undefined}
      className={`flex items-center gap-3 rounded-xl px-3 py-2 ${
        me ? "bg-indigo-50 font-bold text-indigo-950" : ""
      }`}
    >
      <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-sm font-bold tabular-nums">
        {person.rank}
      </span>
      <span className="min-w-0 flex-1 break-words">
        {person.name}
        {me && " (you)"}
      </span>
      <span className="shrink-0 tabular-nums">{score(person.score)}</span>
    </li>
  );
}

function Predictability({ ranked }: { ranked: readonly RankedPerson[] }) {
  const { most, least } = extremes(ranked);
  const first = ranked[0];
  const last = ranked.at(-1);
  if (first === undefined || last === undefined) return null;
  return (
    <section aria-label="Predictability" className="flex flex-col gap-2">
      <dl className="grid grid-cols-2 gap-2">
        <Tile label="Most predictable" who={names(most)} value={first.score} />
        {least.length > 0 && (
          <Tile label="Least predictable" who={names(least)} value={last.score} />
        )}
      </dl>
      <p className="text-sm text-slate-600">
        The mean score the others got when they predicted this person.
      </p>
    </section>
  );
}

function Tile({ label, who, value }: { label: string; who: string; value: number }) {
  return (
    <div className="flex flex-col gap-1 rounded-2xl bg-slate-100 p-4">
      <dt className="text-sm text-slate-600">{label}</dt>
      <dd className="flex flex-col gap-1">
        <span className="text-xl font-bold break-words">{who}</span>
        <span className="text-sm text-slate-600 tabular-nums">score {score(value)}</span>
      </dd>
    </div>
  );
}

function Answers({ question }: { question: QuestionResult }) {
  const id = useId();
  const total = question.options.reduce((n, o) => n + o.count, 0);
  return (
    <div className="flex flex-col gap-2">
      <h3 id={id} className="font-semibold break-words">
        {question.title}
      </h3>
      <ul aria-labelledby={id} className="flex flex-col gap-1">
        {question.options.map((o) => (
          <li
            key={o.optionId}
            className="relative flex items-center justify-between gap-3 overflow-hidden rounded-lg bg-slate-100 px-3 py-2"
          >
            <span
              aria-hidden="true"
              className="absolute inset-y-0 left-0 bg-indigo-200"
              style={{ width: `${String(total === 0 ? 0 : (o.count / total) * 100)}%` }}
            />
            <span className="relative min-w-0 break-words">{o.label}</span>
            <span className="relative shrink-0 font-bold tabular-nums">{o.count}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
